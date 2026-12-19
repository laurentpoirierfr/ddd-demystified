package messaging_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wmjs "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/jetstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m) }

var logger = watermill.NopLogger{}

type env struct {
	broker      messaging.Broker
	pool        *pgxpool.Pool
	couvertures *app.CouvertureService
}

var brokers = []struct {
	name string
	new  func(t *testing.T) (messaging.Broker, string)
}{
	{"nats", func(t *testing.T) (messaging.Broker, string) {
		b, err := messaging.NewNATS(testenv.NATSURL(t), "test", logger)
		if err != nil {
			t.Fatal(err)
		}
		return b, ""
	}},
}

// forEachBroker joue le test contre NATS JetStream (le seul broker de
// Sinistres ; la boucle garde la forme des tests du squelette).
func forEachBroker(t *testing.T, f func(t *testing.T, e env)) {
	for _, b := range brokers {
		t.Run(b.name, func(t *testing.T) { f(t, setup(t, b.new)) })
	}
}

// setup ouvre une base vide et crée la topologie.
func setup(t *testing.T, newBroker func(t *testing.T) (messaging.Broker, string)) env {
	t.Helper()
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, testenv.PostgresURL(t), 4)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := newBroker(t)
	topoCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := messaging.WaitForTopology(topoCtx, b, 500*time.Millisecond, func(error) {}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close(); pool.Close() })
	return env{broker: b, pool: pool, couvertures: app.NewCouvertureService(postgres.NewUnitOfWork(pool))}
}

// read lit un topic depuis le début, et renvoie les messages retenus par keep,
// dès qu'il en a want ou à l'expiration de wait.
func read(t *testing.T, e env, topic string, want int, wait time.Duration, keep func(*message.Message) bool) []*message.Message {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	msgs, err := readNATS(ctx, e, topic)
	if err != nil {
		t.Fatal(err)
	}
	var kept []*message.Message
	for {
		select {
		case m, ok := <-msgs:
			if !ok {
				return kept
			}
			m.Ack()
			if keep(m) {
				kept = append(kept, m)
				if len(kept) == want && want > 0 {
					return kept
				}
			}
		case <-ctx.Done():
			return kept
		}
	}
}

// readNATS lit un sujet du stream des événements ou de la DLQ.
func readNATS(ctx context.Context, e env, subject string) (<-chan *message.Message, error) {
	js, err := jetstream.New(e.broker.(*messaging.NATS).Conn())
	if err != nil {
		return nil, err
	}
	stream := messaging.StreamName
	if strings.HasPrefix(subject, "dlq.") {
		stream = messaging.DLQStreamName
	}
	c, err := js.OrderedConsumer(ctx, stream, jetstream.OrderedConsumerConfig{FilterSubjects: []string{subject}})
	if err != nil {
		return nil, err
	}
	out := make(chan *message.Message)
	go func() {
		defer close(out)
		for ctx.Err() == nil {
			m, err := c.Next(jetstream.FetchMaxWait(200 * time.Millisecond))
			if err != nil {
				continue
			}
			wm, err := wmjs.DefaultUnmarshaler{}.Unmarshal(m)
			if err != nil {
				continue
			}
			select {
			case out <- wm:
			case <-ctx.Done():
			}
		}
	}()
	return out, nil
}
