package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/audit"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/acces"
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
	autoriser  bool
}

// NewContratService assemble le service. L'horloge est une dépendance comme
// les autres : les tests la fixent.
func NewContratService(uow UnitOfWork, maintenant func() time.Time) *ContratService {
	return &ContratService{uow: uow, maintenant: maintenant}
}

// ExigerAutorisation soumet chaque geste à la politique d'accès du domaine
// (paquet acces, chapitre VII.3), pour l'acteur du contexte de la requête.
func (s *ContratService) ExigerAutorisation() *ContratService {
	s.autoriser = true
	return s
}

// controler applique une règle d'accès, si l'autorisation est exigée ; un
// contrat qui ne regarde pas l'acteur est dit introuvable. Un refus porte
// l'entrée du journal d'audit qui le consigne (voir consigner).
func (s *ContratService) controler(ctx context.Context, geste string, n contrat.Numero, quoi string,
	regle func(acces.Acteur) error) error {
	if !s.autoriser {
		return nil
	}
	err := regle(acces.Du(ctx))
	if err == nil {
		return nil
	}
	e := s.entree(ctx, geste, n, quoi)
	if errors.Is(err, acces.ErrInvisible) {
		e.Decision = audit.Introuvable
		return &refusConsigne{e, fmt.Errorf("contrat %s : %w", n, ErrIntrouvable)}
	}
	e.Decision = audit.Refuse
	var r acces.Refus
	if errors.As(err, &r) {
		e.Motif = r.Motif
	}
	return &refusConsigne{e, err}
}

// entree prépare l'entrée du journal d'audit d'un geste de l'acteur.
func (s *ContratService) entree(ctx context.Context, geste string, n contrat.Numero, quoi string) audit.Entree {
	a := acces.Du(ctx)
	roles := make([]string, len(a.Roles))
	for i, r := range a.Roles {
		roles[i] = string(r)
	}
	return audit.Entree{Le: s.maintenant(), ActeurID: a.ID, Acteur: a.Identifiant, Roles: roles,
		Geste: geste, Objet: string(n), Quoi: quoi}
}

// inscrire consigne un geste permis, dans sa transaction.
func (s *ContratService) inscrire(ctx context.Context, r Repositories, geste string, n contrat.Numero, quoi string, version int) error {
	if r.Audit == nil {
		return nil
	}
	e := s.entree(ctx, geste, n, quoi)
	e.Decision, e.Version = audit.Permis, version
	return r.Audit.Inscrire(ctx, e)
}

// refusConsigne : un geste refusé, à consigner au journal une fois sa
// transaction annulée.
type refusConsigne struct {
	entree audit.Entree
	err    error
}

func (r *refusConsigne) Error() string { return r.err.Error() }
func (r *refusConsigne) Unwrap() error { return r.err }

// consigner inscrit au journal, dans une transaction à elle, le refus que
// porte err ; err est rendue telle quelle. Si le journal ne peut pas
// l'inscrire, l'erreur le dit : un refus non consigné ne passe pas en
// silence.
func (s *ContratService) consigner(ctx context.Context, err error) error {
	var r *refusConsigne
	if !errors.As(err, &r) {
		return err
	}
	if e := s.uow.Do(ctx, func(ctx context.Context, rs Repositories) error {
		if rs.Audit == nil {
			return nil
		}
		return rs.Audit.Inscrire(ctx, r.entree)
	}); e != nil {
		return fmt.Errorf("consigner le refus : %w", e)
	}
	return err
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
	// Ni le nom ni le courriel de l'assuré : le contrat le désigne déjà, et
	// le journal d'audit ne s'efface pas (chapitre VII.5).
	quoi := fmt.Sprintf("%d garantie(s), effet %s", len(cmd.Garanties), cmd.Effet.Format(time.DateOnly))
	if err := s.controler(ctx, "souscrire", cmd.Numero, quoi, acces.Gerer); err != nil {
		return nil, s.consigner(ctx, err)
	}
	c, err := contrat.Souscrire(cmd.Numero, cmd.Assure, cmd.Bien, cmd.Effet, cmd.Garanties, s.maintenant())
	if err != nil {
		return nil, err
	}
	err = s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		if err := r.Contrats.Creer(ctx, c); err != nil {
			return err
		}
		if err := s.inscrire(ctx, r, "souscrire", cmd.Numero, quoi, 1); err != nil {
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
		if c, err = r.Contrats.Lire(ctx, n); err != nil {
			return err
		}
		return s.controler(ctx, "lire-contrat", n, "", func(a acces.Acteur) error { return acces.Voir(a, c.Assure().Courriel) })
	})
	return c, s.consigner(ctx, err)
}

