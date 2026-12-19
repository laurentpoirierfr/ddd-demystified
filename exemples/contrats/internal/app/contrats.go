package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Limites de pagination.
const (
	TaillePage    = 20
	TaillePageMax = 100
)

// ContratService regroupe les cas d'usage du contexte Contrats. Chaque cas
// d'usage suit le même chemin : lire l'agrégat, lui passer la commande,
// enregistrer l'agrégat et ses événements dans la même transaction.
type ContratService struct {
	uow        UnitOfWork
	maintenant func() time.Time
}

// NewContratService assemble le service. L'horloge est une dépendance comme
// les autres : les tests la fixent.
func NewContratService(uow UnitOfWork, maintenant func() time.Time) *ContratService {
	return &ContratService{uow: uow, maintenant: maintenant}
}

// Souscription est la demande d'ouverture d'un contrat.
type Souscription struct {
	Numero    contrat.Numero
	Assure    contrat.Assure
	Bien      contrat.Bien
	Effet     time.Time
	Garanties []contrat.Garantie
}

// Souscrire ouvre un contrat, et enregistre son événement dans la même
// transaction.
func (s *ContratService) Souscrire(ctx context.Context, cmd Souscription) (*contrat.Contrat, error) {
	c, err := contrat.Souscrire(cmd.Numero, cmd.Assure, cmd.Bien, cmd.Effet, cmd.Garanties, s.maintenant())
	if err != nil {
		return nil, err
	}
	err = s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		if err := r.Contrats.Creer(ctx, c); err != nil {
			return err
		}
		return r.Outbox.Add(ctx, c.RetirerEvenements()...)
	})
	if err != nil {
		return nil, fmt.Errorf("souscrire %s : %w", cmd.Numero, err)
	}
	return s.Lire(ctx, cmd.Numero)
}

// Lire lit un contrat ; ErrIntrouvable s'il n'existe pas.
func (s *ContratService) Lire(ctx context.Context, n contrat.Numero) (*contrat.Contrat, error) {
	var c *contrat.Contrat
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		c, err = r.Contrats.Lire(ctx, n)
		return err
	})
	return c, err
}

// Page est une page de contrats ; Suivant est le curseur de la suivante
// (vide s'il n'y en a pas).
type Page struct {
	Contrats []*contrat.Contrat
	Suivant  contrat.Numero
}

// Lister renvoie une page de contrats, par numéro croissant.
func (s *ContratService) Lister(ctx context.Context, f Filtre) (Page, error) {
	if f.Limite <= 0 {
		f.Limite = TaillePage
	}
	f.Limite = min(f.Limite, TaillePageMax)
	voulu := f.Limite
	f.Limite++ // un de plus pour savoir s'il existe une page suivante
	var cs []*contrat.Contrat
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		cs, err = r.Contrats.Lister(ctx, f)
		return err
	})
	if err != nil {
		return Page{}, err
	}
	p := Page{Contrats: cs}
	if len(cs) > voulu {
		p.Contrats = cs[:voulu]
		p.Suivant = cs[voulu-1].Numero()
	}
	return p, nil
}

// Commande est une modification du contrat, exprimée dans le langage du
// domaine.
type Commande func(c *contrat.Contrat, maintenant time.Time) error

// EssaisSurConflit est le nombre de tentatives d'une commande quand une
// écriture concurrente l'a devancée.
const EssaisSurConflit = 3

// Modifier exécute une commande sur un contrat. attendue, si elle n'est pas
// nulle, est la version sur laquelle l'appelant a fondé sa demande : si le
// contrat a changé depuis, ErrVersionPerimee, sans nouvel essai, car la
// personne doit revoir sa décision. Sans version attendue, une écriture
// concurrente (ErrConflit) relance la commande sur le contrat relu, jusqu'à
// EssaisSurConflit fois : le domaine décide à nouveau, sur l'état à jour.
func (s *ContratService) Modifier(ctx context.Context, n contrat.Numero, attendue *int, cmd Commande) (*contrat.Contrat, error) {
	var err error
	for essai := 1; essai <= EssaisSurConflit; essai++ {
		if err = s.tenter(ctx, n, attendue, cmd); !errors.Is(err, ErrConflit) || attendue != nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("contrat %s : %w", n, err)
	}
	return s.Lire(ctx, n)
}

// tenter lit le contrat, lui passe la commande, et enregistre le contrat et
// ses événements, dans une transaction.
func (s *ContratService) tenter(ctx context.Context, n contrat.Numero, attendue *int, cmd Commande) error {
	return s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		c, err := r.Contrats.Lire(ctx, n)
		if err != nil {
			return err
		}
		if attendue != nil && *attendue != c.Version() {
			return fmt.Errorf("version %d attendue, contrat en version %d : %w", *attendue, c.Version(), ErrVersionPerimee)
		}
		if err := cmd(c, s.maintenant()); err != nil {
			return err
		}
		if err := r.Contrats.Enregistrer(ctx, c); err != nil {
			return err
		}
		return r.Outbox.Add(ctx, c.RetirerEvenements()...)
	})
}

// Les commandes du contrat.

// AjouterGarantie souscrit une garantie de plus.
func AjouterGarantie(g contrat.Garantie) Commande {
	return func(c *contrat.Contrat, m time.Time) error { return c.AjouterGarantie(g, m) }
}

// RetirerGarantie retire une garantie.
func RetirerGarantie(n contrat.Nature) Commande {
	return func(c *contrat.Contrat, m time.Time) error { return c.RetirerGarantie(n, m) }
}

// ModifierPlafond change le plafond d'une garantie.
func ModifierPlafond(n contrat.Nature, p valeur.Montant) Commande {
	return func(c *contrat.Contrat, m time.Time) error { return c.ModifierPlafond(n, p, m) }
}

// ChangerBien enregistre un déménagement.
func ChangerBien(b contrat.Bien) Commande {
	return func(c *contrat.Contrat, m time.Time) error { return c.ChangerBien(b, m) }
}

// Resilier met fin au contrat.
func Resilier(fin time.Time, motif string) Commande {
	return func(c *contrat.Contrat, m time.Time) error { return c.Resilier(fin, motif, m) }
}
