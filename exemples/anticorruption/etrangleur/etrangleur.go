// Package etrangleur remplace l'ancien système pas à pas (chapitre III.6) :
// un aiguillage connaît le propriétaire de chaque contrat, l'ancien système
// ou le contexte Contrats, et lui envoie lectures et avenants. Les contrats
// passent un à un de l'un à l'autre, par la couche anticorruption.
package etrangleur

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/acl"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/ancien"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/contrats"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/nouveau"
)

// Proprietaire est le système qui fait foi pour un contrat.
type Proprietaire string

// Propriétaires.
const (
	Ancien  Proprietaire = "ancien"
	Nouveau Proprietaire = "nouveau"
)

// Erreurs de l'aiguillage.
var (
	ErrInconnu     = errors.New("contrat inconnu")
	ErrDejaRepris  = errors.New("déjà repris")
	ErrPasRepris   = errors.New("pas repris")
	ErrEnAttente   = errors.New("synchronisation vers l'ancien système en attente")
	ErrAllerRetour = errors.New("aller-retour inexact")
)

// Aiguillage envoie chaque demande au propriétaire du contrat.
type Aiguillage struct {
	ancien  *ancien.Systeme
	nouveau *nouveau.Depot
	proprio map[string]Proprietaire
	// attente : les contrats modifiés dans le contexte Contrats, à réécrire
	// dans l'ancien système, dans l'ordre (la synchronisation retour).
	attente []historique.Enreg
	// SansRetour coupe la synchronisation retour (pour la démonstration).
	SansRetour bool
}

// NouvelAiguillage renvoie un aiguillage où l'ancien système possède tout.
func NouvelAiguillage(a *ancien.Systeme, n *nouveau.Depot) *Aiguillage {
	return &Aiguillage{ancien: a, nouveau: n, proprio: map[string]Proprietaire{}}
}

// Proprietaire renvoie le propriétaire d'un contrat.
func (g *Aiguillage) Proprietaire(num string) Proprietaire {
	if p, ok := g.proprio[num]; ok {
		return p
	}
	return Ancien
}

// Lire renvoie un contrat, dans le modèle du contexte, et qui l'a servi.
func (g *Aiguillage) Lire(num string) (contrats.Contrat, Proprietaire, error) {
	p := g.Proprietaire(num)
	if p == Nouveau {
		c, ok := g.nouveau.Lire(num)
		if !ok {
			return contrats.Contrat{}, p, ErrInconnu
		}
		return c, p, nil
	}
	e, ok := g.ancien.Lire(num)
	if !ok {
		return contrats.Contrat{}, p, ErrInconnu
	}
	c, err := acl.Traduire(e)
	return c, p, err
}

// ChangerPrime est un avenant : il s'écrit chez le propriétaire, et chez
// lui seul. Un contrat repris est ensuite réécrit dans l'ancien système par
// la synchronisation retour.
func (g *Aiguillage) ChangerPrime(num string, prime int64) error {
	c, p, err := g.Lire(num)
	if err != nil {
		return err
	}
	c.PrimeAnnuelle = prime
	if err := c.Valider(); err != nil {
		return err
	}
	if p == Ancien {
		return g.ancien.Ecrire(acl.VersHistorique(c))
	}
	if err := g.nouveau.Ecrire(c); err != nil {
		return err
	}
	if !g.SansRetour {
		g.attente = append(g.attente, acl.VersHistorique(c))
		g.Synchroniser()
	}
	return nil
}

// Synchroniser livre à l'ancien système les contrats en attente, dans
// l'ordre ; au premier échec, le reste attend le passage suivant. Renvoie
// le nombre de contrats encore en attente.
func (g *Aiguillage) Synchroniser() int {
	for len(g.attente) > 0 {
		if err := g.ancien.Ecrire(g.attente[0]); err != nil {
			break
		}
		g.attente = g.attente[1:]
	}
	return len(g.attente)
}

// EnAttente renvoie le nombre de contrats à réécrire dans l'ancien système.
func (g *Aiguillage) EnAttente() int { return len(g.attente) }

// Reprendre fait passer un contrat de l'ancien système au contexte
// Contrats. Le contrat doit se traduire, et se retraduire à l'identique :
// sinon la synchronisation retour abîmerait l'ancien système.
func (g *Aiguillage) Reprendre(num string) error {
	if g.Proprietaire(num) == Nouveau {
		return ErrDejaRepris
	}
	e, ok := g.ancien.Lire(num)
	if !ok {
		return ErrInconnu
	}
	c, err := acl.Traduire(e)
	if err != nil {
		return err
	}
	if retour := acl.VersHistorique(c); retour != e {
		return fmt.Errorf("%w : %s", ErrAllerRetour, ecarts(e, retour))
	}
	if err := g.nouveau.Ecrire(c); err != nil {
		return err
	}
	g.proprio[num] = Nouveau
	return nil
}

// Rendre fait revenir un contrat à l'ancien système : le retour arrière.
// Il faut que l'ancien système ait reçu tous ses avenants.
func (g *Aiguillage) Rendre(num string) error {
	if g.Proprietaire(num) != Nouveau {
		return ErrPasRepris
	}
	for _, e := range g.attente {
		if e.NumPol == num {
			return ErrEnAttente
		}
	}
	g.proprio[num] = Ancien
	return nil
}

// Comptes renvoie le nombre de contrats de chaque propriétaire.
func (g *Aiguillage) Comptes() (anc, nouv int) {
	for _, num := range g.ancien.Numeros() {
		if g.Proprietaire(num) == Nouveau {
			nouv++
		} else {
			anc++
		}
	}
	return anc, nouv
}

// Divergents compte les contrats repris dont l'ancien système n'a pas la
// dernière version.
func (g *Aiguillage) Divergents() int {
	n := 0
	for num, p := range g.proprio {
		if p != Nouveau {
			continue
		}
		c, _ := g.nouveau.Lire(num)
		if e, _ := g.ancien.Lire(num); e != acl.VersHistorique(c) {
			n++
		}
	}
	return n
}

// ecarts nomme les champs qui diffèrent entre deux enregistrements.
func ecarts(a, b historique.Enreg) string {
	noms := []string{"NUM_POL", "CD_PROD", "CD_ETAT", "DT_EFF", "DT_ECH", "MT_PRIME", "CD_FRAC", "LST_GAR", "ADR_RISQUE", "CD_MOTIF_RES", "DT_RES"}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	var out []string
	for i, nom := range noms {
		if x, y := va.Field(i).String(), vb.Field(i).String(); x != y {
			out = append(out, fmt.Sprintf("%s %q relu %q", nom, x, y))
		}
	}
	return strings.Join(out, ", ")
}
