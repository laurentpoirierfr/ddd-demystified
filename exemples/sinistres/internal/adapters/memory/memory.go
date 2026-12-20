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
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
)

type state struct {
	couvertures map[string]couverture.Etat
	sinistres   map[string]sinistre.Photo
	echeances   []echeance
	commandes   []sinistre.Commande
	evenements  []sinistre.Evenement
	inbox       map[string]bool
	cles        map[string]cleRetenue
}

type cleRetenue struct{ empreinte, numero string }

type echeance struct {
	app.EcheanceDue
	traitee bool
}

func (s state) clone() state {
	c := state{couvertures: make(map[string]couverture.Etat, len(s.couvertures)), inbox: maps.Clone(s.inbox), cles: maps.Clone(s.cles),
		sinistres: make(map[string]sinistre.Photo, len(s.sinistres)),
		echeances: slices.Clone(s.echeances), commandes: slices.Clone(s.commandes), evenements: slices.Clone(s.evenements)}
	for n, e := range s.couvertures {
		e.Garanties, e.Changements = slices.Clone(e.Garanties), slices.Clone(e.Changements)
		c.couvertures[n] = e
	}
	for n, p := range s.sinistres {
		p.Historique = slices.Clone(p.Historique)
		c.sinistres[n] = p
	}
	return c
}

// Store est la base en mémoire. Les transactions sont exécutées l'une après
// l'autre : Do ne doit pas être appelée depuis une autre Do.
type Store struct {
	mu    sync.Mutex
	state state
	// numero vit hors des transactions, comme une séquence PostgreSQL : un
	// numéro réservé par une transaction annulée n'est jamais rendu.
	numero int
}

// NewStore crée une base vide.
func NewStore() *Store {
	return &Store{state: state{couvertures: map[string]couverture.Etat{}, sinistres: map[string]sinistre.Photo{}, inbox: map[string]bool{},
		cles: map[string]cleRetenue{}}}
}

// Evenements rend les événements publiés dans le journal, dans l'ordre.
func (s *Store) Evenements() []sinistre.Evenement {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.state.evenements)
}

// Commandes rend les commandes écrites dans l'outbox, dans l'ordre.
func (s *Store) Commandes() []sinistre.Commande {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.state.commandes)
}

// Do exécute f dans une transaction.
func (s *Store) Do(ctx context.Context, f func(ctx context.Context, r app.Repositories) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx := &txState{s.state.clone(), &s.numero}
	if err := f(ctx, app.Repositories{Couvertures: tx, Sinistres: sinistres{tx}, Echeances: echeancier{tx},
		Outbox: outbox{tx}, Journal: outbox{tx}, Inbox: tx, Idempotence: idempotence{tx}}); err != nil {
		return err // la copie est abandonnée : annulation
	}
	s.state = tx.state
	return nil
}

type txState struct {
	state
	numero *int
}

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

type idempotence struct{ *txState }

func (t idempotence) Retenir(_ context.Context, cle, empreinte, numero string, _ time.Time) (bool, error) {
	if _, ok := t.cles[cle]; ok {
		return false, nil
	}
	t.cles[cle] = cleRetenue{empreinte, numero}
	return true, nil
}

func (t idempotence) Retrouver(_ context.Context, cle string) (string, string, error) {
	c, ok := t.cles[cle]
	if !ok {
		return "", "", fmt.Errorf("clé %s : %w", cle, app.ErrIntrouvable)
	}
	return c.empreinte, c.numero, nil
}

type sinistres struct{ *txState }

func (t sinistres) Prochain(context.Context) (string, error) {
	*t.numero++
	return fmt.Sprintf("S-%06d", *t.numero), nil
}

func (t sinistres) Creer(_ context.Context, s *sinistre.Sinistre) error {
	if _, existe := t.sinistres[s.Numero()]; existe {
		return fmt.Errorf("sinistre %s : %w", s.Numero(), app.ErrDejaExistant)
	}
	p := s.Photo()
	p.Version = 1
	t.sinistres[s.Numero()] = p
	return nil
}

func (t sinistres) Lire(_ context.Context, numero string) (*sinistre.Sinistre, error) {
	p, ok := t.sinistres[numero]
	if !ok {
		return nil, fmt.Errorf("sinistre %s : %w", numero, app.ErrIntrouvable)
	}
	return sinistre.Reconstituer(p), nil
}

func (t sinistres) Enregistrer(_ context.Context, s *sinistre.Sinistre) error {
	cur, ok := t.sinistres[s.Numero()]
	if !ok {
		return fmt.Errorf("sinistre %s : %w", s.Numero(), app.ErrIntrouvable)
	}
	if cur.Version != s.Version() {
		return fmt.Errorf("sinistre %s : %w", s.Numero(), app.ErrConflit)
	}
	p := s.Photo()
	p.Version++
	t.sinistres[s.Numero()] = p
	return nil
}

func (t sinistres) DuContrat(_ context.Context, contrat string) ([]*sinistre.Sinistre, error) {
	var out []*sinistre.Sinistre
	for _, n := range slices.Sorted(maps.Keys(t.sinistres)) {
		if p := t.sinistres[n]; p.Contrat == contrat {
			out = append(out, sinistre.Reconstituer(p))
		}
	}
	return out, nil
}

type echeancier struct{ *txState }

func (t echeancier) Planifier(_ context.Context, es ...sinistre.Echeance) error {
	for _, e := range es {
		t.echeances = append(t.echeances, echeance{EcheanceDue: app.EcheanceDue{ID: int64(len(t.echeances) + 1), Echeance: e}})
	}
	return nil
}

func (t echeancier) ProchaineDue(_ context.Context, maintenant time.Time) (app.EcheanceDue, error) {
	var due *app.EcheanceDue
	for i := range t.echeances {
		e := &t.echeances[i]
		if !e.traitee && !e.Le.After(maintenant) && (due == nil || e.Le.Before(due.Le)) {
			due = &e.EcheanceDue
		}
	}
	if due == nil {
		return app.EcheanceDue{}, app.ErrIntrouvable
	}
	return *due, nil
}

func (t echeancier) Traitee(_ context.Context, id int64, _ time.Time) error {
	t.echeances[id-1].traitee = true
	return nil
}

type outbox struct{ *txState }

func (t outbox) Add(_ context.Context, cs ...sinistre.Commande) error {
	t.commandes = append(t.commandes, cs...)
	return nil
}

func (t outbox) Publier(_ context.Context, es ...sinistre.Evenement) error {
	t.evenements = append(t.evenements, es...)
	return nil
}
