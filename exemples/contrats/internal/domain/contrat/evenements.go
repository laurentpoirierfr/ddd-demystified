package contrat

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Evenement est un fait survenu dans l'agrégat Contrat. Son type est son nom
// public, versionné : un changement incompatible crée une nouvelle version
// (contrat.souscrit.v2), qui coexiste avec l'ancienne.
type Evenement interface {
	Type() string
	Concerne() Numero
}

// ContratSouscrit : un contrat a été ouvert.
type ContratSouscrit struct {
	Contrat   Numero
	Assure    Assure
	Bien      Bien
	Effet     time.Time
	Garanties []Garantie
	Le        time.Time
}

// GarantieAjoutee : une garantie a été souscrite en cours de contrat.
type GarantieAjoutee struct {
	Contrat  Numero
	Garantie Garantie
	Le       time.Time
}

// GarantieRetiree : une garantie a été retirée.
type GarantieRetiree struct {
	Contrat Numero
	Nature  Nature
	Le      time.Time
}

// PlafondModifie : le plafond d'une garantie a changé.
type PlafondModifie struct {
	Contrat Numero
	Nature  Nature
	Ancien  valeur.Montant
	Nouveau valeur.Montant
	Le      time.Time
}

// BienChange : l'assuré a déménagé, ou la valeur du bien a été révisée.
type BienChange struct {
	Contrat Numero
	Ancien  Bien
	Nouveau Bien
	Le      time.Time
}

// ContratResilie : le contrat a pris fin.
type ContratResilie struct {
	Contrat Numero
	Fin     time.Time
	Motif   string
	Le      time.Time
}

// v2 (chapitre VIII.7) : la garantie porte sa vétusté. Un lecteur de la v1
// qui l'ignorerait rembourserait au prix du neuf : le champ est nouveau,
// mais l'ignorer change le sens. D'où une nouvelle version, et non un champ
// de plus dans la v1.
func (ContratSouscrit) Type() string { return "contrat.souscrit.v2" }
func (GarantieAjoutee) Type() string { return "contrat.garantie-ajoutee.v2" }
func (GarantieRetiree) Type() string { return "contrat.garantie-retiree.v1" }
func (PlafondModifie) Type() string  { return "contrat.plafond-modifie.v1" }
func (BienChange) Type() string      { return "contrat.bien-change.v1" }
func (ContratResilie) Type() string  { return "contrat.resilie.v1" }

func (e ContratSouscrit) Concerne() Numero { return e.Contrat }
func (e GarantieAjoutee) Concerne() Numero { return e.Contrat }
func (e GarantieRetiree) Concerne() Numero { return e.Contrat }
func (e PlafondModifie) Concerne() Numero  { return e.Contrat }
func (e BienChange) Concerne() Numero      { return e.Contrat }
func (e ContratResilie) Concerne() Numero  { return e.Contrat }
