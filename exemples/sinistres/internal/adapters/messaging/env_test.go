package messaging_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m) }

var logger = watermill.NopLogger{}

type env struct {
	broker      messaging.Broker
	redpanda    string // adresse Kafka, pour lire les topics
	pool        *pgxpool.Pool
	couvertures *app.CouvertureService
}

// setup ouvre une base vide, se connecte au Redpanda partagé du paquet, et
// crée la topologie.
func setup(t *testing.T) env {
	t.Helper()
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, testenv.PostgresURL(t), 4)
	if err != nil {
		t.Fatal(err)
	}
	addr := testenv.RedpandaBroker(t)
	b, err := messaging.NewRedpanda(messaging.RedpandaConfig{Brokers: []string{addr}, Partitions: 3, ReplicationFactor: 1}, logger)
	if err != nil {
		t.Fatal(err)
	}
	topoCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := messaging.WaitForTopology(topoCtx, b, 500*time.Millisecond, func(error) {}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close(); pool.Close() })
	return env{broker: b, redpanda: addr, pool: pool, couvertures: app.NewCouvertureService(postgres.NewUnitOfWork(pool, postgres.Sorties{}))}
}

var probes atomic.Int64

// read lit un topic depuis le début, et renvoie les messages retenus par keep,
// dès qu'il en a want ou à l'expiration de wait.
func read(t *testing.T, e env, topic string, want int, wait time.Duration, keep func(*message.Message) bool) []*message.Message {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	sc := kafka.DefaultSaramaSubscriberConfig()
	sc.Consumer.Offsets.Initial = sarama.OffsetOldest
	sub, err := kafka.NewSubscriber(kafka.SubscriberConfig{
		Brokers: []string{e.redpanda}, Unmarshaler: kafka.DefaultMarshaler{},
		ConsumerGroup: fmt.Sprintf("sonde-%d", probes.Add(1)), OverwriteSaramaConfig: sc,
	}, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer sub.Close()
	msgs, err := sub.Subscribe(ctx, topic)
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
