package messaging_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// config renvoie un réglage rapide, avec un consommateur propre au test.
func config(t *testing.T, maxDeliveries, retries int) messaging.ConsumerConfig {
	return messaging.ConsumerConfig{
		Name:          strings.NewReplacer("/", "_", " ", "_").Replace(t.Name()),
		MaxDeliveries: maxDeliveries, AckWait: 10 * time.Second,
		Retries: retries, RetryInterval: 5 * time.Millisecond,
		Backoff: []time.Duration{10 * time.Millisecond},
	}
}

// startConsumer lance le consommateur jusqu'à la fin du test.
func startConsumer(t *testing.T, e env, h messaging.EventHandler, cfg messaging.ConsumerConfig) {
	t.Helper()
	c, err := messaging.Consumer(e.broker, h, quiet, logger, cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("consumer: %v", err)
		}
	})
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for range 1500 {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

type handlerFunc func(context.Context, string, couverture.Fait) (bool, error)

func (f handlerFunc) Handle(ctx context.Context, id string, fait couverture.Fait) (bool, error) {
	return f(ctx, id, fait)
}

// only applique f aux faits d'un contrat, et accepte les autres : un
// nouveau consommateur lit le stream depuis le début, et reçoit aussi les
// événements des tests précédents.
func only(contrat string, f handlerFunc) handlerFunc {
	return func(ctx context.Context, msgID string, fait couverture.Fait) (bool, error) {
		if fait.Contrat() != contrat {
			return true, nil
		}
		return f(ctx, msgID, fait)
	}
}

func changements(e env, contrat string) int {
	c, err := e.couvertures.Lire(context.Background(), contrat)
	if err != nil {
		return 0
	}
	return len(c.Changements())
}

func deadLetters(t *testing.T, e env, cfg messaging.ConsumerConfig, contrat string, want int) []*message.Message {
	t.Helper()
	wait := 5 * time.Second
	if want == 0 {
		wait = time.Second
	}
	return read(t, e, messaging.DLQTopic(cfg.Name), want, wait, func(m *message.Message) bool {
		return m.Metadata.Get(messaging.HeaderSubject) == contrat
	})
}

// forEachBroker garde la forme des tests du squelette : un seul broker ici.
func forEachBroker(t *testing.T, f func(t *testing.T, e env)) {
	t.Run("redpanda", func(t *testing.T) { f(t, setup(t)) })
}

// Les événements de Contrats tiennent la couverture à jour.
func TestConsumerTientLaCouverture(t *testing.T) {
	forEachBroker(t, func(t *testing.T, e env) {
		ctx := context.Background()
		n := numero()
		startConsumer(t, e, only(n, e.couvertures.Handle), config(t, 5, 1))
		publier(ctx, t, e, "contrat.souscrit.v1", n, souscrit(n))
		publier(ctx, t, e, "contrat.plafond-modifie.v1", n, plafond(n, 500000))
		waitFor(t, "deux changements", func() bool { return changements(e, n) == 2 })
		g, err := e.couvertures.Verifier(ctx, n, "degat-des-eaux", time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC))
		if err != nil || g.Plafond != valeur.Euros(5000) {
			t.Errorf("%+v %v", g, err)
		}
	})
}

// Livré deux fois, un événement n'est appliqué qu'une fois.
func TestConsumerDoublon(t *testing.T) {
	forEachBroker(t, func(t *testing.T, e env) {
		ctx := context.Background()
		n := numero()
		var appels atomic.Int32
		startConsumer(t, e, only(n, func(ctx context.Context, id string, f couverture.Fait) (bool, error) {
			appels.Add(1)
			return e.couvertures.Handle(ctx, id, f)
		}), config(t, 5, 1))
		publier(ctx, t, e, "contrat.souscrit.v1", n, souscrit(n))
		topic, msg := evenement(ctx, "contrat.plafond-modifie.v1", n, plafond(n, 500000))
		publierDeuxFois(t, e, topic, msg)
		waitFor(t, "trois livraisons", func() bool { return appels.Load() == 3 })
		time.Sleep(300 * time.Millisecond)
		if c := changements(e, n); c != 2 {
			t.Errorf("%d changements, attendu 2", c)
		}
	})
}

