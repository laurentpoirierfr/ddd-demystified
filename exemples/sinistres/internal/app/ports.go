// Package app contient les cas d'usage du contexte Sinistres, et les ports
// (interfaces) dont ils ont besoin. Il ne dépend que du domaine.
package app

import (
	"context"
	"errors"

	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/audit"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
)

// Erreurs des ports, reconnues par errors.Is.
var (
	ErrIntrouvable  = errors.New("introuvable")
	ErrConflit      = errors.New("modification concurrente")
	ErrDejaExistant = errors.New("déjà existant")
)

// CouvertureRepository range les couvertures.
type CouvertureRepository interface {
	Creer(ctx context.Context, c *couverture.Couverture) error
	Lire(ctx context.Context, contrat string) (*couverture.Couverture, error)
	// Enregistrer écrit la couverture si la base contient encore la version
	// lue, et l'incrémente ; sinon ErrConflit.
	Enregistrer(ctx context.Context, c *couverture.Couverture) error
}

// Inbox rend un consommateur idempotent : un message livré deux fois n'est
// traité qu'une fois.
type Inbox interface {
	// MarkProcessed enregistre le message, et renvoie faux s'il l'était déjà.
	MarkProcessed(ctx context.Context, consumer, messageID string) (bool, error)
}

// Idempotence retient les déclarations déjà traitées, par la clé que le
// client a fournie : une déclaration rejouée (double clic, nouvel essai
// après une coupure) retrouve le dossier ouvert la première fois.
type Idempotence interface {
	// Retenir associe la clé à l'empreinte de la demande et au dossier ouvert,
	// et renvoie faux si la clé était déjà retenue.
	Retenir(ctx context.Context, cle, empreinte, numero string, le time.Time) (bool, error)
	// Retrouver rend l'empreinte et le numéro retenus pour la clé ;
	// ErrIntrouvable si elle ne l'est pas.
	Retrouver(ctx context.Context, cle string) (empreinte, numero string, err error)
}

// SinistreRepository range les dossiers de sinistre.
type SinistreRepository interface {
	// Prochain réserve le numéro du prochain sinistre.
	Prochain(ctx context.Context) (string, error)
	Creer(ctx context.Context, s *sinistre.Sinistre) error
	Lire(ctx context.Context, numero string) (*sinistre.Sinistre, error)
	// Enregistrer écrit le sinistre si la base contient encore la version
	// lue, et l'incrémente ; sinon ErrConflit.
	Enregistrer(ctx context.Context, s *sinistre.Sinistre) error
	// DuContrat rend les sinistres d'un contrat.
	DuContrat(ctx context.Context, contrat string) ([]*sinistre.Sinistre, error)
}

// Outbox enregistre les commandes pour Indemnisation dans la transaction en
// cours ; un relais les envoie ensuite.
type Outbox interface {
	Add(ctx context.Context, commandes ...sinistre.Commande) error
}

// EcheanceDue est une échéance arrivée à terme, réservée pour être traitée.
type EcheanceDue struct {
	ID int64
	sinistre.Echeance
}

// Echeancier garde les échéances des sinistres.
type Echeancier interface {
	Planifier(ctx context.Context, echeances ...sinistre.Echeance) error
	// ProchaineDue réserve la plus ancienne échéance arrivée à terme et non
	// traitée, que n'a pas déjà réservée une autre transaction ; ErrIntrouvable
	// s'il n'y en a pas.
	ProchaineDue(ctx context.Context, maintenant time.Time) (EcheanceDue, error)
	Traitee(ctx context.Context, id int64, le time.Time) error
}

// Repositories donne accès aux dépôts, tous dans la même transaction.
type Repositories struct {
	Couvertures CouvertureRepository
	Sinistres   SinistreRepository
	Echeances   Echeancier
	Outbox      Outbox
	Journal     Journal
	Inbox       Inbox
	Idempotence Idempotence
	// Audit : le journal des décisions (chapitre VII.4). Nul : rien n'est
	// inscrit (la base en mémoire des tests).
	Audit Audit
}

// Audit inscrit une décision au journal, dans la transaction du geste.
type Audit interface {
	Inscrire(ctx context.Context, e audit.Entree) error
}

// UnitOfWork exécute f dans une transaction : tout ce que f écrit est
// enregistré si f réussit, et rien sinon.
type UnitOfWork interface {
	Do(ctx context.Context, f func(ctx context.Context, r Repositories) error) error
}
