// Command indemnisation simule le contexte Indemnisation du livre (chapitre
// V.5) : il reçoit par NATS JetStream les commandes de la saga conduite par
// Sinistres (régler une indemnité, annuler un règlement, engager un
// recours), les exécute, et répond. Les virements sont simulés : un compte
// de la liste INDEMNISATION_COMPTES_CLOS est rejeté par « la banque ».
//
// Ce n'est pas un service construit comme Contrats ou Sinistres : pas
// d'architecture hexagonale, pas de migrations, le client NATS sans
// Watermill. Il garde seulement ce qu'un destinataire de commandes doit
// garantir : traiter une demande une seule fois, quel que soit le nombre de
// fois qu'elle arrive, et répondre la même chose à chaque fois.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/exaring/otelpgx"
)

// Le schéma : les règlements, avec leur statut, et les recours. La clé est
// l'identifiant de la demande (S-000001/R1) : c'est elle qui rend le
// traitement idempotent, pas l'identifiant du message.
const schema = `
CREATE TABLE IF NOT EXISTS reglements (
    demande    text        PRIMARY KEY,
    sinistre   text        NOT NULL,
    montant    bigint      NOT NULL,
    iban       text        NOT NULL,
    statut     text        NOT NULL, -- effectue, rejete, annule
    motif      text        NOT NULL DEFAULT '',
    traite_le  timestamptz NOT NULL DEFAULT now(),
    demandes   integer     NOT NULL DEFAULT 1 -- combien de fois la demande est arrivée
);
CREATE TABLE IF NOT EXISTS recours (
    demande    text        PRIMARY KEY,
    sinistre   text        NOT NULL,
    montant    bigint      NOT NULL,
    motif      text        NOT NULL,
    engage_le  timestamptz NOT NULL DEFAULT now()
);`

// Les streams, avec les mêmes réglages que dans Sinistres
// (internal/adapters/commandes).
var streams = []jetstream.StreamConfig{
	{Name: "INDEMNISATION", Subjects: []string{"indemnisation.>"}, Retention: jetstream.WorkQueuePolicy,
		Storage: jetstream.FileStorage, Duplicates: 2 * time.Minute},
	{Name: "SINISTRES", Subjects: []string{"sinistres.>"}, Retention: jetstream.WorkQueuePolicy,
		Storage: jetstream.FileStorage, Duplicates: 2 * time.Minute},
}

type commande struct {
	Demande  string `json:"demande"`
	Sinistre string `json:"sinistre"`
	Contrat  string `json:"contrat"`
	Montant  int64  `json:"montant_centimes"`
	IBAN     string `json:"iban"`
	Motif    string `json:"motif"`
}

type reponse struct {
	Demande string    `json:"demande"`
	Le      time.Time `json:"le,omitzero"`
	Motif   string    `json:"motif,omitempty"`
}

