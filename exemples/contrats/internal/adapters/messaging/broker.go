package messaging

import (
	"context"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/config"
)

// Broker est le journal des événements vu des binaires : Redpanda en
// production, et une interface pour que les tests et la messagerie ne
// dépendent que de ce qu'ils utilisent.
type Broker interface {
	// Name renvoie « redpanda ».
	Name() string
	// Publisher publie les messages (forwarder, DLQ). Il est utilisable même
	// si le broker est indisponible au démarrage : la publication échoue
	// alors, et sera réessayée.
	Publisher() message.Publisher
	// EnsureTopology crée ou met à jour ce dont les binaires ont besoin
	// (topics) : idempotent.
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
	Redpanda RedpandaConfig
}

// OptionsFrom traduit la configuration des binaires.
func OptionsFrom(cfg config.Config) Options {
	r := cfg.Messaging.Redpanda
	return Options{Redpanda: RedpandaConfig{Brokers: r.Brokers, Partitions: r.Partitions, ReplicationFactor: r.ReplicationFactor,
		User: r.User, Password: r.Password}}
}

// NewBroker crée le broker : Redpanda, le journal des événements.
func NewBroker(o Options, logger watermill.LoggerAdapter) (Broker, error) {
	return NewRedpanda(o.Redpanda, logger)
}