// Page est une page de contrats ; Suivant est le curseur de la suivante
// (vide s'il n'y en a pas).
type Page struct {
	Contrats []*contrat.Contrat
	Suivant  contrat.Numero
}

// Lister renvoie une page de contrats, par numéro croissant.
func (s *ContratService) Lister(ctx context.Context, f Filtre) (Page, error) {
	regle := func(a acces.Acteur) error {
		var err error
		f.Courriel, err = acces.Lister(a, f.Courriel)
		return err
	}
	if err := s.controler(ctx, "lister-contrats", "", "", regle); err != nil {
		return Page{}, s.consigner(ctx, err)
	}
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
// domaine : ce qu'elle fait, et qui peut la donner.
type Commande struct {
	// Geste est son nom au journal d'audit (l'operationId de l'API), Quoi
	// ce qu'elle demande, en clair.
	Geste, Quoi string
	// Faire applique la commande au contrat.
	Faire func(c *contrat.Contrat, maintenant time.Time) error
	// Regle dit si l'acteur peut la donner, sur ce contrat. Nulle : la
	// commande est réservée aux gestionnaires (refuser par défaut).
	Regle func(a acces.Acteur, c *contrat.Contrat) error
}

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
		return nil, s.consigner(ctx, fmt.Errorf("contrat %s : %w", n, err))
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
		regle := cmd.Regle
		if regle == nil {
			regle = func(a acces.Acteur, _ *contrat.Contrat) error { return acces.Gerer(a) }
		}
		// La décision porte sur le contrat que la commande va modifier, lu
		// dans la même transaction.
		if err := s.controler(ctx, cmd.Geste, n, cmd.Quoi, func(a acces.Acteur) error {
			if err := acces.Voir(a, c.Assure().Courriel); err != nil {
				return err
			}
			return regle(a, c)
		}); err != nil {
			return err
		}
		if attendue != nil && *attendue != c.Version() {
			return fmt.Errorf("version %d attendue, contrat en version %d : %w", *attendue, c.Version(), ErrVersionPerimee)
		}
		if err := cmd.Faire(c, s.maintenant()); err != nil {
			return err
		}
		if err := r.Contrats.Enregistrer(ctx, c); err != nil {
			return err
		}
		if err := s.inscrire(ctx, r, cmd.Geste, n, cmd.Quoi, c.Version()+1); err != nil {
			return err
		}
		return r.Outbox.Add(ctx, c.RetirerEvenements()...)
	})
}

// Les commandes du contrat.

// AjouterGarantie souscrit une garantie de plus.
func AjouterGarantie(g contrat.Garantie) Commande {
	return Commande{Geste: "ajouter-garantie", Quoi: fmt.Sprintf("%s, plafond %s", g.Nature, g.Plafond),
		Faire: func(c *contrat.Contrat, m time.Time) error { return c.AjouterGarantie(g, m) }}
}

// RetirerGarantie retire une garantie.
func RetirerGarantie(n contrat.Nature) Commande {
	return Commande{Geste: "retirer-garantie", Quoi: string(n),
		Faire: func(c *contrat.Contrat, m time.Time) error { return c.RetirerGarantie(n, m) }}
}

