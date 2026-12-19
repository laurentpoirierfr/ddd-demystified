//go:build casse

// Package casse montre qu'avec les objets-valeurs, intervertir la franchise
// et le plafond ne compile pas. Construit seulement avec -tags casse.
package casse

import "github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"

func interverti() valeur.Montant {
	dommages := valeur.Euros(2800)
	franchise := valeur.FranchiseFixe(valeur.Euros(300))
	plafond := valeur.Euros(2000)
	return valeur.Indemnite(dommages, plafond, franchise)
}
