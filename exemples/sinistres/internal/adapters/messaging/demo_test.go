package messaging_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
)

// Les démonstrations du chapitre V.4.3 : elles affichent ce qu'elles
// constatent (go test -v -run TestDemo).

func lignesInbox(t *testing.T, e env, consumer string) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), "SELECT count(*) FROM processed_messages WHERE consumer = $1", consumer).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Le même « plafond modifié » publié deux fois, comme par un relais arrêté
// entre la publication et l'effacement de l'outbox : le journal le garde
// deux fois, la boîte de réception l'écarte.
func TestDemoDoublons(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	n := numero()
	publier(ctx, t, e, "contrat.souscrit.v1", n, souscrit(n))
	topic, msg := evenement(ctx, "contrat.plafond-modifie.v1", n, plafond(n, 500000))
	publierDeuxFois(t, e, topic, msg)
	journal := read(t, e, messaging.TopicContrats, 3, 10*time.Second, func(m *message.Message) bool {
		return m.Metadata.Get(messaging.HeaderSubject) == n
	})
	t.Logf("messages du contrat dans le journal : %d (la souscription, et le plafond deux fois)", len(journal))

	var livraisons, appliques atomic.Int32
	startConsumer(t, e, only(n, func(ctx context.Context, id string, f couverture.Fait) (bool, error) {
		livraisons.Add(1)
		ok, err := e.couvertures.Handle(ctx, id, f)
		if ok {
			appliques.Add(1)
		}
		return ok, err
	}), messaging.ConsumerConfig{Name: app.ConsommateurCouvertures, MaxDeliveries: 5, AckWait: 10 * time.Second, Backoff: []time.Duration{50 * time.Millisecond}})
	waitFor(t, "trois livraisons", func() bool { return livraisons.Load() == 3 })
	time.Sleep(200 * time.Millisecond)
	c, err := e.couvertures.Lire(ctx, n)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("livraisons au consommateur          : %d", livraisons.Load())
	t.Logf("appliquées à la couverture          : %d", appliques.Load())
	t.Logf("lignes de la boîte de réception     : %d", lignesInbox(t, e, app.ConsommateurCouvertures))
	for _, ch := range c.Changements() {
		t.Logf("  changement : %s", ch.Quoi)
	}
	if len(journal) != 3 || livraisons.Load() != 3 || appliques.Load() != 2 || len(c.Changements()) != 2 {
		t.Errorf("%d dans le journal, %d livraisons, %d appliquées, %d changements", len(journal), livraisons.Load(), appliques.Load(), len(c.Changements()))
	}
}

// Ce que Sinistres ne connaît pas : un type nouveau est ignoré, une version
// nouvelle d'un type connu part en DLQ ; le message suivant passe.
func TestDemoInconnus(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	n := numero()
	cfg := messaging.ConsumerConfig{Name: "inconnus", MaxDeliveries: 5, AckWait: 10 * time.Second, Backoff: []time.Duration{50 * time.Millisecond}}
	startConsumer(t, e, only(n, e.couvertures.Handle), cfg)
	for _, p := range []struct {
		typ  string
		data any
	}{
		{"contrat.souscrit.v1", souscrit(n)},
		{"contrat.prime-recalculee.v1", m{"contrat": n, "prime_centimes": 41200}},
		{"contrat.plafond-modifie.v2", m{"contrat": n, "nature": "degat-des-eaux", "nouveau": m{"montant": 5000, "devise": "EUR"}}},
		{"contrat.plafond-modifie.v1", plafond(n, 400000)},
	} {
		publier(ctx, t, e, p.typ, n, p.data)
		t.Logf("publié : %s", p.typ)
	}
	waitFor(t, "deux changements", func() bool { return changements(e, n) == 2 })
	dl := deadLetters(t, e, cfg, n, 1)
	c, _ := e.couvertures.Lire(ctx, n)
	for _, ch := range c.Changements() {
		t.Logf("changement appliqué : %s", ch.Quoi)
	}
	for _, d := range dl {
		raison := d.Metadata.Get("reason_poisoned")
		t.Logf("en DLQ : %s", d.Metadata.Get(messaging.HeaderType))
		t.Logf("  raison : %s", raison[strings.LastIndex(raison, ": ")+2:])
	}
	if len(dl) != 1 || len(c.Changements()) != 2 {
		t.Errorf("%d en DLQ, %d changements", len(dl), len(c.Changements()))
	}
}

