package regles

import (
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

// Bareme est une politique de tarification : ses paramètres changent
// chaque année, la façon de calculer reste.
type Bareme struct {
	Nom              string
	DepuisLe         time.Time
	CentimesM2Maison int64
	CentimesM2Appart int64
	Zones            map[int]int64 // coefficient de zone, en %
	ParSinistre      int64         // majoration par sinistre des trois dernières années, en %
	Secondaire       int64         // majoration d'une résidence secondaire, en %
	OptionVol        valeur.Montant
	OptionBris       valeur.Montant
	Minimum          valeur.Montant
}

// Baremes de la compagnie (fictifs).
var Baremes = []Bareme{
	{Nom: "barème 2026", DepuisLe: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		CentimesM2Maison: 210, CentimesM2Appart: 160, Zones: map[int]int64{1: 100, 2: 115, 3: 130},
		ParSinistre: 15, Secondaire: 20, OptionVol: valeur.Euros(45), OptionBris: valeur.Euros(25), Minimum: valeur.Euros(120)},
	{Nom: "barème 2027", DepuisLe: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		CentimesM2Maison: 218, CentimesM2Appart: 166, Zones: map[int]int64{1: 100, 2: 115, 3: 140},
		ParSinistre: 15, Secondaire: 20, OptionVol: valeur.Euros(48), OptionBris: valeur.Euros(25), Minimum: valeur.Euros(125)},
}

// BaremeAu choisit le barème en vigueur à la date d'effet du contrat.
func BaremeAu(effet time.Time) Bareme {
	b := Baremes[0]
	for _, x := range Baremes {
		if !effet.Before(x.DepuisLe) {
			b = x
		}
	}
	return b
}

// Prime calcule la prime annuelle, et le détail du calcul, ligne à ligne :
// une règle qui s'explique.
func (b Bareme) Prime(r Risque) (valeur.Montant, []string) {
	var detail []string
	note := func(f string, a ...any) { detail = append(detail, fmt.Sprintf(f, a...)) }
	parM2, sorte := b.CentimesM2Appart, "appartement"
	if r.Maison {
		parM2, sorte = b.CentimesM2Maison, "maison"
	}
	p, _ := valeur.Centimes(parM2 * int64(r.Surface))
	note("base %s, %d m² × %d,%02d €", sorte, r.Surface, parM2/100, parM2%100)
	p = p.Pourcent(b.Zones[r.Zone])
	note("zone %d : × %d %%", r.Zone, b.Zones[r.Zone])
	if r.SinistresTroisAns > 0 {
		p = p.Pourcent(100 + b.ParSinistre*int64(r.SinistresTroisAns))
		note("%d sinistre(s) en trois ans : + %d %%", r.SinistresTroisAns, b.ParSinistre*int64(r.SinistresTroisAns))
	}
	if !r.ResidencePrincipale {
		p = p.Pourcent(100 + b.Secondaire)
		note("résidence secondaire : + %d %%", b.Secondaire)
	}
	if r.veut(contrat.Vol) {
		p = p.Plus(b.OptionVol)
		note("option vol : + %s", b.OptionVol)
	}
	if r.veut(contrat.BrisDeGlace) {
		p = p.Plus(b.OptionBris)
		note("option bris de glace : + %s", b.OptionBris)
	}
	if p.AuMoins(b.Minimum) != p {
		note("minimum de prime : %s", b.Minimum)
		p = b.Minimum
	}
	return p, detail
}
