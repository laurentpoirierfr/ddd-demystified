package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-sql/v4/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/runner"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/telemetry"
)

// Le journal des sinistres (chapitre V.6) : Sinistres y publie ce qui
// arrive à ses dossiers, comme Contrats publie ses contrats. La clé est le
// numéro du dossier : ses événements sont dans l'ordre, dans une
// partition. Le journal est gardé sans limite, pour qu'un lecteur nouveau
// puisse le relire depuis le début.
const (
	TopicSinistres = "sinistres"
	// JournalTopic est le topic SQL de l'outbox du journal : la table
	// watermill_journal (migration 000003).
	JournalTopic  = "journal"
	sourceJournal = "assurance/sinistres"
)

// sinistreV1 est la forme publiée d'un événement : l'état du dossier après
// le changement.
type sinistreV1 struct {
	Sinistre  string    `json:"sinistre"`
	Sequence  int       `json:"sequence"`
	Contrat   string    `json:"contrat"`
	Nature    string    `json:"nature"`
	Survenu   string    `json:"survenu"`
	DeclareLe time.Time `json:"declare_le"`
	Etat      string    `json:"etat"`
	Motif     string    `json:"motif,omitempty"`
	Indemnite int64     `json:"indemnite_centimes"`
	Escalade  bool      `json:"escalade"`
	Le        time.Time `json:"le"`
}

// EncodeSinistre traduit un événement en message CloudEvents, en mode
// binaire : les attributs dans les en-têtes, data dans le corps.
func EncodeSinistre(e sinistre.Evenement, id string, now time.Time) (*message.Message, error) {
	d := e.Dossier
	data, err := json.Marshal(sinistreV1{Sinistre: d.Numero, Sequence: e.Sequence, Contrat: d.Contrat, Nature: string(d.Nature),
		Survenu: d.Survenu.Format(time.DateOnly), DeclareLe: d.DeclareLe, Etat: string(d.Etat), Motif: d.Motif,
		Indemnite: d.Indemnite.EnCentimes(), Escalade: d.Escalade, Le: e.Le})
	if err != nil {
		return nil, err
	}
	msg := message.NewMessage(id, data)
	for k, v := range map[string]string{
		HeaderSpecVersion: "1.0", HeaderID: id, HeaderType: "sinistre." + string(e.Type) + ".v1", HeaderSource: sourceJournal,
		HeaderSubject: d.Numero, HeaderTime: now.UTC().Format(time.RFC3339Nano), HeaderContentType: "application/json",
	} {
		msg.Metadata.Set(k, v)
	}
	return msg, nil
}

// DecodeSinistre lit un événement du journal des sinistres. Une version
// inconnue est une erreur (le message part en DLQ) ; un type d'une autre
// famille est ignoré.
func DecodeSinistre(msg *message.Message) (sinistre.Evenement, error) {
	t := msg.Metadata.Get(HeaderType)
	reste, ok := strings.CutPrefix(t, "sinistre.")
	nom, version, ok2 := strings.Cut(reste, ".")
	if !ok || !ok2 {
		return sinistre.Evenement{}, fmt.Errorf("%w : type %q", ErrIgnore, t)
	}
	if version != "v1" {
		return sinistre.Evenement{}, fmt.Errorf("version inconnue %q de sinistre.%s", version, nom)
	}
	var d sinistreV1
	if err := json.Unmarshal(msg.Payload, &d); err != nil {
		return sinistre.Evenement{}, fmt.Errorf("décoder %s : %w", t, err)
	}
	survenu, err := time.Parse(time.DateOnly, d.Survenu)
	if err != nil {
		return sinistre.Evenement{}, fmt.Errorf("décoder %s : %w", t, err)
	}
	indemnite, err := valeur.Centimes(d.Indemnite)
	if err != nil {
		return sinistre.Evenement{}, fmt.Errorf("décoder %s : %w", t, err)
	}
	return sinistre.Evenement{Type: sinistre.TypeEvenement(nom), Sequence: d.Sequence, Le: d.Le, Dossier: sinistre.Resume{
		Numero: d.Sinistre, Contrat: d.Contrat, Nature: couverture.Nature(d.Nature), Survenu: survenu, DeclareLe: d.DeclareLe,
		Etat: sinistre.Etat(d.Etat), Motif: d.Motif, Indemnite: indemnite, Escalade: d.Escalade}}, nil
}

// Journal écrit les événements dans l'outbox du journal, avec la
// transaction du dossier.
type Journal struct {
	pub message.Publisher
	now func() time.Time
}

// NewJournal crée le journal d'une transaction : à brancher sur
// postgres.Sorties.
func NewJournal(tx pgx.Tx, logger watermill.LoggerAdapter) app.Journal {
	sqlPub, err := sql.NewPublisher(sql.TxFromPgx(tx), sql.PublisherConfig{SchemaAdapter: sql.PostgreSQLQueueSchema{}}, logger)
	if err != nil {
		return failingJournal{err}
	}
	return Journal{pub: forwarder.NewPublisher(sqlPub, forwarder.PublisherConfig{ForwarderTopic: JournalTopic}), now: time.Now}
}

// Publier enregistre les événements dans la transaction en cours.
func (j Journal) Publier(ctx context.Context, evenements ...sinistre.Evenement) error {
	for _, e := range evenements {
		id := uuid.Must(uuid.NewV7()).String()
		msg, err := EncodeSinistre(e, id, j.now())
		if err != nil {
			return err
		}
		ctx, span := tracer.Start(ctx, TopicSinistres+" send", trace.WithSpanKind(trace.SpanKindProducer), trace.WithAttributes(
			attribute.String("messaging.destination.name", TopicSinistres), attribute.String("messaging.message.id", id)))
		telemetry.Inject(ctx, msg.Metadata)
		err = j.pub.Publish(TopicSinistres, msg)
		span.End()
		if err != nil {
			return fmt.Errorf("journal %s : %w", e.Type, err)
		}
	}
	return nil
}

type failingJournal struct{ err error }

func (f failingJournal) Publier(context.Context, ...sinistre.Evenement) error { return f.err }

// JournalForwarder relaie l'outbox du journal vers Redpanda. Comme celui de
// Contrats, il peut republier un événement après un arrêt : le lecteur
// l'écarte par son rang (sequence).
func JournalForwarder(pool *pgxpool.Pool, out message.Publisher, logger watermill.LoggerAdapter, pollInterval time.Duration) (runner.Component, error) {
	sub, err := sql.NewSubscriber(sql.BeginnerFromPgx(pool), sql.SubscriberConfig{
		SchemaAdapter:  sql.PostgreSQLQueueSchema{},
		OffsetsAdapter: sql.PostgreSQLQueueOffsetsAdapter{DeleteOnAck: true},
		PollInterval:   pollInterval,
	}, logger)
	if err != nil {
		return runner.Component{}, err
	}
	fwd, err := forwarder.NewForwarder(sub, out, logger, forwarder.Config{ForwarderTopic: JournalTopic})
	if err != nil {
		return runner.Component{}, err
	}
	return runner.Component{Name: "journal forwarder", Run: fwd.Run}, nil
}
