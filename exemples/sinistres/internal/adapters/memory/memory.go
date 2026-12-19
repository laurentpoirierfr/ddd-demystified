// Package memory implémente les ports en mémoire : pour les tests des cas
// d'usage, et pour faire tourner l'application sans base. L'unité de travail
// est transactionnelle : f travaille sur une copie de l'état, gardée
// seulement si f réussit.
package memory

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
)

type state struct {
	couvertures map[string]couverture.Etat
	inbox       map[string]bool
}

func (s state) clone() state {
	c := state{couvertures: make(map[string]couverture.Etat, len(s.couvertures)), inbox: maps.Clone(s.inbox)}
	for n, e := range s.couvertures {
		e.Garanties, e.Changements = slices.Clone(e.Garanties), slices.Clone(e.Changements)
		c.couvertures[n] = e
	}
	return c
}

// Store est la base en mémoire. Les transactions sont exécutées l'une après
// l'autre : Do ne doit pas être appelée depuis une autre Do.
type Store struct {
	mu    sync.Mutex
	state state
}

// NewStore crée une base vide.
func NewStore() *Store {
	return &Store{state: state{couvertures: map[string]couverture.Etat{}, inbox: map[string]bool{}}}
}

// Do exécute f dans une transaction.
func (s *Store) Do(ctx context.Context, f func(ctx context.Context, r app.Repositories) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx := &txState{s.state.clone()}
	if err := f(ctx, app.Repositories{Couvertures: tx, Inbox: tx}); err != nil {
		return err // la copie est abandonnée : annulation
	}
	s.state = tx.state
	return nil
}

type txState struct{ state }

func (t *txState) Creer(_ context.Context, c *couverture.Couverture) error {
	if _, existe := t.couvertures[c.Contrat()]; existe {
		return fmt.Errorf("couverture %s : %w", c.Contrat(), app.ErrDejaExistant)
	}
	e := c.Etat()
	e.Version = 1
	t.couvertures[c.Contrat()] = e
	return nil
}

func (t *txState) Lire(_ context.Context, contrat string) (*couverture.Couverture, error) {
	e, ok := t.couvertures[contrat]
	if !ok {
		return nil, fmt.Errorf("couverture %s : %w", contrat, app.ErrIntrouvable)
	}
	return couverture.Reconstituer(e), nil
}

func (t *txState) Enregistrer(_ context.Context, c *couverture.Couverture) error {
	cur, ok := t.couvertures[c.Contrat()]
	if !ok {
		return fmt.Errorf("couverture %s : %w", c.Contrat(), app.ErrIntrouvable)
	}
	if cur.Version != c.Version() {
		return fmt.Errorf("couverture %s : %w", c.Contrat(), app.ErrConflit)
	}
	e := c.Etat()
	e.Version++
	t.couvertures[c.Contrat()] = e
	return nil
}

func (t *txState) MarkProcessed(_ context.Context, consumer, messageID string) (bool, error) {
	cle := consumer + "/" + messageID
	if t.inbox[cle] {
		return false, nil
	}
	t.inbox[cle] = true
	return true, nil
}
