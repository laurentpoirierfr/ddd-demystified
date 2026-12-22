package commandes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wmjs "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/jetstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.opentelemetry.io/otel/trace"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/runner"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/telemetry"
)

// ReponseHandler applique une réponse d'Indemnisation :
// app.SinistreService le satisfait.
type ReponseHandler interface {
	HandleReponse(ctx context.Context, messageID string, r sinistre.Reponse) (bool, error)
}

// ConsumerConfig règle le consommateur des réponses.
type ConsumerConfig struct {
	MaxDeliveries int
	AckWait       time.Duration
	Retries       int
	RetryInterval time.Duration
	Backoff       []time.Duration
	// EnVol : les réponses traitées en même temps. L'ordre n'importe pas :
	// chaque réponse nomme sa demande, et le sinistre écarte celles qui ne
	// portent pas sur la demande en cours.
	EnVol int
}

var (
	errPermanent  = errors.New("permanent failure")
	errDeadLetter = errors.New("dead letter")
)

// Consumer lit les réponses d'Indemnisation dans le stream SINISTRES. Un
// message en échec est rendu à JetStream, qui le relivre seul après un
// délai croissant ; les autres passent pendant ce temps. C'est le modèle de
// la messagerie, à l'opposé du journal de Contrats où un échec bloque sa
// partition.
func Consumer(conn *nats.Conn, h ReponseHandler, log *slog.Logger, wl watermill.LoggerAdapter, cfg ConsumerConfig) (runner.Component, error) {
	pub, err := NewPublisher(conn, wl)
	if err != nil {
		return runner.Component{}, err
	}
	router, err := message.NewRouter(message.RouterConfig{CloseTimeout: cfg.AckWait}, wl)
	if err != nil {
		return runner.Component{}, err
	}
	poison, err := middleware.PoisonQueueWithFilter(pub, SujetDLQReponses, func(err error) bool { return errors.Is(err, errDeadLetter) })
	if err != nil {
		return runner.Component{}, err
	}
	router.AddMiddleware(traceProcessing, poison, middleware.Retry{
		MaxRetries: cfg.Retries, InitialInterval: cfg.RetryInterval, Multiplier: 2, Logger: wl,
		ShouldRetry: func(p middleware.RetryParams) bool { return !errors.Is(p.Err, errPermanent) },
	}.Middleware, middleware.Recoverer)

	return runner.Component{Name: "consumer " + ConsommateurReponses, Run: func(ctx context.Context) error {
		for {
			if err = ensure(ctx, conn, cfg); err == nil {
				break
			}
			log.WarnContext(ctx, "waiting for NATS", "err", err)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(2 * time.Second):
			}
		}
		// Les adresses d'origine, et non conn.Servers() : elles gardent le
		// compte et le mot de passe (chapitre VII.6).
		urls := conn.Opts.Url
		if len(conn.Opts.Servers) > 0 {
			urls = strings.Join(conn.Opts.Servers, ",")
		}
		subConn, err := Connect(urls, conn.Opts.Name+"-"+ConsommateurReponses)
		if err != nil {
			return err
		}
		sub, err := wmjs.NewSubscriber(wmjs.SubscriberConfig{
			Conn: subConn, Logger: wl, AckWaitTimeout: cfg.AckWait,
			ResourceInitializer: func(ctx context.Context, js jetstream.JetStream, _ string) (jetstream.Consumer, func(context.Context, watermill.LoggerAdapter), error) {
				c, err := js.Consumer(ctx, StreamSinistres, ConsommateurReponses)
				return c, nil, err
			},
			// JetStream relivre ce message seul, après ce délai.
			NakDelay:    backoff(cfg.Backoff),
			Unmarshaler: livraisons{},
		})
		if err != nil {
			return err
		}
		router.AddConsumerHandler(ConsommateurReponses, SujetsSinistres, sub, handle(h, log, cfg.MaxDeliveries))
		return router.Run(ctx)
	}}, nil
}

// ensure crée les streams et le consommateur durable des réponses.
func ensure(ctx context.Context, conn *nats.Conn, cfg ConsumerConfig) error {
	js, err := EnsureStreams(ctx, conn)
	if err != nil {
		return err
	}
	_, err = js.CreateOrUpdateConsumer(ctx, StreamSinistres, jetstream.ConsumerConfig{
		Durable: ConsommateurReponses, AckPolicy: jetstream.AckExplicitPolicy, AckWait: cfg.AckWait,
		DeliverPolicy: jetstream.DeliverAllPolicy, MaxDeliver: -1, MaxAckPending: max(cfg.EnVol, 1),
	})
	return err
}

func handle(h ReponseHandler, log *slog.Logger, maxDeliveries int) message.NoPublishHandlerFunc {
	return func(msg *message.Message) error {
		ctx := msg.Context()
		deliveries, _ := strconv.Atoi(msg.Metadata.Get(DeliveryCountKey))
		rep, err := Decode(msg)
		if errors.Is(err, ErrIgnore) {
			log.InfoContext(ctx, "reply ignored", "type", msg.Metadata.Get(HeaderType))
			return nil
		}
		if err != nil {
			return fmt.Errorf("%w: %w: %w", errDeadLetter, errPermanent, err)
		}
		applique, err := h.HandleReponse(ctx, msg.Metadata.Get(HeaderID), rep)
		if err != nil {
			if deliveries >= maxDeliveries {
				return fmt.Errorf("%w after %d deliveries: %w", errDeadLetter, deliveries, err)
			}
			return err // rendu à JetStream, qui le relivrera après le délai
		}
		log.InfoContext(ctx, "reply handled", "type", msg.Metadata.Get(HeaderType), "demande", rep.Demande(),
			"applied", applique, "delivery", deliveries)
		return nil
	}
}

func traceProcessing(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		ctx := telemetry.Extract(msg.Context(), msg.Metadata)
		ctx, span := tracer.Start(ctx, msg.Metadata.Get(HeaderType)+" process", trace.WithSpanKind(trace.SpanKindConsumer))
		defer span.End()
		msg.SetContext(ctx)
		return next(msg)
	}
}

// DeliveryCountKey porte le numéro de livraison que JetStream fournit.
const DeliveryCountKey = "delivery_count"

type livraisons struct{ wmjs.DefaultUnmarshaler }

func (u livraisons) Unmarshal(m jetstream.Msg) (*message.Message, error) {
	msg, err := u.DefaultUnmarshaler.Unmarshal(m)
	if err != nil {
		return nil, err
	}
	if md, err := m.Metadata(); err == nil {
		msg.Metadata.Set(DeliveryCountKey, strconv.FormatUint(md.NumDelivered, 10))
	}
	return msg, nil
}

type backoff []time.Duration

func (b backoff) WaitTime(delivery uint64) time.Duration {
	if len(b) == 0 {
		return 0
	}
	return b[max(int(min(delivery, uint64(len(b))))-1, 0)]
}
