// Package domaine montre le même calcul dans un modèle du domaine : les règles
// des conditions générales sont écrites une fois, dans les objets qui portent
// les données, et un objet invalide ne peut pas être construit.
package domaine

import (
	"errors"
	"fmt"
)

// ErrMontantNegatif refuse un montant négatif : un dommage, une franchise ou
// un plafond ne le sont jamais.
var ErrMontantNegatif = errors.New("montant négatif")

// Montant est une somme en euros, comptée en centimes : jamais de float64
// pour de l'argent.
type Montant struct{ centimes int64 }

// NouveauMontant construit un montant à partir de centimes.
func NouveauMontant(centimes int64) (Montant, error) {
	if centimes < 0 {
		return Montant{}, fmt.Errorf("%w : %d centimes", ErrMontantNegatif, centimes)
	}
	return Montant{centimes}, nil
}

// Euros construit un montant rond, pour les exemples et les tests.
func Euros(e int64) Montant { return Montant{e * 100} }

// Moins retire o, sans descendre sous zéro : une franchise plus grande que les
// dommages donne une indemnité nulle, pas une dette de l'assuré.
func (m Montant) Moins(o Montant) Montant {
	if o.centimes >= m.centimes {
		return Montant{}
	}
	return Montant{m.centimes - o.centimes}
}

// AuPlus plafonne le montant à p.
func (m Montant) AuPlus(p Montant) Montant {
	if m.centimes > p.centimes {
		return p
	}
	return m
}

func (m Montant) String() string {
	return fmt.Sprintf("%d,%02d €", m.centimes/100, m.centimes%100)
}
