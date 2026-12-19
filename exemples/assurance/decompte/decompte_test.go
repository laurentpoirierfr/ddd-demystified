package decompte

import "testing"

var biens = []Bien{
	{Libelle: "Canapé et livres", Mobilier: true, ValeurANeuf: 400000, VetustePct: 25},
	{Libelle: "Peintures du séjour", Mobilier: false, ValeurANeuf: 120000, VetustePct: 0},
}

func TestDecompte(t *testing.T) {
	g := Garantie{Franchise: 30000, Plafond: 500000, CapitalMobilier: 1500000,
		ValeurMobilier: 2500000, ReglePropAppliq: true}
	if _, got := Calcule(biens, g); got != 270000 {
		t.Fatalf("indemnité %v, attendu 2700,00 €", got)
	}
	g.ReglePropAppliq = false
	if _, got := Calcule(biens, g); got != 390000 {
		t.Fatalf("sans règle proportionnelle : %v, attendu 3900,00 €", got)
	}
	g.Plafond = 200000
	if _, got := Calcule(biens, g); got != 200000 {
		t.Fatalf("plafonné : %v, attendu 2000,00 €", got)
	}
}