// Un événement que Sinistres ne connaît pas est acquitté sans traitement ;
// une version inconnue part en DLQ, sans nouvel essai.
func TestConsumerInconnus(t *testing.T) {
	forEachBroker(t, func(t *testing.T, e env) {
		ctx := context.Background()
		n := numero()
		var appels atomic.Int32
		cfg := config(t, 5, 3)
		startConsumer(t, e, only(n, func(context.Context, string, couverture.Fait) (bool, error) {
			appels.Add(1)
			return true, nil
		}), cfg)
		publier(ctx, t, e, "contrat.prime-recalculee.v1", n, m{"contrat": n})
		publier(ctx, t, e, "contrat.plafond-modifie.v2", n, plafond(n, 1))
		dl := deadLetters(t, e, cfg, n, 1)
		if len(dl) != 1 || dl[0].Metadata.Get(messaging.HeaderType) != "contrat.plafond-modifie.v2" ||
			!strings.Contains(dl[0].Metadata.Get("reason_poisoned"), "version inconnue") {
			t.Fatalf("DLQ : %v", dl)
		}
		if appels.Load() != 0 {
			t.Errorf("%d appels", appels.Load())
		}
	})
}

// Un fait qui contredit la couverture part en DLQ sans nouvel essai : le
// relivrer n'y changerait rien.
func TestConsumerFaitIncoherent(t *testing.T) {
	forEachBroker(t, func(t *testing.T, e env) {
		ctx := context.Background()
		n := numero()
		cfg := config(t, 5, 3)
		startConsumer(t, e, only(n, e.couvertures.Handle), cfg)
		publier(ctx, t, e, "contrat.souscrit.v1", n, souscrit(n))
		publier(ctx, t, e, "contrat.garantie-retiree.v1", n, m{"contrat": n, "nature": "vol", "le": time.Now()})
		dl := deadLetters(t, e, cfg, n, 1)
		if len(dl) != 1 || !strings.Contains(dl[0].Metadata.Get("reason_poisoned"), "incohérent") {
			t.Fatalf("DLQ : %v", dl)
		}
	})
}

// Une erreur passagère se résout par des relivraisons, sans DLQ.
func TestConsumerTransientFailure(t *testing.T) {
	forEachBroker(t, func(t *testing.T, e env) {
		var calls atomic.Int32
		cfg := config(t, 5, 0)
		n := numero()
		startConsumer(t, e, only(n, func(context.Context, string, couverture.Fait) (bool, error) {
			if calls.Add(1) <= 2 {
				return false, errors.New("database unavailable")
			}
			return true, nil
		}), cfg)
		publier(context.Background(), t, e, "contrat.souscrit.v1", n, souscrit(n))
		waitFor(t, "three calls", func() bool { return calls.Load() == 3 })
		if dl := deadLetters(t, e, cfg, n, 0); calls.Load() != 3 || len(dl) != 0 {
			t.Errorf("%d calls, %d dead letters", calls.Load(), len(dl))
		}
	})
}

// Une erreur persistante part en DLQ après le nombre maximal de livraisons :
// 3 livraisons de 2 essais chacune (1 + 1 essai rapide).
func TestConsumerExhausted(t *testing.T) {
	forEachBroker(t, func(t *testing.T, e env) {
		var calls atomic.Int32
		cfg := config(t, 3, 1)
		n := numero()
		startConsumer(t, e, only(n, func(context.Context, string, couverture.Fait) (bool, error) {
			calls.Add(1)
			return false, errors.New("database unavailable")
		}), cfg)
		publier(context.Background(), t, e, "contrat.souscrit.v1", n, souscrit(n))
		dl := deadLetters(t, e, cfg, n, 1)
		if len(dl) != 1 {
			t.Fatalf("%d dead letters", len(dl))
		}
		if reason := dl[0].Metadata.Get("reason_poisoned"); !strings.Contains(reason, "after 3 deliveries") || !strings.Contains(reason, "database unavailable") {
			t.Errorf("reason %q", reason)
		}
		time.Sleep(300 * time.Millisecond)
		if calls.Load() != 6 {
			t.Errorf("%d calls, want 6", calls.Load())
		}
	})
}