type service struct {
	pool        *pgxpool.Pool
	js          jetstream.JetStream
	comptesClos map[string]bool
	log         *slog.Logger
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(journalTrace{slog.NewJSONHandler(os.Stderr, nil)}).With("service", "indemnisation")
	if err := run(ctx, log); err != nil {
		log.Error("arrêt", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	arreterTraces, err := installerTraces(ctx)
	if err != nil {
		return fmt.Errorf("traces : %w", err)
	}
	defer func() { _ = arreterTraces(context.WithoutCancel(ctx)) }()
	cfg, err := pgxpool.ParseConfig(env("INDEMNISATION_POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/indemnisation"))
	if err != nil {
		return err
	}
	// Chaque requête SQL devient un span (le texte de la requête, sans les
	// valeurs des paramètres).
	cfg.ConnConfig.Tracer = otelpgx.NewTracer()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("schéma : %w", err)
	}
	nc, err := nats.Connect(env("INDEMNISATION_NATS_URL", nats.DefaultURL), nats.Name("indemnisation"),
		nats.MaxReconnects(-1), nats.RetryOnFailedConnect(true))
	if err != nil {
		return err
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		return err
	}
	s := &service{pool: pool, js: js, comptesClos: map[string]bool{}, log: log}
	for _, c := range strings.Split(os.Getenv("INDEMNISATION_COMPTES_CLOS"), ",") {
		if c = strings.ReplaceAll(c, " ", ""); c != "" {
			s.comptesClos[c] = true
		}
	}

	go sonde(ctx, env("INDEMNISATION_HTTP", "127.0.0.1:8090"), pool, nc, log)

	// Le consommateur durable « indemnisation » : les commandes sont lues
	// une à une, dans l'ordre où elles sont arrivées.
	var cons jetstream.Consumer
	for {
		if cons, err = s.consommateur(ctx); err == nil {
			break
		}
		log.Warn("attente de NATS", "err", err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(2 * time.Second):
		}
	}
	cc, err := cons.Consume(func(m jetstream.Msg) {
		// La trace de la commande continue ici : le contexte vient de
		// l'en-tête traceparent écrit par Sinistres.
		mctx := otel.GetTextMapPropagator().Extract(ctx, entetes(m.Headers()))
		mctx, span := tracer.Start(mctx, m.Subject()+" process", trace.WithSpanKind(trace.SpanKindConsumer),
			trace.WithAttributes(attribute.String("messaging.system", "nats"),
				attribute.String("messaging.destination.name", m.Subject()),
				attribute.String("messaging.message.id", m.Headers().Get("ce-id"))))
		defer span.End()
		if err := s.traiter(mctx, m); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "relivrée plus tard")
			log.WarnContext(mctx, "commande en échec, relivrée plus tard", "sujet", m.Subject(), "err", err)
			_ = m.NakWithDelay(2 * time.Second)
			return
		}
		_ = m.Ack()
	})
	if err != nil {
		return err
	}
	defer cc.Stop()
	log.Info("démarré", "comptes_clos", len(s.comptesClos))
	<-ctx.Done()
	return nil
}

func (s *service) consommateur(ctx context.Context) (jetstream.Consumer, error) {
	for _, c := range streams {
		if _, err := s.js.CreateOrUpdateStream(ctx, c); err != nil {
			return nil, err
		}
	}
	return s.js.CreateOrUpdateConsumer(ctx, "INDEMNISATION", jetstream.ConsumerConfig{
		Durable: "indemnisation", AckPolicy: jetstream.AckExplicitPolicy, AckWait: 30 * time.Second, MaxAckPending: 1,
	})
}

// traiter exécute une commande et répond. La réponse part après la
// validation de la transaction : si le programme s'arrête entre les deux, la
// commande est relivrée, la demande est reconnue, et la même réponse
// repart. Sinistres écarte le doublon éventuel.
func (s *service) traiter(ctx context.Context, m jetstream.Msg) error {
	var c commande
	if err := json.Unmarshal(m.Data(), &c); err != nil || c.Demande == "" {
		s.log.ErrorContext(ctx, "commande illisible, écartée", "sujet", m.Subject(), "err", err)
		return nil
	}
	var typ string
	var rep reponse
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		var err error
		switch m.Subject() {
		case "indemnisation.regler":
			typ, rep, err = s.regler(ctx, tx, c)
		case "indemnisation.annuler":
			typ, rep, err = s.annuler(ctx, tx, c)
		case "indemnisation.recouvrer":
			_, err = tx.Exec(ctx, `INSERT INTO recours (demande, sinistre, montant, motif) VALUES ($1, $2, $3, $4)
				ON CONFLICT (demande) DO NOTHING`, c.Demande, c.Sinistre, c.Montant, c.Motif)
			s.log.InfoContext(ctx, "recours engagé", "demande", c.Demande, "montant_centimes", c.Montant)
		default:
			s.log.WarnContext(ctx, "commande inconnue, écartée", "sujet", m.Subject())
		}
		return err
	})
	if err != nil || typ == "" {
		return err
	}
	return s.repondre(ctx, typ, rep)
}

