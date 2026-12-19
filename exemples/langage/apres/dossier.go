// Package apres est le même dossier, réécrit avec le glossaire du contexte
// des sinistres : les mêmes mots que la gestionnaire, dans le code, l'API et
// l'écran.
package apres

import (
	"errors"
	"time"
)

// ErrDejaPrisEnCharge : un dossier n'a qu'une prise en charge.
var ErrDejaPrisEnCharge = errors.New("dossier déjà pris en charge")

// DossierSinistre est le travail de la compagnie sur un sinistre.
type DossierSinistre struct {
	Numero        string         `json:"numero"`
	Assure        string         `json:"assure"`
	Survenance    time.Time      `json:"survenance"`
	Garantie      string         `json:"garantie"`
	PriseEnCharge *PriseEnCharge `json:"priseEnCharge,omitempty"`
}

// PriseEnCharge est la décision du gestionnaire d'indemniser le sinistre.
type PriseEnCharge struct {
	Montant      int64  `json:"montant"`
	Gestionnaire string `json:"gestionnaire"`
}

// DeciderPriseEnCharge enregistre la décision, une seule fois.
func (d *DossierSinistre) DeciderPriseEnCharge(montant int64, gestionnaire string) error {
	if d.PriseEnCharge != nil {
		return ErrDejaPrisEnCharge
	}
	d.PriseEnCharge = &PriseEnCharge{Montant: montant, Gestionnaire: gestionnaire}
	return nil
}
