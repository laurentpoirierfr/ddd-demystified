package couverture

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// Fait est un fait survenu dans le contexte Contrats, dit dans le langage
// de Sinistres. L'adaptateur de messagerie traduit les événements publiés
// par Contrats (contrat.*.v1) en faits ; ceux qui n'intéressent pas
// Sinistres ne sont pas traduits.
type Fait interface {
	Contrat() string
	Survenu() time.Time
}

// ContratOuvert : un contrat a été souscrit.
type ContratOuvert struct {
	Numero    string
	Courriel  string
	Adresse   string
	Effet     time.Time
	Garanties []Garantie
	Le        time.Time
}

// GarantieAjoutee : une garantie a été ajoutée au contrat.
type GarantieAjoutee struct {
	Numero   string
	Garantie Garantie
	Le       time.Time
}

// GarantieRetiree : une garantie a été retirée.
type GarantieRetiree struct {
	Numero string
	Nature Nature
	Le     time.Time
}

// PlafondChange : le plafond d'une garantie a changé.
type PlafondChange struct {
	Numero  string
	Nature  Nature
	Plafond valeur.Montant
	Le      time.Time
}

// BienDeplace : l'assuré a déménagé ; les sinistres futurs auront lieu à
// la nouvelle adresse.
type BienDeplace struct {
	Numero  string
	Adresse string
	Le      time.Time
}

// ContratClos : le contrat prend fin ; les sinistres survenus après ne sont
// plus couverts.
type ContratClos struct {
	Numero string
	Fin    time.Time
	Le     time.Time
}

func (f ContratOuvert) Contrat() string   { return f.Numero }
func (f GarantieAjoutee) Contrat() string { return f.Numero }
func (f GarantieRetiree) Contrat() string { return f.Numero }
func (f PlafondChange) Contrat() string   { return f.Numero }
func (f BienDeplace) Contrat() string     { return f.Numero }
func (f ContratClos) Contrat() string     { return f.Numero }

func (f ContratOuvert) Survenu() time.Time   { return f.Le }
func (f GarantieAjoutee) Survenu() time.Time { return f.Le }
func (f GarantieRetiree) Survenu() time.Time { return f.Le }
func (f PlafondChange) Survenu() time.Time   { return f.Le }
func (f BienDeplace) Survenu() time.Time     { return f.Le }
func (f ContratClos) Survenu() time.Time     { return f.Le }
