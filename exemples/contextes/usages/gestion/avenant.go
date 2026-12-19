// Package gestion fait vivre le contrat : avenants, échéances, résiliation.
package gestion

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contextes/unique"
)

// ChangerAdresse émet un avenant.
func ChangerAdresse(c *unique.Contrat, adresse string, effet time.Time) {
	c.Adresse = adresse
	c.Avenants = append(c.Avenants, c.Numero+" adresse "+effet.Format(time.DateOnly))
	_ = c.Assure + c.Fractionnement
	_ = c.PrimeAnnuelle
	_ = c.Garanties
}

// Resilier met fin au contrat.
func Resilier(c *unique.Contrat, fin time.Time, motif string) {
	if fin.Before(c.DateEffet) || c.Statut != "actif" {
		return
	}
	c.Statut, c.DateResiliation, c.MotifResiliation = "resilie", fin, motif
	_ = c.DateEcheance
}
