// Package temps garde l'histoire d'une valeur du contrat (ici, un plafond)
// de trois façons : écrasée, datée par son effet, et bitemporelle. Seule la
// dernière répond aux deux questions du métier : « quelle valeur
// s'appliquait à telle date ? » et « que savait-on à telle date ? ».
package temps

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

// Ecrase garde la dernière valeur saisie, et la date de la saisie.
type Ecrase struct {
	Valeur    valeur.Montant
	ModifieLe time.Time
}

// Enregistrer remplace la valeur ; la date d'effet est perdue.
func (e *Ecrase) Enregistrer(v valeur.Montant, _ time.Time, saisiLe time.Time) {
	e.Valeur, e.ModifieLe = v, saisiLe
}

// Periode d'effet : du jour Du inclus au jour Au exclu ; Au nul : sans fin.
type Periode struct{ Du, Au time.Time }

func (p Periode) contient(t time.Time) bool {
	return !t.Before(p.Du) && (p.Au.IsZero() || t.Before(p.Au))
}

// Ligne d'historique bitemporel : une valeur, sa période d'effet, et la
// période pendant laquelle on l'a tenue pour vraie (de SaisiLe à
// RemplaceLe exclu ; RemplaceLe nul : on la tient toujours pour vraie).
type Ligne struct {
	Valeur     valeur.Montant
	Effet      Periode
	SaisiLe    time.Time
	RemplaceLe time.Time
}

func (l Ligne) connueLe(t time.Time) bool {
	return !t.Before(l.SaisiLe) && (l.RemplaceLe.IsZero() || t.Before(l.RemplaceLe))
}

// Unitemporel garde l'histoire des dates d'effet, réécrite à chaque saisie.
type Unitemporel struct{ Lignes []Ligne }

// Bitemporel garde l'histoire des dates d'effet et l'histoire des saisies :
// on n'efface jamais, on remplace.
type Bitemporel struct{ Lignes []Ligne }

// Enregistrer applique la valeur v à partir du jour effet, jusqu'au
// prochain changement déjà prévu ; la saisie a lieu le jour saisiLe.
func (h *Bitemporel) Enregistrer(v valeur.Montant, effet, saisiLe time.Time) {
	nouvelle := Ligne{Valeur: v, Effet: Periode{Du: effet}, SaisiLe: saisiLe}
	var ajout []Ligne
	for i, l := range h.Lignes {
		if !l.RemplaceLe.IsZero() || !l.Effet.contient(effet) {
			continue
		}
		// La ligne couvrait la date d'effet : on la tient désormais pour
		// remplacée, et on garde, saisie aujourd'hui, sa partie d'avant.
		h.Lignes[i].RemplaceLe = saisiLe
		nouvelle.Effet.Au = l.Effet.Au
		if l.Effet.Du.Before(effet) {
			ajout = append(ajout, Ligne{Valeur: l.Valeur, Effet: Periode{l.Effet.Du, effet}, SaisiLe: saisiLe})
		}
	}
	h.Lignes = append(append(h.Lignes, ajout...), nouvelle)
}

// Lire rend la valeur qui s'appliquait au jour effet, telle qu'on la
// connaissait le jour connuLe.
func (h *Bitemporel) Lire(effet, connuLe time.Time) (valeur.Montant, bool) {
	for _, l := range h.Lignes {
		if l.connueLe(connuLe) && l.Effet.contient(effet) {
			return l.Valeur, true
		}
	}
	return valeur.Montant{}, false
}

// Enregistrer réécrit l'histoire des effets : ce qu'on croyait avant est
// perdu.
func (h *Unitemporel) Enregistrer(v valeur.Montant, effet, saisiLe time.Time) {
	b := Bitemporel{Lignes: h.Lignes}
	b.Enregistrer(v, effet, saisiLe)
	h.Lignes = h.Lignes[:0]
	for _, l := range b.Lignes {
		if l.RemplaceLe.IsZero() {
			h.Lignes = append(h.Lignes, l)
		}
	}
}

// Lire rend la valeur qui s'appliquait au jour effet, selon ce qu'on sait
// aujourd'hui : il n'y a pas d'autre savoir.
func (h *Unitemporel) Lire(effet time.Time) (valeur.Montant, bool) {
	for _, l := range h.Lignes {
		if l.Effet.contient(effet) {
			return l.Valeur, true
		}
	}
	return valeur.Montant{}, false
}
