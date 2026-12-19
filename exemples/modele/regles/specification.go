package regles

import (
	"fmt"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
)

// Specification dit si un risque satisfait une règle, et sinon pourquoi.
// Une même spécification sert à valider une souscription, à expliquer un
// refus, et à sélectionner des contrats dans un portefeuille.
type Specification interface {
	Raisons(Risque) []string // vide : satisfaite
}

// Satisfaite dit si le risque satisfait la spécification.
func Satisfaite(s Specification, r Risque) bool { return len(s.Raisons(r)) == 0 }

type regle struct {
	raison string
	test   func(Risque) bool
}

func (g regle) Raisons(r Risque) []string {
	if g.test(r) {
		return nil
	}
	return []string{g.raison}
}

type et []Specification

func (e et) Raisons(r Risque) []string {
	var out []string
	for _, s := range e {
		out = append(out, s.Raisons(r)...)
	}
	return out
}

type si struct{ condition, alors Specification }

func (s si) Raisons(r Risque) []string {
	if !Satisfaite(s.condition, r) {
		return nil
	}
	return s.alors.Raisons(r)
}

// Et : toutes les spécifications.
func Et(s ...Specification) Specification { return et(s) }

// Si : la seconde spécification ne s'applique que quand la première est
// satisfaite.
func Si(condition, alors Specification) Specification { return si{condition, alors} }

// Les règles élémentaires de la souscription (fictives).
func SurfaceAuPlus(m2 int) Specification {
	return regle{fmt.Sprintf("surface de plus de %d m²", m2), func(r Risque) bool { return r.Surface <= m2 }}
}

func SinistresAuPlus(n int) Specification {
	return regle{fmt.Sprintf("plus de %d sinistre(s) en trois ans", n), func(r Risque) bool { return r.SinistresTroisAns <= n }}
}

func VeutOption(n contrat.Nature) Specification {
	return regle{"sans option " + string(n), func(r Risque) bool { return r.veut(n) }}
}

var (
	SerrureTroisPoints  = regle{"vol demandé sans serrure trois points", func(r Risque) bool { return r.Serrure3Points }}
	EnZoneInondable     = regle{"hors zone inondable", func(r Risque) bool { return r.Inondable }}
	ResidencePrincipale = regle{"résidence secondaire en zone inondable", func(r Risque) bool { return r.ResidencePrincipale }}
	Principale          = regle{"résidence secondaire", func(r Risque) bool { return r.ResidencePrincipale }}
)

// Souscriptible : les règles d'acceptation d'un risque habitation.
var Souscriptible = Et(
	SurfaceAuPlus(400),
	SinistresAuPlus(3),
	Si(VeutOption(contrat.Vol), SerrureTroisPoints),
	Si(EnZoneInondable, ResidencePrincipale),
)

// OffreBrisSansFranchise : la nouvelle offre, réservée aux bons risques.
var OffreBrisSansFranchise = Et(SinistresAuPlus(0), Principale)
