// Package app contient les cas d'usage du contexte Sinistres, et les ports
// (interfaces) dont ils ont besoin. Il ne dépend que du domaine.
package app

import (
	"context"
	"errors"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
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

// Repositories donne accès aux dépôts, tous dans la même transaction.
type Repositories struct {
	Couvertures CouvertureRepository
	Inbox       Inbox
}

// UnitOfWork exécute f dans une transaction : tout ce que f écrit est
// enregistré si f réussit, et rien sinon.
type UnitOfWork interface {
	Do(ctx context.Context, f func(ctx context.Context, r Repositories) error) error
}
