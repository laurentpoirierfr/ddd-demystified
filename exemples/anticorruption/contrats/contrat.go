// Package contrats est le modèle du contexte Contrats. Il ne connaît rien
// du système historique.
package contrats

import (
	"errors"
	"fmt"
	"time"
)

// Produit assuré.
type Produit string

// Produits.
const (
	Habitation Produit = "habitation"
	Automobile Produit = "automobile"
)

// Garantie couverte par le contrat.
type Garantie string

// Garanties.
const (
	Incendie             Garantie = "incendie"
	DegatDesEaux         Garantie = "dégât des eaux"
	Vol                  Garantie = "vol"
	BrisDeGlace          Garantie = "bris de glace"
	CatastropheNaturelle Garantie = "catastrophe naturelle"
	ResponsabiliteCivile Garantie = "responsabilité civile"
)

// Fractionnement de la prime.
type Fractionnement int

// Fractionnements, en nombre de paiements par an.
const (
	Annuel      Fractionnement = 1
	Semestriel  Fractionnement = 2
	Trimestriel Fractionnement = 4
	Mensuel     Fractionnement = 12
)

// Etat du contrat.
type Etat string

// États.
const (
	EnVigueur Etat = "en vigueur"
	Suspendu  Etat = "suspendu"
	Resilie   Etat = "résilié"
)

// Resiliation met fin au contrat.
type Resiliation struct {
	Fin   time.Time
	Motif string
}

// Contrat en gestion.
type Contrat struct {
	Numero         string
	Produit        Produit
	Etat           Etat
	Effet          time.Time
	Echeance       time.Month // mois de l'échéance principale
	PrimeAnnuelle  int64      // en centimes
	Fractionnement Fractionnement
	Garanties      []Garantie
	Risque         string // adresse du logement ou immatriculation
	Resiliation    *Resiliation
}

// Valider applique les invariants du contrat.
func (c Contrat) Valider() error {
	var errs []error
	if c.PrimeAnnuelle <= 0 {
		errs = append(errs, errors.New("prime annuelle nulle"))
	}
	if len(c.Garanties) == 0 {
		errs = append(errs, errors.New("aucune garantie"))
	}
	if c.Etat == Resilie && c.Resiliation == nil {
		errs = append(errs, errors.New("résilié sans date de résiliation"))
	}
	if c.Etat != Resilie && c.Resiliation != nil {
		errs = append(errs, fmt.Errorf("%s avec une résiliation", c.Etat))
	}
	if c.Resiliation != nil && !c.Resiliation.Fin.After(c.Effet) {
		errs = append(errs, errors.New("résiliation avant l'effet"))
	}
	return errors.Join(errs...)
}
