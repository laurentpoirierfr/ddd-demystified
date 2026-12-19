// Package souscription transforme un devis accepté en contrat.
package souscription

import "github.com/laurentpoirierfr/ddd-demystified/exemples/contextes/unique"

// Accepter crée le contrat à partir du devis et du risque évalué.
func Accepter(c *unique.Contrat, devis string, score int, tarif int64) {
	c.DevisNumero = devis
	c.ScoreRisque = score
	c.TarifCalcule = tarif
	if c.Bien == "maison" && c.Surface > 200 {
		c.ScoreRisque++
	}
	_ = c.Adresse + c.Intermediaire + c.Numero + c.Assure
	c.Garanties = append(c.Garanties, "incendie")
}
