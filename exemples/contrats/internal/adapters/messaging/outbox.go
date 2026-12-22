package messaging

import (
	"context"
	"fmt"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-sql/v4/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/telemetry"
)

// tracer crée les spans de la messagerie.
var tracer = otel.Tracer("github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/messaging")

// OutboxTopic est le topic SQL de l'outbox : la table watermill_outbox
// (migration 000002).
const OutboxTopic = "outbox"

// queueSchema est le schéma « file » de watermill-sql : les messages non
// acquittés sont lus dans l'ordre, puis supprimés une fois publiés.
var queueSchema = sql.PostgreSQLQueueSchema{}

// Outbox écrit les événements dans la table de l'outbox, avec la transaction
// des données. Le forwarder les relaie ensuite vers Redpanda.
type Outbox struct {
	pub        message.Publisher
	now        func() time.Time
	scelleur   Scelleur
	signataire *Signataire
}

// Scelleur chiffre une donnée personnelle avec la clé de son sujet : le
// coffre du chapitre VII.5 (coffre.Coffre).
type Scelleur interface {
	Sceller(ctx context.Context, sujet, clair string) (string, error)
}

// Option règle l'outbox.
type Option func(*Outbox)

// AvecCoffre scelle les données personnelles des événements (le nom et le
// courriel de l'assuré, l'adresse du bien) avec la clé du contrat, avant de
// les publier dans un journal qui ne s'efface pas (chapitre VII.5).
func AvecCoffre(s Scelleur) Option { return func(o *Outbox) { o.scelleur = s } }

// AvecSignature signe chaque événement avant de le publier (chapitre VII.6).
func AvecSignature(s *Signataire) Option { return func(o *Outbox) { o.signataire = s } }

// NewOutbox crée l'outbox d'une transaction : à brancher sur
// postgres.NewUnitOfWork.
func NewOutbox(tx pgx.Tx, logger watermill.LoggerAdapter, options ...Option) app.Outbox {
	sqlPub, err := sql.NewPublisher(sql.TxFromPgx(tx), sql.PublisherConfig{
		SchemaAdapter:        queueSchema,
		AutoInitializeSchema: false, // la table est créée par les migrations, jamais dans une transaction
	}, logger)
	if err != nil {
		return failingOutbox{err}
	}
	// Le publieur du forwarder enveloppe chaque message avec son sujet de
	// destination, et l'écrit dans le topic de l'outbox.
	o := Outbox{
		pub: forwarder.NewPublisher(sqlPub, forwarder.PublisherConfig{ForwarderTopic: OutboxTopic}),
		now: time.Now,
	}
	for _, opt := range options {
		opt(&o)
	}
	return o
}

// Add enregistre les événements dans la transaction en cours. Chaque message
// emporte le contexte de trace (en-tête traceparent) : le traitement par le
// worker rejoindra la trace de la requête d'origine.
func (o Outbox) Add(ctx context.Context, events ...contrat.Evenement) error {
	for _, e := range events {
		if err := o.add(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

func (o Outbox) add(ctx context.Context, e contrat.Evenement) error {
	id := uuid.Must(uuid.NewV7()).String()
	e, err := o.sceller(ctx, e)
	if err != nil {
		return err
	}
	topic, msg, err := Encode(e, id, o.now())
	if err != nil {
		return err
	}
	if o.signataire != nil {
		o.signataire.Signer(msg)
	}
	ctx, span := tracer.Start(ctx, topic+" send", trace.WithSpanKind(trace.SpanKindProducer), trace.WithAttributes(
		attribute.String("messaging.operation.type", "send"),
		attribute.String("messaging.destination.name", topic),
		attribute.String("messaging.message.id", id),
	))
	defer span.End()
	telemetry.Inject(ctx, msg.Metadata)
	msg.SetContext(ctx)
	if err := o.pub.Publish(topic, msg); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("outbox %s: %w", e.Type(), err)
	}
	return nil
}

// sceller remplace les données personnelles d'un événement par leur forme
// scellée. Le reste (garanties, montants, dates) reste lisible de tous.
func (o Outbox) sceller(ctx context.Context, e contrat.Evenement) (contrat.Evenement, error) {
	if o.scelleur == nil {
		return e, nil
	}
	var err error
	s := func(v *string) {
		if err == nil {
			*v, err = o.scelleur.Sceller(ctx, string(e.Concerne()), *v)
		}
	}
	switch ev := e.(type) {
	case contrat.ContratSouscrit:
		s(&ev.Assure.Nom)
		s(&ev.Assure.Courriel)
		s(&ev.Bien.Adresse)
		e = ev
	case contrat.BienChange:
		s(&ev.Ancien.Adresse)
		s(&ev.Nouveau.Adresse)
		e = ev
	}
	if err != nil {
		return nil, fmt.Errorf("outbox %s : %w", e.Type(), err)
	}
	return e, nil
}

type failingOutbox struct{ err error }

func (f failingOutbox) Add(context.Context, ...contrat.Evenement) error { return f.err }
