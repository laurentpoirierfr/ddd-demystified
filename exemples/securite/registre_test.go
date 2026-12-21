package main

import "testing"

// Toute opération publiée a son entrée dans le registre, et réciproquement ;
// chaque menace a sa catégorie et ses exigences. Une opération ajoutée sans
// se demander ce qu'un autre pourrait en faire fait échouer ce test.
func TestRegistreComplet(t *testing.T) {
	r, err := lireRegistre()
	if err != nil {
		t.Fatal(err)
	}
	publiees, err := operationsPubliees("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range Ecarts(r, publiees) {
		t.Error(e)
	}
}
