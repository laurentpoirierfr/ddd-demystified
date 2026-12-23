package httpapi

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

// Les contraintes des étiquettes (minimum, maxLength…) documentent le
// contrat et rejettent tôt les demandes mal formées. Le domaine reste la
// source de vérité, et valide à nouveau. Les montants sont en centimes.

// FranchiseCorps : fixe, ou proportionnelle aux dommages, bornée.
type FranchiseCorps struct {
	FixeCentimes int64 `json:"fixe_centimes,omitempty" minimum:"0" doc:"Franchise fixe, en centimes" example:"30000"`
	Pourcent     int64 `json:"pourcent,omitempty" minimum:"0" maximum:"100" doc:"Franchise proportionnelle : pourcentage des dommages"`
	MinCentimes  int64 `json:"min_centimes,omitempty" minimum:"0" doc:"Minimum de la franchise proportionnelle"`
	MaxCentimes  int64 `json:"max_centimes,omitempty" minimum:"0" doc:"Maximum de la franchise proportionnelle"`
}

// GarantieCorps est une garantie, en entrée comme en sortie.
type GarantieCorps struct {
	Nature          string         `json:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle,dommages-electriques"`
	Franchise       FranchiseCorps `json:"franchise"`
	PlafondCentimes int64          `json:"plafond_centimes" minimum:"0" doc:"Plafond d'indemnisation, en centimes" example:"14000000"`
	VetustePourcent int64          `json:"vetuste_pourcent,omitempty" minimum:"0" maximum:"80" doc:"Vétusté : part retirée des dommages pour l'âge des biens, en pour cent"`
}

// BienCorps est le logement assuré.
type BienCorps struct {
	Adresse        string `json:"adresse" minLength:"1" maxLength:"300" example:"12 rue des Lilas, Lyon"`
	ValeurCentimes int64  `json:"valeur_centimes" minimum:"0" doc:"Valeur déclarée, en centimes" example:"30000000"`
}

// AssureCorps est le titulaire du contrat.
type AssureCorps struct {
	Nom      string `json:"nom" minLength:"1" maxLength:"200" example:"Mme Martin"`
	Courriel string `json:"courriel" format:"email" maxLength:"254" example:"martin@example.com"`
}

// SouscrireEntree est la demande de souscription.
type SouscrireEntree struct {
	Body struct {
		Numero    string          `json:"numero" pattern:"^[HA]-[0-9]{4,10}$" doc:"Numéro attribué par le service commercial" example:"H-1042"`
		Assure    AssureCorps     `json:"assure"`
		Bien      BienCorps       `json:"bien"`
		Effet     string          `json:"effet" format:"date" doc:"Date d'effet" example:"2026-01-01"`
		Garanties []GarantieCorps `json:"garanties" minItems:"1" maxItems:"6"`
	}
}

// NumeroEntree désigne un contrat.
type NumeroEntree struct {
	Numero string `path:"numero" pattern:"^[HA]-[0-9]{4,10}$" doc:"Numéro du contrat" example:"H-1042"`
}

// Condition porte l'en-tête If-Match : la version (ETag) sur laquelle
// l'appelant fonde sa demande. Facultatif : sans lui, la commande s'applique
// à la version courante.
type Condition struct {
	IfMatch string `header:"If-Match" doc:"ETag lu avant la demande ; 412 si le contrat a changé depuis" example:"\"3\""`
}

// ListerEntree filtre et pagine la liste.
type ListerEntree struct {
	Courriel string `query:"courriel" format:"email" doc:"Seulement les contrats de cet assuré"`
	Apres    string `query:"apres" doc:"Curseur : la valeur suivant de la page précédente"`
	Limite   int    `query:"limite" minimum:"1" maximum:"100" default:"20" doc:"Taille de la page"`
}

// AjouterGarantieEntree souscrit une garantie de plus.
type AjouterGarantieEntree struct {
	NumeroEntree
	Condition
	Body GarantieCorps
}

