// Package ouvert est un contrat sans racine : ses garanties sont exposées,
// et chacun peut les modifier.
package ouvert

import "github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"

// Contrat aux champs publics.
type Contrat struct {
	Numero    string
	Garanties []contrat.Garantie
}

// Fuyant a des champs privés, mais son accesseur renvoie la tranche
// elle-même : l'appelant partage le tableau sous-jacent.
type Fuyant struct {
	garanties []contrat.Garantie
}

// NouveauFuyant construit un contrat fuyant.
func NouveauFuyant(g ...contrat.Garantie) *Fuyant { return &Fuyant{garanties: g} }

// Garanties renvoie la tranche interne, sans copie.
func (f *Fuyant) Garanties() []contrat.Garantie { return f.garanties }
