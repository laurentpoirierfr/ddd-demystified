package tarif

import (
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Validite : la durée pendant laquelle la compagnie s'engage sur un devis.
const Validite = 30 * 24 * time.Hour

// Devis est un prix proposé à un prospect, pour un risque et une date
// d'effet. Il garde la grille qui l'a calculé (son identifiant et sa
// référence), et le calcul ligne à ligne : de quoi l'expliquer après coup.
type Devis struct {
	ID        string
	Risque    Risque
	Effet     time.Time
	GrilleID  int64
	GrilleRef string
	Prime     valeur.Montant
	Lignes    []Ligne
	CalculeLe time.Time
	ExpireLe  time.Time
}

// Etablir calcule le devis d'un risque pour un contrat qui prendrait effet
// le jour effet, avec la grille qui s'applique à l'instant maintenant.
func Etablir(id string, r Risque, effet time.Time, grilles []Grille, maintenant time.Time) (Devis, error) {
	maintenant = maintenant.UTC()
	effet = contrat.JourDe(effet)
	if effet.Before(contrat.JourDe(maintenant)) {
		return Devis{}, &contrat.ErreurValidation{Champs: []contrat.ErreurChamp{{Champ: "effet", Message: "aujourd'hui ou plus tard"}}}
	}
	g, err := Choisir(grilles, effet, maintenant)
	if err != nil {
		return Devis{}, err
	}
	if err := r.Valider(g); err != nil {
		return Devis{}, err
	}
	if err := Accepter(r); err != nil {
		return Devis{}, err
	}
	prime, lignes := g.Calculer(r)
	return Devis{ID: id, Risque: r, Effet: effet, GrilleID: g.ID, GrilleRef: g.Ref(), Prime: prime, Lignes: lignes,
		CalculeLe: maintenant, ExpireLe: maintenant.Add(Validite)}, nil
}

// Explication : le devis refait avec sa grille, et ce qu'en dirait la
// grille d'aujourd'hui.
type Explication struct {
	Devis       Devis
	Refait      valeur.Montant // la prime recalculée avec la grille du devis
	AIdentique  bool           // le calcul et ses lignes sont ceux du devis
	Aujourdhui  string         // la grille qu'on choisirait aujourd'hui
	PrimeAujour valeur.Montant // et la prime qu'elle donnerait
}

// Expliquer refait le calcul du devis avec sa grille (g, retrouvée par son
// identifiant), et le compare à la grille qu'on choisirait à l'instant
// maintenant pour la même date d'effet.
func Expliquer(d Devis, g Grille, grilles []Grille, maintenant time.Time) (Explication, error) {
	if g.ID != d.GrilleID {
		return Explication{}, fmt.Errorf("devis %s : grille %d, pas %d", d.ID, d.GrilleID, g.ID)
	}
	refait, lignes := g.Calculer(d.Risque)
	e := Explication{Devis: d, Refait: refait, AIdentique: refait == d.Prime && egales(lignes, d.Lignes)}
	if actuelle, err := Choisir(grilles, d.Effet, maintenant); err == nil {
		e.Aujourdhui = actuelle.Ref()
		e.PrimeAujour, _ = actuelle.Calculer(d.Risque)
	}
	return e, nil
}

func egales(a, b []Ligne) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
