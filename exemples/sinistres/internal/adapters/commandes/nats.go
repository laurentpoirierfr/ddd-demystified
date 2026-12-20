// Package commandes porte la messagerie de la saga d'indemnisation : les
// commandes que Sinistres envoie au contexte Indemnisation, et les réponses
// qu'il en reçoit, par NATS JetStream (chapitre V.5). Ce n'est pas le
// journal des événements de Contrats (paquet messaging, Redpanda) : une
// commande a un destinataire, elle est traitée une fois, puis elle
// disparaît.
package commandes

import (
	"context"
	"fmt"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wmnats "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// La topologie JetStream. Chaque destinataire a sa file : un stream en
// rétention « file de travail » (WorkQueuePolicy), d'où un message
// disparaît dès qu'il est acquitté.
const (
	// StreamIndemnisation reçoit les commandes adressées à Indemnisation.
	StreamIndemnisation   = "INDEMNISATION"
	SujetsIndemnisation   = "indemnisation.>"
	StreamSinistres       = "SINISTRES"
	SujetsSinistres       = "sinistres.>"
	StreamDLQ             = "DLQ_SINISTRES"
	SujetsDLQ             = "dlq.sinistres.>"
	DLQMaxAge             = 30 * 24 * time.Hour // le temps de les examiner
	FenetreDoublons       = 2 * time.Minute     // Nats-Msg-Id identiques écartés pendant cette durée
	delaiConnexion        = 5 * time.Second
	ConsommateurReponses  = "reglements"
	SujetDLQReponses      = "dlq.sinistres.reglements"
	ConsommateurCommandes = "indemnisation" // le consommateur d'Indemnisation, pour la démonstration
)

// Connect ouvre une connexion à NATS, qui se rétablit d'elle-même : une
// coupure ne fait pas échouer le programme, et la sonde la signale.
func Connect(url, name string) (*nats.Conn, error) {
	return nats.Connect(url,
		nats.Name(name),
		nats.Timeout(delaiConnexion),
		nats.MaxReconnects(-1),
		nats.RetryOnFailedConnect(true),
	)
}

// Check vérifie la connexion.
func Check(conn *nats.Conn) func(context.Context) error {
	return func(context.Context) error {
		if s := conn.Status(); s != nats.CONNECTED {
			return fmt.Errorf("NATS %s", s)
		}
		return nil
	}
}

// EnsureStreams crée ou met à jour les streams. Chaque service crée ceux
// qu'il utilise, avec les mêmes réglages : ils peuvent démarrer dans
// n'importe quel ordre.
func EnsureStreams(ctx context.Context, conn *nats.Conn) (jetstream.JetStream, error) {
	js, err := jetstream.New(conn)
	if err != nil {
		return nil, err
	}
	for _, s := range []jetstream.StreamConfig{
		{Name: StreamIndemnisation, Subjects: []string{SujetsIndemnisation}, Retention: jetstream.WorkQueuePolicy,
			Storage: jetstream.FileStorage, Duplicates: FenetreDoublons},
		{Name: StreamSinistres, Subjects: []string{SujetsSinistres}, Retention: jetstream.WorkQueuePolicy,
			Storage: jetstream.FileStorage, Duplicates: FenetreDoublons},
		{Name: StreamDLQ, Subjects: []string{SujetsDLQ}, Storage: jetstream.FileStorage, MaxAge: DLQMaxAge,
			Duplicates: FenetreDoublons},
	} {
		if _, err := js.CreateOrUpdateStream(ctx, s); err != nil {
			return nil, fmt.Errorf("stream %s: %w", s.Name, err)
		}
	}
	return js, nil
}

// NewPublisher publie dans JetStream, sur le sujet égal au topic
// (indemnisation.regler…), avec accusé de réception du serveur et l'en-tête
// Nats-Msg-Id égal à l'identifiant du message : un message republié par le
// relais dans la fenêtre de deux minutes est écarté par le stream.
func NewPublisher(conn *nats.Conn, logger watermill.LoggerAdapter) (message.Publisher, error) {
	return wmnats.NewPublisherWithNatsConn(conn, wmnats.PublisherPublishConfig{
		Marshaler:         &wmnats.NATSMarshaler{}, // métadonnées en en-têtes NATS, corps brut
		SubjectCalculator: wmnats.DefaultSubjectCalculator,
		JetStream:         wmnats.JetStreamConfig{AutoProvision: false, TrackMsgID: true},
	}, logger)
}
