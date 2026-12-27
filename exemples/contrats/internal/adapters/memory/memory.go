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

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/tarif"
)

type state struct {
	contrats  map[contrat.Numero]contrat.Etat
	outbox    []contrat.Evenement
	courriers []app.Courrier
	inbox     map[string]bool
	grilles   []tarif.Grille
	devis     map[string]tarif.Devis
}

func (s state) clone() state {
	c := state{
		contrats:  make(map[contrat.Numero]contrat.Etat, len(s.contrats)),
		outbox:    slices.Clone(s.outbox),
		courriers: slices.Clone(s.courriers),
		inbox:     maps.Clone(s.inbox),
		grilles:   slices.Clone(s.grilles),
		devis:     maps.Clone(s.devis),
	}
	for n, e := range s.contrats {
		e.Garanties = slices.Clone(e.Garanties)
		c.contrats[n] = e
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
	return &Store{state: state{contrats: map[contrat.Numero]contrat.Etat{}, inbox: map[string]bool{}, devis: map[string]tarif.Devis{}}}
}

// Do exécute f dans une transaction.
func (s *Store) Do(ctx context.Context, f func(ctx context.Context, r app.Repositories) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx := &txState{s.state.clone()}
	if err := f(ctx, app.Repositories{Contrats: tx, Outbox: tx, Courriers: courriers{tx}, Inbox: tx, Tarifs: tarifs{tx}}); err != nil {
		return err // la copie est abandonnée : annulation
	}
	s.state = tx.state
	return nil
}

// Evenements renvoie les événements enregistrés dans l'outbox (pour les
// tests).
func (s *Store) Evenements() []contrat.Evenement {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.state.outbox)
}

type txState struct{ state }

func (t *txState) Creer(_ context.Context, c *contrat.Contrat) error {
	if _, existe := t.contrats[c.Numero()]; existe {
		return fmt.Errorf("contrat %s : %w", c.Numero(), app.ErrDejaExistant)
	}
	e := c.Etat()
	e.Version = 1
	t.contrats[c.Numero()] = e
	return nil
}

func (t *txState) Lire(_ context.Context, n contrat.Numero) (*contrat.Contrat, error) {
	e, ok := t.contrats[n]
	if !ok {
		return nil, fmt.Errorf("contrat %s : %w", n, app.ErrIntrouvable)
	}
	return contrat.Reconstituer(e)
}

func (t *txState) Lister(_ context.Context, f app.Filtre) ([]*contrat.Contrat, error) {
	var res []*contrat.Contrat
	for _, n := range slices.Sorted(maps.Keys(t.contrats)) {
		e := t.contrats[n]
		if (f.Courriel != "" && e.Assure.Courriel != f.Courriel) || (f.Apres != "" && n <= f.Apres) {
			continue
		}
		c, err := contrat.Reconstituer(e)
		if err != nil {
			return nil, err
		}
		res = append(res, c)
		if len(res) == f.Limite {
			break
		}
	}
	return res, nil
}

func (t *txState) Enregistrer(_ context.Context, c *contrat.Contrat) error {
	cur, ok := t.contrats[c.Numero()]
	if !ok {
		return fmt.Errorf("contrat %s : %w", c.Numero(), app.ErrIntrouvable)
	}
	if cur.Version != c.Version() {
		return fmt.Errorf("contrat %s : %w", c.Numero(), app.ErrConflit)
	}
	e := c.Etat()
	e.Version++
	t.contrats[c.Numero()] = e
	return nil
}

func (t *txState) Add(_ context.Context, evenements ...contrat.Evenement) error {
	t.outbox = append(t.outbox, evenements...)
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

// courriers implémente CourrierRepository : ses méthodes portent les mêmes
// noms que celles du dépôt des contrats.
type courriers struct{ t *txState }

func (c courriers) Creer(_ context.Context, x app.Courrier) error {
	c.t.courriers = append(c.t.courriers, x)
	return nil
}

func (c courriers) ListerParContrat(_ context.Context, n contrat.Numero) ([]app.Courrier, error) {
	var res []app.Courrier
	for _, x := range c.t.courriers {
		if x.Contrat == n {
			res = append(res, x)
		}
	}
	return res, nil
}

// tarifs implémente TarifRepository (chapitre V.9).
type tarifs struct{ t *txState }

func (r tarifs) ListerGrilles(_ context.Context, nom string) ([]tarif.Grille, error) {
	var res []tarif.Grille
	for _, g := range r.t.grilles {
		if g.Nom == nom {
			res = append(res, g)
		}
	}
	return res, nil
}

func (r tarifs) LireGrille(_ context.Context, id int64) (tarif.Grille, error) {
	for _, g := range r.t.grilles {
		if g.ID == id {
			return g, nil
		}
	}
	return tarif.Grille{}, fmt.Errorf("grille %d : %w", id, app.ErrIntrouvable)
}

func (r tarifs) PublierGrille(_ context.Context, g tarif.Grille) (int64, error) {
	for _, x := range r.t.grilles {
		if x.Nom == g.Nom && x.Depuis.Equal(g.Depuis) && x.Version == g.Version {
			return 0, fmt.Errorf("%s : %w", g.Ref(), app.ErrDejaExistant)
		}
	}
	g.ID = int64(len(r.t.grilles) + 1)
	r.t.grilles = append(r.t.grilles, g)
	return g.ID, nil
}

func (r tarifs) CreerDevis(_ context.Context, d tarif.Devis) error {
	r.t.devis[d.ID] = d
	return nil
}

func (r tarifs) LireDevis(_ context.Context, id string) (tarif.Devis, error) {
	d, ok := r.t.devis[id]
	if !ok {
		return tarif.Devis{}, fmt.Errorf("devis %s : %w", id, app.ErrIntrouvable)
	}
	return d, nil
}