// RetirerGarantieEntree retire une garantie.
type RetirerGarantieEntree struct {
	NumeroEntree
	Condition
	Nature string `path:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle,dommages-electriques"`
}

// ModifierPlafondEntree change le plafond d'une garantie.
type ModifierPlafondEntree struct {
	NumeroEntree
	Condition
	Nature string `path:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle,dommages-electriques"`
	Body   struct {
		PlafondCentimes int64 `json:"plafond_centimes" minimum:"0" example:"500000"`
	}
}

// ChangerBienEntree enregistre un déménagement.
type ChangerBienEntree struct {
	NumeroEntree
	Condition
	Body BienCorps
}

// ResilierEntree met fin au contrat.
type ResilierEntree struct {
	NumeroEntree
	Condition
	Body struct {
		Fin   string `json:"fin" format:"date" doc:"Dernier jour couvert" example:"2026-12-31"`
		Motif string `json:"motif,omitempty" maxLength:"500" example:"Vente du logement"`
	}
}

// ContratCorps est la représentation d'un contrat.
type ContratCorps struct {
	Numero     string          `json:"numero" example:"H-1042"`
	Assure     AssureCorps     `json:"assure"`
	Bien       BienCorps       `json:"bien"`
	Effet      string          `json:"effet" format:"date"`
	Fin        string          `json:"fin,omitempty" format:"date" doc:"Absente tant que le contrat court"`
	Statut     string          `json:"statut" enum:"en-cours,resilie"`
	Garanties  []GarantieCorps `json:"garanties"`
	Version    int             `json:"version" doc:"Incrémentée à chaque changement ; aussi dans l'en-tête ETag"`
	SouscritLe time.Time       `json:"souscrit_le"`
	ModifieLe  time.Time       `json:"modifie_le"`
}

// ContratSortie est un contrat, avec sa version en ETag.
type ContratSortie struct {
	ETag string `header:"ETag" doc:"Version du contrat, à renvoyer en If-Match"`
	Body ContratCorps
}

// ContratCreeSortie ajoute l'adresse du contrat créé.
type ContratCreeSortie struct {
	Location string `header:"Location" doc:"Adresse du nouveau contrat"`
	ETag     string `header:"ETag"`
	Body     ContratCorps
}

// PageSortie est une page de contrats.
type PageSortie struct {
	Body struct {
		Contrats []ContratCorps `json:"contrats"`
		Suivant  string         `json:"suivant,omitempty" doc:"Curseur de la page suivante ; absent sur la dernière"`
	}
}

const formatJour = "2006-01-02"

func versCorps(c *contrat.Contrat) ContratCorps {
	e := c.Etat()
	b := ContratCorps{
		Numero: string(e.Numero), Assure: AssureCorps{Nom: e.Assure.Nom, Courriel: e.Assure.Courriel},
		Bien:  BienCorps{Adresse: e.Bien.Adresse, ValeurCentimes: e.Bien.Valeur.EnCentimes()},
		Effet: e.Periode.Debut().Format(formatJour), Statut: "en-cours",
		Garanties: make([]GarantieCorps, len(e.Garanties)), Version: e.Version,
		SouscritLe: e.SouscritLe, ModifieLe: e.ModifieLe,
	}
	if fin, close := e.Periode.Fin(); close {
		b.Fin = fin.Format(formatJour)
	}
	if e.Resilie {
		b.Statut = "resilie"
	}
	for i, g := range e.Garanties {
		fixe, pc, mn, mx := g.Franchise.Parametres()
		b.Garanties[i] = GarantieCorps{Nature: string(g.Nature), PlafondCentimes: g.Plafond.EnCentimes(), VetustePourcent: g.Vetuste,
			Franchise: FranchiseCorps{FixeCentimes: fixe.EnCentimes(), Pourcent: pc, MinCentimes: mn.EnCentimes(), MaxCentimes: mx.EnCentimes()}}
	}
	return b
}
