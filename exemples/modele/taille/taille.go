// Package taille simule une année d'activité sur un portefeuille de
// contrats, pour comparer deux découpages : un grand agrégat (le contrat
// avec ses dossiers de sinistre et ses paiements) et trois petits (contrat,
// dossier, échéancier).
package taille

import (
	"math/rand/v2"
	"sort"
)

// Operation est une modification d'un agrégat, qui l'occupe de Debut à Fin
// (en minutes ouvrées depuis le début de l'année).
type Operation struct {
	Contrat int
	Sorte   string // avenant, dossier, paiement
	Dossier int    // pour une opération sur un dossier
	Debut   int
	Fin     int
	Passe   int // avenants des années passées du contrat
}

// Resultat d'un découpage.
type Resultat struct {
	Operations int
	Conflits   int
	Charges    int // entités chargées, au total, pour toutes les opérations
}

const minutesParAn = 250 * 9 * 60 // 250 jours ouvrés de 9 heures

// Simuler produit les opérations d'une année, avec une graine fixe.
func Simuler(contrats int, graine uint64) []Operation {
	r := rand.New(rand.NewPCG(graine, 1))
	var ops []Operation
	for c := range contrats {
		passe := 3 + r.IntN(8) // le contrat a cinq ans et 3 à 10 avenants
		for range r.IntN(4) {  // 0 à 3 avenants par an, 15 minutes chacun
			d := r.IntN(minutesParAn)
			ops = append(ops, Operation{Contrat: c, Sorte: "avenant", Debut: d, Fin: d + 15, Passe: passe})
		}
		for range 12 { // un paiement par mois, en ligne, 1 minute
			d := r.IntN(minutesParAn)
			ops = append(ops, Operation{Contrat: c, Sorte: "paiement", Debut: d, Fin: d + 1, Passe: passe})
		}
		if r.IntN(100) < 10 { // un sinistre pour un contrat sur dix
			// 8 à 20 actions d'un gestionnaire sur deux mois, 30 minutes,
			// l'une après l'autre.
			d := r.IntN(minutesParAn - 40*9*60)
			for range 8 + r.IntN(13) {
				ops = append(ops, Operation{Contrat: c, Sorte: "dossier", Dossier: c, Debut: d, Fin: d + 30, Passe: passe})
				d += 30 + r.IntN(3*9*60)
			}
		}
	}
	sort.Slice(ops, func(i, j int) bool { return ops[i].Debut < ops[j].Debut })
	return ops
}

// Mesurer compte les conflits (deux opérations qui modifient le même
// agrégat en même temps) et les entités chargées à chaque opération.
// agregat dit à quel agrégat appartient une opération, et combien
// d'entités il comptait au début de l'année.
func Mesurer(ops []Operation, agregat func(Operation) (string, int)) Resultat {
	res := Resultat{Operations: len(ops)}
	finDe := map[string]int{} // fin de la dernière opération sur chaque agrégat
	taille := map[string]int{}
	for _, o := range ops {
		a, initial := agregat(o)
		if _, vu := taille[a]; !vu {
			taille[a] = initial
		}
		if o.Debut < finDe[a] {
			res.Conflits++
		}
		finDe[a] = max(finDe[a], o.Fin)
		taille[a]++ // chaque opération ajoute une entité : avenant, paiement, action
		res.Charges += taille[a]
	}
	return res
}
