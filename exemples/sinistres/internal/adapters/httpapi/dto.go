package httpapi

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
)

// ContratEntree désigne un contrat.
type ContratEntree struct {
	Contrat string `path:"contrat" pattern:"^[HA]-[0-9]{4,10}$" doc:"Numéro du contrat" example:"H-1042"`
}

// VerifierEntree pose la question : ce dommage, ce jour-là, est-il couvert ?
type VerifierEntree struct {
	ContratEntree
	Nature string `query:"nature" required:"true" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle,dommages-electriques"`
	Date   string `query:"date" required:"true" format:"date" doc:"Jour du sinistre" example:"2026-03-10"`
}

// GarantieCorps est une garantie couverte.
type GarantieCorps struct {
	Nature            string `json:"nature"`
	PlafondCentimes   int64  `json:"plafond_centimes"`
	FranchiseFixe     int64  `json:"franchise_fixe_centimes,omitempty"`
	FranchisePourcent int64  `json:"franchise_pourcent,omitempty"`
	VetustePourcent   int64  `json:"vetuste_pourcent,omitempty"`
}

// ChangementCorps est un changement du contrat.
type ChangementCorps struct {
	Le   time.Time `json:"le"`
	Quoi string    `json:"quoi"`
}

// CouvertureCorps est la couverture d'un contrat, vue de Sinistres.
type CouvertureCorps struct {
	Contrat     string            `json:"contrat" example:"H-1042"`
	Courriel    string            `json:"courriel"`
	Adresse     string            `json:"adresse"`
	Effet       string            `json:"effet" format:"date"`
	Fin         string            `json:"fin,omitempty" format:"date"`
	Garanties   []GarantieCorps   `json:"garanties"`
	Changements []ChangementCorps `json:"changements" doc:"Les changements reçus de Contrats, du plus ancien au plus récent"`
	Version     int               `json:"version"`
}

// CouvertureSortie est la réponse de lecture.
type CouvertureSortie struct {
	Body CouvertureCorps
}

// VerificationSortie répond à la question.
type VerificationSortie struct {
	Body struct {
		Couvert  bool           `json:"couvert"`
		Garantie *GarantieCorps `json:"garantie,omitempty"`
		Motif    string         `json:"motif,omitempty" doc:"Pourquoi le dommage n'est pas couvert"`
	}
}

const formatJour = "2006-01-02"

func versGarantie(g couverture.Garantie) GarantieCorps {
	fixe, pc, _, _ := g.Franchise.Parametres()
	return GarantieCorps{Nature: string(g.Nature), PlafondCentimes: g.Plafond.EnCentimes(), FranchiseFixe: fixe.EnCentimes(), FranchisePourcent: pc, VetustePourcent: g.Vetuste}
}

func versCorps(c *couverture.Couverture) CouvertureCorps {
	b := CouvertureCorps{Contrat: c.Contrat(), Courriel: c.Courriel(), Adresse: c.Adresse(),
		Effet: c.Periode().Debut().Format(formatJour), Version: c.Version()}
	if fin, close := c.Periode().Fin(); close {
		b.Fin = fin.Format(formatJour)
	}
	for _, g := range c.Garanties() {
		b.Garanties = append(b.Garanties, versGarantie(g))
	}
	for _, ch := range c.Changements() {
		b.Changements = append(b.Changements, ChangementCorps{Le: ch.Le, Quoi: ch.Quoi})
	}
	return b
}
