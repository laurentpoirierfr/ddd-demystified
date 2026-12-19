// Package contrats : pour la gestion, le contrat est un engagement qui vit
// des années, avec ses avenants et ses échéances.
package contrats

import "time"

// Contrat est l'engagement en vigueur.
type Contrat struct {
	Numero         string
	Assure         string
	Adresse        string
	Garanties      []string
	PrimeAnnuelle  int64
	Fractionnement string
	Effet          time.Time
	Echeance       time.Time
	Avenants       []Avenant
	Resiliation    *Resiliation
}

// Avenant modifie le contrat à une date d'effet.
type Avenant struct {
	Effet time.Time
	Objet string
}

// Resiliation met fin au contrat.
type Resiliation struct {
	Fin   time.Time
	Motif string
}