// Une garantie ajoutée, puis son plafond modifié ; la première livraison de
// l'ajout échoue (la base a hoqueté). Publiés dans un topic par type, comme
// le faisait le squelette, le plafond double l'ajout ; publiés dans le
// journal des contrats, clé = numéro, l'ordre tient.
func TestDemoOrdre(t *testing.T) {
	e := setup(t)
	types := []string{"contrat.souscrit.v1", "contrat.garantie-ajoutee.v1", "contrat.plafond-modifie.v1"}
	for _, cas := range []struct {
		nom   string
		topic func(typ string) string
		dlq   int
	}{
		{"un_topic_par_type", func(typ string) string { return "partype." + strings.Split(typ, ".")[1] }, 1},
		{"un_journal_cle_contrat", func(string) string { return messaging.TopicContrats }, 0},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			ctx := context.Background()
			n := numero()
			var topics []string
			for _, typ := range types {
				if tp := cas.topic(typ); !slices.Contains(topics, tp) {
					topics = append(topics, tp)
				}
			}
			cfg := messaging.ConsumerConfig{Name: "ordre-" + cas.nom, MaxDeliveries: 5, AckWait: 10 * time.Second,
				Backoff: []time.Duration{2 * time.Second}, Topics: topics}
			var (
				mu      sync.Mutex
				journal []string
				hoquet  atomic.Bool
			)
			noter := func(f string, a ...any) { mu.Lock(); journal = append(journal, fmt.Sprintf(f, a...)); mu.Unlock() }
			nom := func(f couverture.Fait) string {
				switch f.(type) {
				case couverture.ContratOuvert:
					return "souscrit        "
				case couverture.GarantieAjoutee:
					return "garantie-ajoutee"
				case couverture.PlafondChange:
					return "plafond-modifie "
				}
				return fmt.Sprintf("%T", f)
			}
			startConsumer(t, e, only(n, func(ctx context.Context, id string, f couverture.Fait) (bool, error) {
				if _, ok := f.(couverture.GarantieAjoutee); ok && !hoquet.Swap(true) {
					noter("%s → échec passager, relivré dans 2 s", nom(f))
					return false, errors.New("base indisponible")
				}
				ok, err := e.couvertures.Handle(ctx, id, f)
				if err != nil {
					noter("%s → refusé : %v", nom(f), errors.Unwrap(err))
					return ok, err
				}
				noter("%s → appliqué", nom(f))
				return ok, err
			}), cfg)
			donnees := []any{souscrit(n),
				m{"contrat": n, "le": time.Now(), "garantie": m{"nature": "vol", "franchise": fixe300, "plafond_centimes": 800000}},
				m{"contrat": n, "nature": "vol", "ancien_centimes": 800000, "nouveau_centimes": 1500000, "le": time.Now()}}
			// Publier pas à pas, de la même façon dans les deux cas : la
			// souscription, une fois appliquée l'ajout, et une fois son échec
			// passager constaté le plafond. Seul le découpage en topics change.
			traites := func(k int) func() bool {
				return func() bool { mu.Lock(); defer mu.Unlock(); return len(journal) >= k }
			}
			for i, typ := range types {
				_, msg := evenement(ctx, typ, n, donnees[i])
				if err := e.broker.Publisher().Publish(cas.topic(typ), msg); err != nil {
					t.Fatal(err)
				}
				if i < len(types)-1 {
					waitFor(t, "traitement", traites(i+1))
				}
			}
			waitFor(t, "quatre traitements", traites(4))
			dl := deadLetters(t, e, cfg, n, cas.dlq)
			mu.Lock()
			for i, l := range journal {
				t.Logf("%d. %s", i+1, l)
			}
			mu.Unlock()
			g, err := e.couvertures.Verifier(ctx, n, "vol", time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("plafond vol retenu par Sinistres : %s (Contrats : 15 000,00 €) ; en DLQ : %d", g.Plafond, len(dl))
		})
	}
}
