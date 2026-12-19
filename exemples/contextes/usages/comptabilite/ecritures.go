// Package comptabilite produit les écritures liées aux contrats.
package comptabilite

import (
	"fmt"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contextes/unique"
)

// Ecritures renvoie les écritures de prime et de commission.
func Ecritures(c *unique.Contrat) []string {
	return []string{
		fmt.Sprintf("%s %s prime %d", c.CompteComptable, c.Numero, c.PrimeAnnuelle),
		fmt.Sprintf("%s commission %s %d", c.CompteComptable, c.Intermediaire, c.Commission),
		fmt.Sprintf("%s provision %d", c.CompteComptable, c.ProvisionSinistres),
	}
}
