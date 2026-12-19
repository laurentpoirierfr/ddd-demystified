package messaging_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
)

// Les démonstrations du chapitre V.4.3 : elles affichent ce qu'elles
// constatent (go test -v -run TestDemo).

// publierAvecID publie un message de Contrats avec un Nats-Msg-Id choisi, et
// rend l'accusé du stream.
func publierAvecID(t *testing.T, e env, topic string, msg *message.Message, natsID string) *jetstream.PubAck {
	t.Helper()
	js, err := jetstream.New(e.broker.(*messaging.NATS).Conn())
	if err != nil {
		t.Fatal(err)
	}
	nm := nats.NewMsg(topic)
	nm.Data = msg.Payload
	for k, v := range msg.Metadata {
		nm.Header.Set(k, v)
	}
	nm.Header.Set("_watermill_message_uuid", msg.UUID)
	nm.Header.Set(jetstream.MsgIDHeader, natsID)
	ack, err := js.PublishMsg(context.Background(), nm)
	if err != nil {
		t.Fatal(err)
	}
	return ack
}

func lignesInbox(t *testing.T, e env, consumer string) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), "SELECT count(*) FROM processed_messages WHERE consumer = $1", consumer).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Trois publications du même « plafond modifié » : le stream en écarte une,
// la boîte de réception une autre.
func TestDemoDoublons(t *testing.T) {
	e := setup(t, brokers[0].new)
	ctx := context.Background()
	n := numero()
	topic, souscription := evenement(ctx, "contrat.souscrit.v1", n, souscrit(n))
	publierAvecID(t, e, topic, souscription, souscription.UUID)
	topic, msg := evenement(ctx, "contrat.plafond-modifie.v1", n, plafond(n, 500000))

	ack := publierAvecID(t, e, topic, msg, msg.UUID)
	t.Logf("1. publication du plafond (Nats-Msg-Id = ce-id)      : doublon écarté par le stream = %v", ack.Duplicate)
	ack = publierAvecID(t, e, topic, msg, msg.UUID)
	t.Logf("2. même Nats-Msg-Id, dans la fenêtre de %v           : doublon écarté par le stream = %v", messaging.DuplicatesWindow, ack.Duplicate)
	ack = publierAvecID(t, e, topic, msg, "relais-redemarre-"+msg.UUID)
	t.Logf("3. même ce-id, autre Nats-Msg-Id (hors fenêtre)      : doublon écarté par le stream = %v", ack.Duplicate)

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
	t.Logf("livraisons au consommateur        : %d (la souscription, et le plafond deux fois)", livraisons.Load())
	t.Logf("appliquées à la couverture        : %d", appliques.Load())
	t.Logf("lignes de la boîte de réception   : %d", lignesInbox(t, e, app.ConsommateurCouvertures))
	for _, ch := range c.Changements() {
		t.Logf("  changement : %s", ch.Quoi)
	}
	if livraisons.Load() != 3 || appliques.Load() != 2 || len(c.Changements()) != 2 {
		t.Errorf("%d livraisons, %d appliquées, %d changements", livraisons.Load(), appliques.Load(), len(c.Changements()))
	}
}

// Ce que Sinistres ne connaît pas : un type nouveau est ignoré, une version
// nouvelle d'un type connu part en DLQ ; le message suivant passe.
func TestDemoInconnus(t *testing.T) {
	e := setup(t, brokers[0].new)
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
// l'ajout échoue (la base a hoqueté). Avec un message en vol, l'ordre tient ;
// avec cent, le plafond double l'ajout.
func TestDemoOrdre(t *testing.T) {
	e := setup(t, brokers[0].new)
	for _, enVol := range []int{100, 1} {
		t.Run(fmt.Sprintf("en_vol_%d", enVol), func(t *testing.T) {
			ctx := context.Background()
			n := numero()
			cfg := messaging.ConsumerConfig{Name: fmt.Sprintf("ordre-%d", enVol), MaxDeliveries: 5, AckWait: 10 * time.Second,
				Backoff: []time.Duration{300 * time.Millisecond}, EnVol: enVol}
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
					noter("%s → échec passager, relivré plus tard", nom(f))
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
			publier(ctx, t, e, "contrat.souscrit.v1", n, souscrit(n))
			publier(ctx, t, e, "contrat.garantie-ajoutee.v1", n, m{"contrat": n, "le": time.Now(),
				"garantie": m{"nature": "vol", "franchise": fixe300, "plafond_centimes": 800000}})
			publier(ctx, t, e, "contrat.plafond-modifie.v1", n, m{"contrat": n, "nature": "vol",
				"ancien_centimes": 800000, "nouveau_centimes": 1500000, "le": time.Now()})
			waitFor(t, "quatre traitements", func() bool { mu.Lock(); defer mu.Unlock(); return len(journal) == 4 })
			dl := deadLetters(t, e, cfg, n, enVolDLQ(enVol))
			mu.Lock()
			for i, l := range journal {
				t.Logf("%d. %s", i+1, l)
			}
			mu.Unlock()
			g, err := e.couvertures.Verifier(ctx, n, "vol", time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
			t.Logf("plafond vol retenu par Sinistres : %s (Contrats : 15 000,00 €) ; en DLQ : %d", g.Plafond, len(dl))
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func enVolDLQ(enVol int) int {
	if enVol > 1 {
		return 1
	}
	return 0
}
