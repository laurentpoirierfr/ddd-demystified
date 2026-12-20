package commandes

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
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/runner"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/telemetry"
)

var tracer = otel.Tracer("github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes")

// OutboxTopic est le topic SQL de l'outbox : la table watermill_outbox
// (migration 000002).
const OutboxTopic = "outbox"

var queueSchema = sql.PostgreSQLQueueSchema{}

// Outbox écrit les commandes dans la table de l'outbox, avec la transaction
// du sinistre. Le forwarder les relaie ensuite vers NATS.
type Outbox struct {
	pub message.Publisher
	now func() time.Time
}

// NewOutbox crée l'outbox d'une transaction : à brancher sur
// postgres.NewUnitOfWork.
func NewOutbox(tx pgx.Tx, logger watermill.LoggerAdapter) app.Outbox {
	sqlPub, err := sql.NewPublisher(sql.TxFromPgx(tx), sql.PublisherConfig{SchemaAdapter: queueSchema}, logger)
	if err != nil {
		return failingOutbox{err}
	}
	return Outbox{pub: forwarder.NewPublisher(sqlPub, forwarder.PublisherConfig{ForwarderTopic: OutboxTopic}), now: time.Now}
}

// Add enregistre les commandes dans la transaction en cours, avec le
// contexte de trace.
func (o Outbox) Add(ctx context.Context, commandes ...sinistre.Commande) error {
	for _, c := range commandes {
		id := uuid.Must(uuid.NewV7()).String()
		sujet, msg, err := Encode(c, id, o.now())
		if err != nil {
			return err
		}
		ctx, span := tracer.Start(ctx, sujet+" send", trace.WithSpanKind(trace.SpanKindProducer), trace.WithAttributes(
			attribute.String("messaging.destination.name", sujet), attribute.String("messaging.message.id", id)))
		telemetry.Inject(ctx, msg.Metadata)
		err = o.pub.Publish(sujet, msg)
		span.End()
		if err != nil {
			return fmt.Errorf("outbox %s : %w", sujet, err)
		}
	}
	return nil
}

type failingOutbox struct{ err error }

func (f failingOutbox) Add(context.Context, ...sinistre.Commande) error { return f.err }

// Forwarder relaie les commandes de l'outbox vers NATS. Un message est
// supprimé de l'outbox après sa publication ; si le relais s'arrête entre
// les deux, il est republié : le stream l'écarte s'il revient dans la
// fenêtre de deux minutes (même Nats-Msg-Id), et Indemnisation reconnaît
// sinon la demande qu'elle a déjà traitée.
func Forwarder(pool *pgxpool.Pool, out message.Publisher, logger watermill.LoggerAdapter, pollInterval time.Duration) (runner.Component, error) {
	sub, err := sql.NewSubscriber(sql.BeginnerFromPgx(pool), sql.SubscriberConfig{
		SchemaAdapter:  queueSchema,
		OffsetsAdapter: sql.PostgreSQLQueueOffsetsAdapter{DeleteOnAck: true},
		PollInterval:   pollInterval,
	}, logger)
	if err != nil {
		return runner.Component{}, err
	}
	fwd, err := forwarder.NewForwarder(sub, out, logger, forwarder.Config{ForwarderTopic: OutboxTopic})
	if err != nil {
		return runner.Component{}, err
	}
	return runner.Component{Name: "outbox forwarder", Run: fwd.Run}, nil
}
