// Package nouveau simule le dépôt du contexte Contrats : il garde des
// contrats du modèle, et une écriture peut y échouer aussi.
package nouveau

import (
	"errors"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/contrats"
)

// ErrPanne est l'échec d'une écriture.
var ErrPanne = errors.New("contexte Contrats : écriture en échec")

// Depot est le dépôt du contexte Contrats.
type Depot struct {
	contrats map[string]contrats.Contrat
	// Panne, si elle est donnée, décide de l'échec de chaque écriture.
	Panne func() bool
}

// Nouveau renvoie un dépôt vide.
func Nouveau() *Depot { return &Depot{contrats: map[string]contrats.Contrat{}} }

// Lire renvoie un contrat.
func (d *Depot) Lire(num string) (contrats.Contrat, bool) {
	c, ok := d.contrats[num]
	return c, ok
}

// Ecrire enregistre un contrat, à moins d'une panne.
func (d *Depot) Ecrire(c contrats.Contrat) error {
	if d.Panne != nil && d.Panne() {
		return ErrPanne
	}
	d.contrats[c.Numero] = c
	return nil
}
