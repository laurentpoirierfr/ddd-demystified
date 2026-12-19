package domaine

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrHorsPeriode : le sinistre est survenu hors de la période de garantie.
	ErrHorsPeriode = errors.New("sinistre survenu hors de la période de garantie")
	// ErrGarantieAbsente : le contrat ne couvre pas cette nature de sinistre.
	ErrGarantieAbsente = errors.New("garantie absente du contrat")
)

// Garantie couvre une nature de sinistre, avec sa franchise et son plafond.
type Garantie struct {
	Franchise Montant
	Plafond   Montant
}

// Contrat est un contrat d'assurance habitation. Ses champs sont privés : on
// ne le modifie que par ses méthodes, qui gardent les règles.
type Contrat struct {
	numero    string
	periode   Periode
	garanties map[string]Garantie
}

// NouveauContrat ouvre un contrat qui prend effet le jour effet.
func NouveauContrat(numero string, effet time.Time, garanties map[string]Garantie) *Contrat {
	return &Contrat{numero: numero, periode: NouvellePeriode(effet), garanties: garanties}
}

// Resilier met fin au contrat le jour fin. Les sinistres survenus avant
// restent couverts.
func (c *Contrat) Resilier(fin time.Time) error {
	p, err := c.periode.Close(fin)
	if err != nil {
		return fmt.Errorf("résiliation du contrat %s : %w", c.numero, err)
	}
	c.periode = p
	return nil
}

// Indemnite applique les conditions générales : le sinistre doit être survenu
// pendant la période de garantie, quel que soit l'état du contrat au jour du
// calcul ; la franchise est retirée des dommages, puis l'indemnité est
// plafonnée.
func (c *Contrat) Indemnite(nature string, survenance time.Time, dommages Montant) (Montant, error) {
	if !c.periode.Contient(survenance) {
		return Montant{}, ErrHorsPeriode
	}
	g, ok := c.garanties[nature]
	if !ok {
		return Montant{}, fmt.Errorf("%w : %s", ErrGarantieAbsente, nature)
	}
	return dommages.Moins(g.Franchise).AuPlus(g.Plafond), nil
}
