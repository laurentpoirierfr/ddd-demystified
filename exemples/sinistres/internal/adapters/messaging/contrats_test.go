package messaging_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/telemetry"
)

// Ce fichier joue le rôle du contexte Contrats : il publie des messages de
// la forme exacte de ceux que publie son outbox (CloudEvents en mode
// binaire, données JSON du langage publié).

// numero donne un numéro de contrat propre au test : un consommateur neuf
// lit le stream depuis le début, et y trouve les contrats des tests
// précédents.
func numero() string { return fmt.Sprintf("H-%09d", rand.Int64N(1e9)) }

// evenement construit un message de Contrats.
func evenement(ctx context.Context, typ, contrat string, data any) (string, *message.Message) {
	b, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	msg := message.NewMessage(uuid.NewString(), b)
	nom := strings.TrimSuffix(strings.TrimPrefix(typ, "contrat."), "."+typ[strings.LastIndex(typ, ".")+1:])
	msg.Metadata.Set(messaging.HeaderSpecVersion, "1.0")
	msg.Metadata.Set(messaging.HeaderID, msg.UUID)
	msg.Metadata.Set(messaging.HeaderType, typ)
	msg.Metadata.Set(messaging.HeaderSource, "assurance/contrats")
	msg.Metadata.Set(messaging.HeaderSubject, contrat)
	msg.Metadata.Set(messaging.HeaderTime, time.Now().UTC().Format(time.RFC3339Nano))
	msg.Metadata.Set(messaging.HeaderContentType, "application/json")
	telemetry.Inject(ctx, msg.Metadata)
	return "contrats." + nom, msg
}

type m = map[string]any

var fixe300 = m{"fixe_centimes": 30000}

func souscrit(contrat string) m {
	return m{"contrat": contrat, "assure": m{"nom": "Claire Martin", "courriel": "martin@example.com"},
		"bien": m{"adresse": "12 rue des Lilas, Lyon", "valeur_centimes": 18000000}, "effet": "2026-01-01",
		"garanties": []m{
			{"nature": "incendie", "franchise": fixe300, "plafond_centimes": 14000000},
			{"nature": "degat-des-eaux", "franchise": fixe300, "plafond_centimes": 200000},
			{"nature": "catastrophe-naturelle", "franchise": m{"pourcent": 10, "min_centimes": 38000, "max_centimes": 150000}, "plafond_centimes": 14000000},
		}, "le": time.Now()}
}

func plafond(contrat string, centimes int64) m {
	return m{"contrat": contrat, "nature": "degat-des-eaux", "ancien_centimes": 200000, "nouveau_centimes": centimes, "le": time.Now()}
}

// publier publie un événement de Contrats.
func publier(ctx context.Context, t *testing.T, e env, typ, contrat string, data any) {
	t.Helper()
	topic, msg := evenement(ctx, typ, contrat, data)
	if err := e.broker.Publisher().Publish(topic, msg); err != nil {
		t.Fatal(err)
	}
}

// publierDeuxFois publie deux fois le même message. Il faut deux
// Nats-Msg-Id différents pour passer la déduplication du stream : c'est le
// cas d'un doublon qu'elle n'a pas vu (au-delà de sa fenêtre, ou relais
// arrêté entre la publication et l'effacement de l'outbox).
func publierDeuxFois(t *testing.T, e env, topic string, msg *message.Message) {
	t.Helper()
	js, err := jetstream.New(e.broker.(*messaging.NATS).Conn())
	if err != nil {
		t.Fatal(err)
	}
	for _, natsID := range []string{"premier", "second"} {
		nm := nats.NewMsg(topic)
		nm.Data = msg.Payload
		for k, v := range msg.Metadata {
			nm.Header.Set(k, v)
		}
		nm.Header.Set("_watermill_message_uuid", msg.UUID)
		nm.Header.Set(jetstream.MsgIDHeader, natsID+"-"+msg.UUID)
		if _, err := js.PublishMsg(context.Background(), nm); err != nil {
			t.Fatal(err)
		}
	}
}
