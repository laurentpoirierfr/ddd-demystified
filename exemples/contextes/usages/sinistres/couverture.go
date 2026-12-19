// Package sinistres vérifie qu'un sinistre est couvert.
package sinistres

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contextes/unique"
)

// Couvert dit si le contrat couvre la garantie à la date de survenance.
func Couvert(c *unique.Contrat, garantie string, survenance time.Time) (franchise, plafond int64, ok bool) {
	if survenance.Before(c.DateEffet) || (!c.DateResiliation.IsZero() && survenance.After(c.DateResiliation)) {
		return 0, 0, false
	}
	for _, g := range c.Garanties {
		if g == garantie {
			_ = c.Numero + c.Assure + c.Bien
			return c.Franchises[g], c.Plafonds[g], true
		}
	}
	return 0, 0, false
}