// ModifierPlafond change le plafond d'une garantie, dans la délégation de
// l'acteur, à compter du jour de la saisie.
func ModifierPlafond(n contrat.Nature, p valeur.Montant) Commande {
	return ModifierPlafondAu(n, p, time.Time{})
}

// effetOu : la date d'effet demandée, ou le jour de la saisie si elle est
// nulle.
func effetOu(effet, m time.Time) time.Time {
	if effet.IsZero() {
		return m
	}
	return effet
}

// au écrit la date d'effet dans le journal d'audit, si elle est donnée.
func au(effet time.Time) string {
	if effet.IsZero() {
		return ""
	}
	return ", effet au " + effet.Format(time.DateOnly)
}

// ModifierPlafondAu change le plafond à compter du jour effet (chapitre
// V.8) : un avenant rétroactif si effet précède la saisie.
func ModifierPlafondAu(n contrat.Nature, p valeur.Montant, effet time.Time) Commande {
	return Commande{
		Geste: "modifier-plafond", Quoi: fmt.Sprintf("%s : %s", n, p) + au(effet),
		Faire: func(c *contrat.Contrat, m time.Time) error {
			return c.Amender(effetOu(effet, m), contrat.PorterPlafond(n, p), m)
		},
		Regle: func(a acces.Acteur, c *contrat.Contrat) error {
			ancien := valeur.Montant{}
			for _, g := range c.Garanties() {
				if g.Nature == n {
					ancien = g.Plafond
				}
			}
			return acces.ModifierPlafond(a, ancien, p)
		},
	}
}

// ChangerBien enregistre un déménagement.
func ChangerBien(b contrat.Bien) Commande {
	return Commande{Geste: "changer-de-bien", Quoi: fmt.Sprintf("%s, valeur %s", b.Adresse, b.Valeur),
		Faire: func(c *contrat.Contrat, m time.Time) error { return c.ChangerBien(b, m) }}
}

// Suspendre suspend le contrat à compter du jour effet, faute de prime
// payée : il ne couvre plus rien jusqu'à sa remise en vigueur.
func Suspendre(effet time.Time, motif string) Commande {
	return Commande{Geste: "suspendre", Quoi: strings.TrimSpace(motif) + au(effet),
		Faire: func(c *contrat.Contrat, m time.Time) error {
			return c.Amender(effetOu(effet, m), contrat.Suspension(motif), m)
		}}
}

// RemettreEnVigueur lève la suspension à compter du jour effet.
func RemettreEnVigueur(effet time.Time) Commande {
	return Commande{Geste: "remettre-en-vigueur", Quoi: strings.TrimPrefix(au(effet), ", "),
		Faire: func(c *contrat.Contrat, m time.Time) error {
			return c.Amender(effetOu(effet, m), contrat.RemiseEnVigueur(), m)
		}}
}

// Couverture rend les garanties qui s'appliquaient le jour jour, telles
// qu'on les connaissait à l'instant connuLe (maintenant, s'il est nul), et
// cet instant.
func (s *ContratService) Couverture(ctx context.Context, n contrat.Numero, jour, connuLe time.Time) (contrat.Version, time.Time, error) {
	c, err := s.Lire(ctx, n)
	if err != nil {
		return contrat.Version{}, connuLe, err
	}
	if connuLe.IsZero() {
		connuLe = s.maintenant().UTC()
	}
	v, err := c.Couverture(jour, connuLe)
	return v, connuLe, err
}

// Resilier met fin au contrat.
func Resilier(fin time.Time, motif string) Commande {
	return Commande{
		Geste: "resilier", Quoi: fmt.Sprintf("fin %s : %s", fin.Format(time.DateOnly), motif),
		Faire: func(c *contrat.Contrat, m time.Time) error { return c.Resilier(fin, motif, m) },
		Regle: func(a acces.Acteur, c *contrat.Contrat) error { return acces.Resilier(a, c.Assure().Courriel) },
	}
}
