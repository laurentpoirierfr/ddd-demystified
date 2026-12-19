package main

import (
	"reflect"
	"testing"
)

func TestMots(t *testing.T) {
	for entree, attendu := range map[string][]string{
		"DateSinistre":       {"date", "sinistre"},
		"claimId":            {"claim", "id"},
		"Date de l'incident": {"date", "incident"},
		"Mes polices":        {"police"},
		"PriseEnCharge":      {"prise", "en", "charge"},
	} {
		if got := mots(entree); !reflect.DeepEqual(got, attendu) {
			t.Errorf("mots(%q) = %q, attendu %q", entree, got, attendu)
		}
	}
}

func TestAnalyse(t *testing.T) {
	g, err := lireGlossaire("glossaire.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for dossier, n := range map[string]int{"./avant": 13, "./apres": 0} {
		cs, err := Analyse(g, "sinistres,contrats,indemnisation", dossier)
		if err != nil {
			t.Fatal(err)
		}
		if len(cs) != n {
			t.Errorf("%s : %d constats, attendu %d : %v", dossier, len(cs), n, cs)
		}
	}
}
