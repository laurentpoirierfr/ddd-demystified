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
	Nature    Nature           `json:"nature"`
	Franchise valeur.Franchise `json:"franchise"`
	Plafond   valeur.Montant   `json:"plafond"`
}

// Bien est le logement assuré : un objet-valeur.
type Bien struct {
	Adresse string         `json:"adresse"`
	Valeur  valeur.Montant `json:"valeur"`
}

// Contrat est la racine de l'agrégat. Ses champs sont privés.
type Contrat struct {
	numero    Numero
	assure    string
	bien      Bien
	periode   valeur.Periode
	garanties []Garantie
	resilie   bool
	version   int // version lue en base ; 0 pour un contrat jamais enregistré

	evenements []Evenement // survenus depuis la lecture, pas encore publiés
}

// Nouveau ouvre un contrat, ou refuse s'il ne respecte pas les invariants.
func Nouveau(n Numero, assure string, bien Bien, effet time.Time, garanties ...Garantie) (*Contrat, error) {
	c := &Contrat{numero: n, assure: assure, bien: bien, periode: valeur.NouvellePeriode(effet),
		garanties: append([]Garantie(nil), garanties...)}
	if err := c.verifier(); err != nil {
		return nil, fmt.Errorf("contrat %s : %w", n, err)
	}
	c.evenements = []Evenement{ContratSouscrit{Contrat: n, Assure: assure, Bien: bien,
		Effet: c.periode.Debut(), Garanties: c.Garanties()}}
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
// ne garde le changement que s'ils tiennent : tout ou rien. Le changement
// gardé est consigné par son événement.
func (c *Contrat) modifier(f func(*Contrat) (Evenement, error)) error {
	if c.resilie {
		return fmt.Errorf("contrat %s : %w", c.numero, ErrContratResilie)
	}
	copie := *c
	copie.garanties = append([]Garantie(nil), c.garanties...)
	e, err := f(&copie)
	if err != nil {
		return fmt.Errorf("contrat %s : %w", c.numero, err)
	}
	if err := copie.verifier(); err != nil {
		return fmt.Errorf("contrat %s : %w", c.numero, err)
	}
	*c = copie
	c.evenements = append(c.evenements, e)
	return nil
}

// AjouterGarantie souscrit une garantie de plus.
func (c *Contrat) AjouterGarantie(g Garantie) error {
	return c.modifier(func(x *Contrat) (Evenement, error) {
		x.garanties = append(x.garanties, g)
		return GarantieAjoutee{Contrat: x.numero, Garantie: g}, nil
	})
}

// RetirerGarantie retire une garantie.
func (c *Contrat) RetirerGarantie(n Nature) error {
	return c.modifier(func(x *Contrat) (Evenement, error) {
		for i, g := range x.garanties {
			if g.Nature == n {
				x.garanties = append(x.garanties[:i], x.garanties[i+1:]...)
				return GarantieRetiree{Contrat: x.numero, Nature: n}, nil
			}
		}
		return nil, fmt.Errorf("%w : %s", ErrGarantieAbsente, n)
	})
}

// ModifierPlafond change le plafond d'une garantie.
func (c *Contrat) ModifierPlafond(n Nature, plafond valeur.Montant) error {
	return c.modifier(func(x *Contrat) (Evenement, error) {
		for i, g := range x.garanties {
			if g.Nature == n {
				x.garanties[i].Plafond = plafond
				return PlafondModifie{Contrat: x.numero, Nature: n, Ancien: g.Plafond, Nouveau: plafond}, nil
			}
		}
		return nil, fmt.Errorf("%w : %s", ErrGarantieAbsente, n)
	})
}

// ChangerBien enregistre un déménagement, ou une nouvelle valeur du bien.
func (c *Contrat) ChangerBien(b Bien) error {
	return c.modifier(func(x *Contrat) (Evenement, error) {
		ancien := x.bien
		x.bien = b
		return BienChange{Contrat: x.numero, Ancien: ancien, Nouveau: b}, nil
	})
}

// Resilier met fin au contrat le jour fin.
func (c *Contrat) Resilier(fin time.Time) error {
	return c.modifier(func(x *Contrat) (Evenement, error) {
		p, err := x.periode.Close(fin)
		if err != nil {
			return nil, err
		}
		x.periode, x.resilie = p, true
		return ContratResilie{Contrat: x.numero, Fin: fin}, nil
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

// Etat est la photographie d'un contrat, pour la persistance : le dépôt
// l'écrit et la relit, sans connaître les règles.
type Etat struct {
	Numero    Numero
	Assure    string
	Bien      Bien
	Periode   valeur.Periode
	Garanties []Garantie
	Resilie   bool
	Version   int
}

// Etat renvoie la photographie du contrat.
func (c *Contrat) Etat() Etat {
	return Etat{c.numero, c.assure, c.bien, c.periode, c.Garanties(), c.resilie, c.version}
}

// Reconstituer refait un contrat à partir de sa photographie, et vérifie
// ses invariants : un contrat invalide en base ne se charge pas en silence.
func Reconstituer(e Etat) (*Contrat, error) {
	c := &Contrat{numero: e.Numero, assure: e.Assure, bien: e.Bien, periode: e.Periode,
		garanties: append([]Garantie(nil), e.Garanties...), resilie: e.Resilie, version: e.Version}
	if err := c.verifier(); err != nil {
		return nil, fmt.Errorf("contrat %s en base : %w", e.Numero, err)
	}
	return c, nil
}

// Version renvoie la version lue en base.
func (c *Contrat) Version() int { return c.version }

// RetirerEvenements renvoie les événements survenus depuis la lecture, et
// les oublie : le dépôt les enregistre avec le contrat, une seule fois.
func (c *Contrat) RetirerEvenements() []Evenement {
	e := c.evenements
	c.evenements = nil
	return e
}
