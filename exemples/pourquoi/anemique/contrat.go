// Package anemique montre un modèle sans comportement : des structures de
// données, et des règles réécrites par chaque programme qui s'en sert.
package anemique

import "time"

// Contrat est une ligne de la table des contrats, telle que l'écran de gestion
// la remplit. Il ne garantit rien : tous les champs sont modifiables.
type Contrat struct {
	Numero            string
	Statut            string // "actif", "resilie"
	DateEffet         time.Time
	DateFin           time.Time // zéro tant que le contrat court
	Franchise         float64   // en euros
	PlafondDegatsEaux float64   // en euros
}

// Sinistre est une déclaration, telle que l'assuré l'a saisie.
type Sinistre struct {
	Contrat    string
	Nature     string // "degats-des-eaux", "vol"…
	Survenance time.Time
	Dommages   float64 // en euros
}
