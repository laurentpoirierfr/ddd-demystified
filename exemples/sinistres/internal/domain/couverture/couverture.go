// Package couverture est la vue que le contexte Sinistres garde des
// contrats : ce qui est couvert, jusqu'à combien, de quand à quand, et ce
// qui a changé récemment. Elle est tenue à jour par les événements du
// contexte Contrats, traduits à l'entrée (adapters/messaging) dans le
// langage des sinistres. Sinistres ne demande jamais rien à Contrats : il
// répond seul à « ce contrat couvre-t-il ce sinistre ? ».
package couverture

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// Nature d'un dommage couvert, avec les codes du contexte Contrats.
type Nature string

// Garantie est ce que Sinistres retient d'une garantie : de quoi calculer
// une indemnité. Vetuste, en pour cent, est arrivée avec la v2 des
// événements de Contrats (chapitre VIII.7) ; zéro pour les garanties v1.
type Garantie struct {
	Nature    Nature
	Franchise valeur.Franchise
	Plafond   valeur.Montant
	Vetuste   int64
}

// Changement est une trace : ce qui a changé dans le contrat, et quand.
// Un sinistre déclaré juste après un relèvement de plafond mérite un
// regard (chapitre V.5).
type Changement struct {
	Le   time.Time
	Quoi string
}

// Erreurs de la vérification d'une couverture.
var (
	ErrHorsPeriode = errors.New("le contrat ne courait pas à cette date")
	ErrNonCouverte = errors.New("garantie non souscrite")
	// ErrFaitIncoherent : le fait ne s'applique pas à cette couverture (un
	// autre contrat, ou une garantie inconnue).
	ErrFaitIncoherent = errors.New("fait incohérent avec la couverture")
)

// Couverture d'un contrat, vue de Sinistres.
type Couverture struct {
	contrat     string
	courriel    string
	adresse     string
	periode     valeur.Periode
	garanties   []Garantie
	changements []Changement
	version     int
}

// Ouvrir crée la couverture d'un contrat souscrit.
func Ouvrir(f ContratOuvert) *Couverture {
	return &Couverture{contrat: f.Numero, courriel: f.Courriel, adresse: f.Adresse,
		periode: valeur.NouvellePeriode(f.Effet), garanties: slices.Clone(f.Garanties),
		changements: []Changement{{f.Le, "souscription"}}}
}

// Appliquer tient la couverture à jour d'un fait survenu dans Contrats.
func (c *Couverture) Appliquer(f Fait) error {
	if f.Contrat() != c.contrat {
		return fmt.Errorf("%w : %s appliqué à %s", ErrFaitIncoherent, f.Contrat(), c.contrat)
	}
	i := func(n Nature) int {
		return slices.IndexFunc(c.garanties, func(g Garantie) bool { return g.Nature == n })
	}
	var quoi string
	switch f := f.(type) {
	case GarantieAjoutee:
		if i(f.Garantie.Nature) >= 0 {
			return fmt.Errorf("%w : %s déjà couverte", ErrFaitIncoherent, f.Garantie.Nature)
		}
		c.garanties = append(c.garanties, f.Garantie)
		quoi = "garantie " + string(f.Garantie.Nature) + " ajoutée"
	case GarantieRetiree:
		k := i(f.Nature)
		if k < 0 {
			return fmt.Errorf("%w : %s non couverte", ErrFaitIncoherent, f.Nature)
		}
		c.garanties = slices.Delete(c.garanties, k, k+1)
		quoi = "garantie " + string(f.Nature) + " retirée"
	case PlafondChange:
		k := i(f.Nature)
		if k < 0 {
			return fmt.Errorf("%w : %s non couverte", ErrFaitIncoherent, f.Nature)
		}
		quoi = fmt.Sprintf("plafond %s : %s → %s", f.Nature, c.garanties[k].Plafond, f.Plafond)
		c.garanties[k].Plafond = f.Plafond
	case BienDeplace:
		c.adresse = f.Adresse
		quoi = "déménagement"
	case ContratClos:
		p, err := c.periode.Close(f.Fin)
		if err != nil {
			return fmt.Errorf("%w : %w", ErrFaitIncoherent, err)
		}
		c.periode = p
		quoi = "résiliation au " + f.Fin.Format("02/01/2006")
	default:
		return fmt.Errorf("%w : %T", ErrFaitIncoherent, f)
	}
	c.changements = append(c.changements, Changement{f.Survenu(), quoi})
	return nil
}

// Couvre dit si le contrat couvre un dommage de cette nature, survenu ce
// jour-là, et selon quelle garantie.
func (c *Couverture) Couvre(n Nature, jour time.Time) (Garantie, error) {
	if !c.periode.Contient(jour) {
		return Garantie{}, fmt.Errorf("contrat %s, %s : %w", c.contrat, jour.Format("02/01/2006"), ErrHorsPeriode)
	}
	for _, g := range c.garanties {
		if g.Nature == n {
			return g, nil
		}
	}
	return Garantie{}, fmt.Errorf("contrat %s, %s : %w", c.contrat, n, ErrNonCouverte)
}

// Accesseurs.
func (c *Couverture) Contrat() string           { return c.contrat }
func (c *Couverture) Courriel() string          { return c.courriel }
func (c *Couverture) Adresse() string           { return c.adresse }
func (c *Couverture) Periode() valeur.Periode   { return c.periode }
func (c *Couverture) Garanties() []Garantie     { return slices.Clone(c.garanties) }
func (c *Couverture) Changements() []Changement { return slices.Clone(c.changements) }
func (c *Couverture) Version() int              { return c.version }

// Etat est la photographie d'une couverture, pour la persistance.
type Etat struct {
	Contrat     string
	Courriel    string
	Adresse     string
	Periode     valeur.Periode
	Garanties   []Garantie
	Changements []Changement
	Version     int
}

// Etat renvoie la photographie de la couverture.
func (c *Couverture) Etat() Etat {
	return Etat{c.contrat, c.courriel, c.adresse, c.periode, c.Garanties(), c.Changements(), c.version}
}

// Reconstituer refait une couverture lue en base.
func Reconstituer(e Etat) *Couverture {
	return &Couverture{contrat: e.Contrat, courriel: e.Courriel, adresse: e.Adresse, periode: e.Periode,
		garanties: slices.Clone(e.Garanties), changements: slices.Clone(e.Changements), version: e.Version}
}
