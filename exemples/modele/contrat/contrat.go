// Package contrat est l'agrégat Contrat du contexte Contrats. Le contrat
// en est la racine : on ne touche à ses garanties qu'à travers lui, et il
// garde ses invariants à chaque modification.
package contrat

import (
	"errors"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

// Numero identifie un contrat, pour toute sa vie.
type Numero string

// Nature d'une garantie.
type Nature string

// Natures de garantie.
const (
	Incendie             Nature = "incendie"
	DegatDesEaux         Nature = "dégât des eaux"
	Vol                  Nature = "vol"
	BrisDeGlace          Nature = "bris de glace"
	CatastropheNaturelle Nature = "catastrophe naturelle"
)

// Les invariants de l'agrégat.
var (
	ErrSansGarantie      = errors.New("un contrat couvre au moins une garantie")
	ErrGarantieEnDouble  = errors.New("garantie déjà souscrite")
	ErrGarantieAbsente   = errors.New("garantie absente du contrat")
	ErrCatNatObligatoire = errors.New("la garantie catastrophe naturelle accompagne toute garantie de dommages aux biens")
	ErrPlafondSuperieur  = errors.New("le plafond dépasse la valeur déclarée du bien")
	ErrContratResilie    = errors.New("contrat résilié : il ne se modifie plus")
)

// Garantie est une entité locale à l'agrégat : elle n'a d'identité qu'à
// l'intérieur de son contrat, par sa nature.
type Garantie struct {
	Nature    Nature
	Franchise valeur.Franchise
	Plafond   valeur.Montant
}

// Bien est le logement assuré : un objet-valeur.
type Bien struct {
	Adresse string
	Valeur  valeur.Montant
}

// Contrat est la racine de l'agrégat. Ses champs sont privés.
type Contrat struct {
	numero    Numero
	assure    string
	bien      Bien
	periode   valeur.Periode
	garanties []Garantie
	resilie   bool
}

// Nouveau ouvre un contrat, ou refuse s'il ne respecte pas les invariants.
func Nouveau(n Numero, assure string, bien Bien, effet time.Time, garanties ...Garantie) (*Contrat, error) {
	c := &Contrat{numero: n, assure: assure, bien: bien, periode: valeur.NouvellePeriode(effet),
		garanties: append([]Garantie(nil), garanties...)}
	if err := c.verifier(); err != nil {
		return nil, fmt.Errorf("contrat %s : %w", n, err)
	}
	return c, nil
}

// verifier contrôle tous les invariants de l'agrégat.
func (c *Contrat) verifier() error {
	if len(c.garanties) == 0 {
		return ErrSansGarantie
	}
	vues := map[Nature]bool{}
	for _, g := range c.garanties {
		if vues[g.Nature] {
			return fmt.Errorf("%w : %s", ErrGarantieEnDouble, g.Nature)
		}
		vues[g.Nature] = true
		if g.Plafond.EnCentimes() > c.bien.Valeur.EnCentimes() {
			return fmt.Errorf("%w : %s, %s pour un bien de %s", ErrPlafondSuperieur, g.Nature, g.Plafond, c.bien.Valeur)
		}
	}
	dommages := vues[Incendie] || vues[DegatDesEaux] || vues[Vol] || vues[BrisDeGlace]
	if dommages && !vues[CatastropheNaturelle] {
		return ErrCatNatObligatoire
	}
	return nil
}

// modifier applique un changement à une copie, vérifie les invariants, et
// ne garde le changement que s'ils tiennent : tout ou rien.
func (c *Contrat) modifier(f func(*Contrat) error) error {
	if c.resilie {
		return fmt.Errorf("contrat %s : %w", c.numero, ErrContratResilie)
	}
	copie := *c
	copie.garanties = append([]Garantie(nil), c.garanties...)
	if err := f(&copie); err != nil {
		return fmt.Errorf("contrat %s : %w", c.numero, err)
	}
	if err := copie.verifier(); err != nil {
		return fmt.Errorf("contrat %s : %w", c.numero, err)
	}
	*c = copie
	return nil
}

// AjouterGarantie souscrit une garantie de plus.
func (c *Contrat) AjouterGarantie(g Garantie) error {
	return c.modifier(func(x *Contrat) error {
		x.garanties = append(x.garanties, g)
		return nil
	})
}

// RetirerGarantie retire une garantie.
func (c *Contrat) RetirerGarantie(n Nature) error {
	return c.modifier(func(x *Contrat) error {
		for i, g := range x.garanties {
			if g.Nature == n {
				x.garanties = append(x.garanties[:i], x.garanties[i+1:]...)
				return nil
			}
		}
		return fmt.Errorf("%w : %s", ErrGarantieAbsente, n)
	})
}

// ChangerBien enregistre un déménagement, ou une nouvelle valeur du bien.
func (c *Contrat) ChangerBien(b Bien) error {
	return c.modifier(func(x *Contrat) error {
		x.bien = b
		return nil
	})
}

// Resilier met fin au contrat le jour fin.
func (c *Contrat) Resilier(fin time.Time) error {
	return c.modifier(func(x *Contrat) error {
		p, err := x.periode.Close(fin)
		if err != nil {
			return err
		}
		x.periode, x.resilie = p, true
		return nil
	})
}

// Numero renvoie l'identité du contrat.
func (c *Contrat) Numero() Numero { return c.numero }

// Bien renvoie le bien assuré.
func (c *Contrat) Bien() Bien { return c.bien }

// Garanties renvoie une copie des garanties : la modifier ne change pas le
// contrat.
func (c *Contrat) Garanties() []Garantie {
	return append([]Garantie(nil), c.garanties...)
}

// MemeContrat compare deux contrats par leur identité, pas par leurs
// attributs.
func (c *Contrat) MemeContrat(d *Contrat) bool { return c.numero == d.numero }
