package messaging

import (
	"context"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/config"
)

// Broker est le broker vu du consommateur. Le squelette d'origine offrait
// aussi Redpanda ; Sinistres ne l'a pas gardé : les événements de Contrats y
// sont répartis en un topic par type, et Kafka ne garde pas l'ordre d'un
// topic à l'autre. Or la vue des couvertures dépend de cet ordre.
type Broker interface {
	// Name renvoie « nats ».
	Name() string
	// Publisher publie les messages (DLQ). Il est utilisable même
	// si le broker est indisponible au démarrage : la publication échoue
	// alors, et sera réessayée.
	Publisher() message.Publisher
	// EnsureTopology crée ou met à jour ce dont les binaires ont besoin
	// (streams, topics, consommateurs durables) : idempotent.
	EnsureTopology(ctx context.Context, consumers ...ConsumerConfig) error
	// Subscriber crée l'abonnement d'un consommateur.
	Subscriber(c ConsumerConfig) (message.Subscriber, error)
	// SubscribeTopics renvoie les topics auxquels abonner un consommateur.
	SubscribeTopics() []string
	// Check vérifie la connexion, pour la sonde /health/ready.
	Check(ctx context.Context) error
	// Close ferme les connexions.
	Close() error
}

// DLQTopic renvoie le topic de la file des messages morts d'un consommateur.
func DLQTopic(consumer string) string { return "dlq." + consumer }

// WaitForTopology appelle EnsureTopology jusqu'à ce qu'il réussisse, ou que
// ctx soit annulé : un binaire peut démarrer avant le broker, ou pendant une
// coupure.
func WaitForTopology(ctx context.Context, b Broker, retry time.Duration, onError func(error), consumers ...ConsumerConfig) error {
	for {
		err := b.EnsureTopology(ctx, consumers...)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		onError(err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retry):
		}
	}
}

// Options règle le broker.
type Options struct {
	NATSURL string
	Name    string // nom de la connexion (le service)
}

// OptionsFrom traduit la configuration des binaires.
func OptionsFrom(cfg config.Config) Options {
	return Options{NATSURL: cfg.Messaging.NATS.URL, Name: cfg.Service.Name}
}

// NewBroker crée le broker : NATS JetStream.
func NewBroker(o Options, logger watermill.LoggerAdapter) (Broker, error) {
	return NewNATS(o.NATSURL, o.Name, logger)
}
