// Package avant est le dossier de sinistre tel que l'équipe l'avait écrit
// avant les ateliers : chaque développeur a pris le mot qui lui venait.
package avant

import "time"

// Claim est une déclaration de sinistre.
type Claim struct {
	ID           string    `json:"claimId"`
	Client       string    `json:"client"`
	DateSinistre time.Time `json:"dateSinistre"`
	Couverture   string    `json:"couverture"`
	Validation   bool      `json:"validated"`
	Montant      int64     `json:"montant"`
}

// Valider enregistre l'accord du gestionnaire.
func (c *Claim) Valider(montant int64) {
	c.Validation = true
	c.Montant = montant
}
