package contrat

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

// Evenement est un fait survenu dans l'agrégat Contrat : il est nommé au
// passé, il porte ce qu'il faut pour le comprendre sans relire le contrat,
// et il ne change plus.
type Evenement interface {
	// Nom est le nom de l'événement dans le langage du contexte.
	Nom() string
	// Concerne renvoie le contrat qui l'a produit.
	Concerne() Numero
}

// ContratSouscrit : un contrat a été ouvert.
type ContratSouscrit struct {
	Contrat   Numero     `json:"contrat"`
	Assure    string     `json:"assure"`
	Bien      Bien       `json:"bien"`
	Effet     time.Time  `json:"effet"`
	Garanties []Garantie `json:"garanties"`
}

// GarantieAjoutee : une garantie a été souscrite en cours de contrat.
type GarantieAjoutee struct {
	Contrat  Numero   `json:"contrat"`
	Garantie Garantie `json:"garantie"`
}

// GarantieRetiree : une garantie a été retirée du contrat.
type GarantieRetiree struct {
	Contrat Numero `json:"contrat"`
	Nature  Nature `json:"nature"`
}

// PlafondModifie : le plafond d'une garantie a changé.
type PlafondModifie struct {
	Contrat Numero         `json:"contrat"`
	Nature  Nature         `json:"nature"`
	Ancien  valeur.Montant `json:"ancien"`
	Nouveau valeur.Montant `json:"nouveau"`
}

// BienChange : l'assuré a déménagé, ou la valeur du bien a été révisée.
type BienChange struct {
	Contrat Numero `json:"contrat"`
	Ancien  Bien   `json:"ancien"`
	Nouveau Bien   `json:"nouveau"`
}

// ContratResilie : le contrat a pris fin.
type ContratResilie struct {
	Contrat Numero    `json:"contrat"`
	Fin     time.Time `json:"fin"`
}

func (ContratSouscrit) Nom() string { return "ContratSouscrit" }
func (GarantieAjoutee) Nom() string { return "GarantieAjoutee" }
func (GarantieRetiree) Nom() string { return "GarantieRetiree" }
func (PlafondModifie) Nom() string  { return "PlafondModifie" }
func (BienChange) Nom() string      { return "BienChange" }
func (ContratResilie) Nom() string  { return "ContratResilie" }

func (e ContratSouscrit) Concerne() Numero { return e.Contrat }
func (e GarantieAjoutee) Concerne() Numero { return e.Contrat }
func (e GarantieRetiree) Concerne() Numero { return e.Contrat }
func (e PlafondModifie) Concerne() Numero  { return e.Contrat }
func (e BienChange) Concerne() Numero      { return e.Contrat }
func (e ContratResilie) Concerne() Numero  { return e.Contrat }