// regler paie une demande, une seule fois. Une demande déjà connue reçoit
// la réponse déjà donnée.
func (s *service) regler(ctx context.Context, tx pgx.Tx, c commande) (string, reponse, error) {
	var statut, motif string
	var le time.Time
	err := tx.QueryRow(ctx, `UPDATE reglements SET demandes = demandes + 1 WHERE demande = $1
		RETURNING statut, motif, traite_le`, c.Demande).Scan(&statut, &motif, &le)
	if errors.Is(err, pgx.ErrNoRows) {
		statut, le = "effectue", time.Now()
		if s.comptesClos[c.IBAN] {
			statut, motif = "rejete", "la banque refuse le virement : compte clos"
		}
		_, err = tx.Exec(ctx, `INSERT INTO reglements (demande, sinistre, montant, iban, statut, motif, traite_le)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, c.Demande, c.Sinistre, c.Montant, c.IBAN, statut, motif, le)
		s.log.InfoContext(ctx, "règlement", "demande", c.Demande, "statut", statut, "montant_centimes", c.Montant)
	} else if err == nil {
		s.log.InfoContext(ctx, "demande déjà traitée : même réponse", "demande", c.Demande, "statut", statut)
	}
	return "sinistres.reglement-" + statut, reponse{Demande: c.Demande, Le: le, Motif: motif}, err
}

// annuler annule un règlement qui n'est pas parti. Parti, il ne s'annule
// plus : la réponse dit qu'il a été effectué, et c'est à Sinistres de
// compenser autrement.
func (s *service) annuler(ctx context.Context, tx pgx.Tx, c commande) (string, reponse, error) {
	var statut, motif string
	var le time.Time
	err := tx.QueryRow(ctx, `SELECT statut, motif, traite_le FROM reglements WHERE demande = $1 FOR UPDATE`, c.Demande).Scan(&statut, &motif, &le)
	if errors.Is(err, pgx.ErrNoRows) {
		// Jamais reçue : on la note annulée, pour qu'une demande de règlement
		// arrivée en retard ne paie pas.
		statut, le = "annule", time.Now()
		_, err = tx.Exec(ctx, `INSERT INTO reglements (demande, sinistre, montant, iban, statut, motif, demandes)
			VALUES ($1, $2, 0, '', 'annule', 'annulé avant réception', 0)`, c.Demande, c.Sinistre)
	}
	s.log.InfoContext(ctx, "annulation", "demande", c.Demande, "statut", statut)
	return "sinistres.reglement-" + statut, reponse{Demande: c.Demande, Le: le, Motif: motif}, err
}

// repondre publie la réponse dans le stream de Sinistres, en CloudEvents
// mode binaire (binding NATS : en-têtes ce-).
func (s *service) repondre(ctx context.Context, typ string, rep reponse) error {
	b, err := json.Marshal(rep)
	if err != nil {
		return err
	}
	id := uuid.Must(uuid.NewV7()).String()
	ctx, span := tracer.Start(ctx, typ+" send", trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(attribute.String("messaging.system", "nats"),
			attribute.String("messaging.destination.name", typ), attribute.String("messaging.message.id", id)))
	defer span.End()
	msg := nats.NewMsg(typ)
	msg.Data = b
	for k, v := range map[string]string{
		"ce-specversion": "1.0", "ce-id": id, "ce-type": typ + ".v1", "ce-source": "assurance/indemnisation",
		"ce-subject": rep.Demande, "ce-time": time.Now().UTC().Format(time.RFC3339Nano), "ce-datacontenttype": "application/json",
	} {
		msg.Header.Set(k, v)
	}
	// La réponse emporte le contexte de trace : Sinistres la rattache à la
	// même trace.
	otel.GetTextMapPropagator().Inject(ctx, entetes(msg.Header))
	_, err = s.js.PublishMsg(ctx, msg, jetstream.WithMsgID(id))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "publication")
	}
	return err
}

// sonde expose /health/ready, et la liste des virements pour les
// démonstrations.
func sonde(ctx context.Context, addr string, pool *pgxpool.Pool, nc *nats.Conn, log *slog.Logger) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		if pool.Ping(r.Context()) != nil || nc.Status() != nats.CONNECTED {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})
	mux.HandleFunc("GET /v1/reglements", func(w http.ResponseWriter, r *http.Request) {
		type ligne struct {
			Demande  string `json:"demande"`
			Montant  int64  `json:"montant_centimes"`
			Statut   string `json:"statut"`
			Demandes int    `json:"demandes"`
		}
		rows, _ := pool.Query(r.Context(), `SELECT demande, montant, statut, demandes FROM reglements ORDER BY demande`)
		out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ligne])
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { <-ctx.Done(); _ = srv.Close() }()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Error("sonde", "err", err)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
