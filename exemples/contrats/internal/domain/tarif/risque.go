package tarif

import (
	"fmt"
	"slices"
	"strings"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

// Risque est ce que le prospect déclare : un objet-valeur. Il ne dit rien de
// qui il est : un devis se demande sans compte.
type Risque struct {
	Maison              bool // sinon un appartement
	Surface             int  // en m²
	Zone                int  // zone tarifaire de la commune : 1, 2 ou 3
	Inondable           bool
	SinistresTroisAns   int
	ResidencePrincipale bool
	Serrure3Points      bool
	Options             []contrat.Nature // vol, bris de glace
}

// Veut dit si le prospect demande l'option.
func (r Risque) Veut(n contrat.Nature) bool { return slices.Contains(r.Options, n) }

// Valider vérifie la forme du risque, champ par champ, comme Souscrire.
func (r Risque) Valider(g Grille) error {
	var champs []contrat.ErreurChamp
	if r.Surface < 1 || r.Surface > 2000 {
		champs = append(champs, contrat.ErreurChamp{Champ: "risque.surface", Message: "de 1 à 2 000 m²"})
	}
	if _, ok := g.Zones[r.Zone]; !ok {
		champs = append(champs, contrat.ErreurChamp{Champ: "risque.zone", Message: fmt.Sprintf("zone inconnue de la grille %s", g.Ref())})
	}
	if r.SinistresTroisAns < 0 {
		champs = append(champs, contrat.ErreurChamp{Champ: "risque.sinistres_trois_ans", Message: "zéro ou plus"})
	}
	for i, o := range r.Options {
		if o != contrat.Vol && o != contrat.BrisDeGlace {
			champs = append(champs, contrat.ErreurChamp{Champ: fmt.Sprintf("risque.options[%d]", i), Message: "vol ou bris-de-glace"})
		}
	}
	if len(champs) > 0 {
		return &contrat.ErreurValidation{Champs: champs}
	}
	return nil
}

// Specification dit si un risque satisfait une règle, et sinon pourquoi
// (chapitre IV.5.2).
type Specification interface {
	Raisons(Risque) []string // vide : satisfaite
}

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
	if len(s.condition.Raisons(r)) > 0 {
		return nil
	}
	return s.alors.Raisons(r)
}

// Souscriptible : les règles d'acceptation d'un risque habitation, celles
// du chapitre IV.5.
var Souscriptible Specification = et{
	regle{"surface de plus de 400 m²", func(r Risque) bool { return r.Surface <= 400 }},
	regle{"plus de 3 sinistres en trois ans", func(r Risque) bool { return r.SinistresTroisAns <= 3 }},
	si{regle{"", func(r Risque) bool { return r.Veut(contrat.Vol) }},
		regle{"vol demandé sans serrure trois points", func(r Risque) bool { return r.Serrure3Points }}},
	si{regle{"", func(r Risque) bool { return r.Inondable }},
		regle{"résidence secondaire en zone inondable", func(r Risque) bool { return r.ResidencePrincipale }}},
}

// Accepter refuse un risque non souscriptible, avec toutes ses raisons.
func Accepter(r Risque) error {
	if raisons := Souscriptible.Raisons(r); len(raisons) > 0 {
		return contrat.Enfreinte(ErrNonSouscriptible, strings.Join(raisons, " ; "))
	}
	return nil
}
