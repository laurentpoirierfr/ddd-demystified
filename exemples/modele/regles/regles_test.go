package regles

import (
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

func TestPrime(t *testing.T) {
	b := BaremeAu(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	cas := []struct {
		nom     string
		r       Risque
		attendu int64 // centimes
	}{
		{"maison zone 2 avec vol", Risque{Maison: true, Surface: 120, Zone: 2, ResidencePrincipale: true, Options: []contrat.Nature{contrat.Vol}}, 33480},
		{"petit appartement : le minimum", Risque{Surface: 30, Zone: 1, ResidencePrincipale: true}, 12000},
		{"deux sinistres : + 30 %", Risque{Maison: true, Surface: 100, Zone: 1, ResidencePrincipale: true, SinistresTroisAns: 2}, 27300},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			if p, _ := b.Prime(c.r); p.EnCentimes() != c.attendu {
				t.Errorf("prime %s, attendu %d centimes", p, c.attendu)
			}
		})
	}
}

func TestBaremeSelonLaDateDEffet(t *testing.T) {
	if b := BaremeAu(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)); b.Nom != "barème 2027" {
		t.Errorf("au 1er janvier 2027 : %s", b.Nom)
	}
	if b := BaremeAu(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)); b.Nom != "barème 2026" {
		t.Errorf("au 31 décembre 2026 : %s", b.Nom)
	}
}

func TestSouscriptibleExpliqueSesRefus(t *testing.T) {
	r := Risque{Surface: 80, Inondable: true, Options: []contrat.Nature{contrat.Vol}}
	raisons := Souscriptible.Raisons(r)
	if len(raisons) != 2 {
		t.Errorf("raisons : %v", raisons)
	}
}

func TestPolitiqueQuandBienChange(t *testing.T) {
	f := valeur.FranchiseFixe(valeur.Euros(300))
	gs := []contrat.Garantie{{Nature: contrat.Incendie, Franchise: f, Plafond: valeur.Euros(120000)}}
	e := contrat.BienChange{Contrat: "H-1", Nouveau: contrat.Bien{Valeur: valeur.Euros(150000)}}
	if cmds := QuandBienChange(e, gs); len(cmds) != 0 {
		t.Errorf("plafond déjà à 80 %% : %v", cmds)
	}
}
