package messaging_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m) }

var logger = watermill.NopLogger{}

type env struct {
	broker   messaging.Broker
	redpanda string // adresse Kafka, pour lire les topics
	pool     *pgxpool.Pool
	contrats *app.ContratService
	uow      *postgres.UnitOfWork
}

var brokers = []struct {
	name string
	new  func(t *testing.T) (messaging.Broker, string)
}{
	{"redpanda", func(t *testing.T) (messaging.Broker, string) {
		addr := testenv.RedpandaBroker(t)
		b, err := messaging.NewRedpanda(messaging.RedpandaConfig{Brokers: []string{addr}, Partitions: 3, ReplicationFactor: 1}, logger)
		if err != nil {
			t.Fatal(err)
		}
		return b, addr
	}},
}

// forEachBroker joue le test contre Redpanda (la boucle garde la forme des
// tests du squelette, qui en essayait deux).
func forEachBroker(t *testing.T, f func(t *testing.T, e env)) {
	for _, b := range brokers {
		t.Run(b.name, func(t *testing.T) { f(t, setup(t, b.new)) })
	}
}

// setup démarre une base vide, crée la topologie, et lance le forwarder.
func setup(t *testing.T, newBroker func(t *testing.T) (messaging.Broker, string)) env {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	pool, err := postgres.Connect(ctx, testenv.PostgresURL(t), 4)
	if err != nil {
		t.Fatal(err)
	}
	b, addr := newBroker(t)
	topoCtx, topoCancel := context.WithTimeout(ctx, 30*time.Second)
	defer topoCancel()
	if err := messaging.WaitForTopology(topoCtx, b, 500*time.Millisecond, func(error) {}); err != nil {
		t.Fatal(err)
	}
	fwd, err := messaging.Forwarder(pool, b.Publisher(), logger, 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- fwd.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("forwarder: %v", err)
		}
		_ = b.Close()
		pool.Close()
	})
	uow := postgres.NewUnitOfWork(pool, func(tx pgx.Tx) app.Outbox { return messaging.NewOutbox(tx, logger) })
	return env{broker: b, redpanda: addr, pool: pool, uow: uow, contrats: app.NewContratService(uow, time.Now)}
}

var probes atomic.Int64

// read lit un topic depuis le début, et renvoie les messages retenus par keep,
// dès qu'il en a want ou à l'expiration de wait.
func read(t *testing.T, e env, topic string, want int, wait time.Duration, keep func(*message.Message) bool) []*message.Message {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	var (
		msgs <-chan *message.Message
		err  error
	)
	{
		sc := kafka.DefaultSaramaSubscriberConfig()
		sc.Consumer.Offsets.Initial = sarama.OffsetOldest
		sub, serr := kafka.NewSubscriber(kafka.SubscriberConfig{
			Brokers: []string{e.redpanda}, Unmarshaler: kafka.DefaultMarshaler{},
			ConsumerGroup: fmt.Sprintf("probe-%d", probes.Add(1)), OverwriteSaramaConfig: sc,
		}, logger)
		if serr != nil {
			t.Fatal(serr)
		}
		defer sub.Close()
		msgs, err = sub.Subscribe(ctx, topic)
	}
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

func forContrat(n contrat.Numero) func(*message.Message) bool {
	return func(m *message.Message) bool { return m.Metadata.Get(messaging.HeaderSubject) == string(n) }
}

var compteur atomic.Int64

// numero renvoie un numéro de contrat propre au test : la base et le
// broker sont partagés par tous les tests.
func numero() contrat.Numero {
	return contrat.Numero(fmt.Sprintf("H-%d", time.Now().UnixMilli()%1_000_000_000*10+compteur.Add(1)%10))
}

// souscrire ouvre un contrat par le cas d'usage, donc avec son événement
// dans l'outbox.
func souscrire(t *testing.T, e env) *contrat.Contrat {
	t.Helper()
	c := apptest.Souscrire(t, numero(), "martin@example.com").Etat()
	got, err := e.contrats.Souscrire(context.Background(), app.Souscription{
		Numero: c.Numero, Assure: c.Assure, Bien: c.Bien, Effet: c.Periode.Debut(), Garanties: c.Garanties,
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func outboxSize(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM watermill_outbox").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Le parcours complet : le contrat et son événement dans la même
// transaction, puis le forwarder publie et vide l'outbox.
func TestOutboxToBroker(t *testing.T) {
	forEachBroker(t, func(t *testing.T, e env) {
		c := souscrire(t, e)
		fin := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
		if _, err := e.contrats.Modifier(context.Background(), c.Numero(), nil, app.Resilier(fin, "vente")); err != nil {
			t.Fatal(err)
		}
		// Les deux événements sont dans le journal, dans l'ordre.
		msgs := read(t, e, messaging.TopicContrats, 2, 20*time.Second, forContrat(c.Numero()))
		if len(msgs) != 2 {
			t.Fatalf("%d messages", len(msgs))
		}
		for i, typ := range []string{"contrat.souscrit.v1", "contrat.resilie.v1"} {
			m := msgs[i]
			if m.Metadata.Get(messaging.HeaderType) != typ || m.UUID == "" || m.UUID != m.Metadata.Get(messaging.HeaderID) {
				t.Errorf("%d : uuid %q, metadata %v", i, m.UUID, m.Metadata)
			}
			if ev, err := messaging.Decode(m); err != nil || ev.Concerne() != c.Numero() {
				t.Errorf("%d : %v %v", i, ev, err)
			}
		}
		for range 100 {
			if outboxSize(t, e.pool) == 0 {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Errorf("outbox not emptied: %d messages left", outboxSize(t, e.pool))
	})
}

// Une transaction annulée ne publie rien : l'événement disparaît avec elle.
func TestRollbackPublishesNothing(t *testing.T) {
	forEachBroker(t, func(t *testing.T, e env) {
		boom := errors.New("boom")
		c := apptest.Souscrire(t, numero(), "martin@example.com")
		err := e.uow.Do(context.Background(), func(ctx context.Context, r app.Repositories) error {
			if err := r.Contrats.Creer(ctx, c); err != nil {
				return err
			}
			if err := r.Outbox.Add(ctx, c.RetirerEvenements()...); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
		if msgs := read(t, e, messaging.TopicContrats, 0, 2*time.Second, forContrat(c.Numero())); len(msgs) != 0 || outboxSize(t, e.pool) != 0 {
			t.Errorf("%d messages published, outbox %d", len(msgs), outboxSize(t, e.pool))
		}
	})
}
