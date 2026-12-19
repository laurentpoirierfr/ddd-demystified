// Package sinistres : pour les sinistres, le contrat est une copie datée de
// ses garanties, telle qu'elle était le jour de la survenance.
package sinistres

import "time"

// ContratCouvrant est le contrat vu par un dossier de sinistre.
type ContratCouvrant struct {
	Numero    string
	Assure    string
	Bien      string
	Debut     time.Time
	Fin       time.Time // zéro si le contrat court toujours
	Garanties map[string]Garantie
}

// Garantie avec sa franchise et son plafond, en centimes.
type Garantie struct {
	Franchise int64
	Plafond   int64
}
