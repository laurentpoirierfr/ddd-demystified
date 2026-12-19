package main

import "testing"

func TestClasse(t *testing.T) {
	cas := []struct {
		s     SousDomaine
		type_ Type
	}{
		{SousDomaine{"Tarification", 5, 5}, Coeur},
		{SousDomaine{"Gestion des contrats", 3, 3}, Support},
		{SousDomaine{"Identité et accès", 1, 4}, Generique},
	}
	for _, c := range cas {
		if got := c.s.Classe(); got != c.type_ {
			t.Errorf("%s : %s, attendu %s", c.s.Nom, got, c.type_)
		}
	}
}
