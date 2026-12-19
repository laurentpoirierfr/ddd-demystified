// Package unique est le modèle d'avant les ateliers : un seul Contrat,
// partagé par toute la compagnie. Chaque équipe y a ajouté ses champs.
package unique

import "time"

// Contrat sert à la souscription, à la gestion, aux sinistres et à la
// comptabilité.
type Contrat struct {
	Numero             string
	Assure             string
	Adresse            string
	Bien               string // maison, appartement
	Surface            int
	Intermediaire      string
	DevisNumero        string
	ScoreRisque        int
	TarifCalcule       int64
	Garanties          []string
	Franchises         map[string]int64
	Plafonds           map[string]int64
	PrimeAnnuelle      int64
	Fractionnement     string
	DateEffet          time.Time
	DateEcheance       time.Time
	Avenants           []string
	Statut             string
	DateResiliation    time.Time
	MotifResiliation   string
	Commission         int64
	CompteComptable    string
	ProvisionSinistres int64
}
