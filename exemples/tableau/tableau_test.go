package main

import "testing"

func TestAuPasse(t *testing.T) {
	for texte, attendu := range map[string]bool{
		"Sinistre déclaré":       true,
		"Contrat souscrit":       true,
		"Devis émis":             true,
		"Dossier ouvert":         true,
		"Réclamation reçue":      true,
		"Déclarer un sinistre":   false,
		"Paiement de la prime":   false,
		"Calcul du tarif":        false,
		"Envoi de l'attestation": false,
	} {
		if got := auPasse(texte); got != attendu {
			t.Errorf("auPasse(%q) = %v, attendu %v", texte, got, attendu)
		}
	}
}

func fautes(t *Tableau, regle string) int {
	for _, c := range Verifie(t) {
		if c.Regle == regle {
			return len(c.Fautes)
		}
	}
	return -1
}

func TestProcessus(t *testing.T) {
	tb := &Tableau{Niveau: "processus", Colonnes: []Colonne{
		{Phase: "Déclaration", Acteur: "Assuré", Commande: "Déclarer le sinistre", Evenement: "Sinistre déclaré", Politique: "Dès qu'un sinistre est déclaré"},
		{Commande: "Ouvrir le dossier"}, // pas d'événement
		{Acteur: "Gestionnaire", Evenement: "Expert missionné", Politique: "Orpheline"},
	}}
	cas := map[string]int{
		"chaque commande produit un événement":                   1,
		"chaque commande a un déclencheur (acteur ou politique)": 0,
		"chaque politique réagit à un événement":                 0,
		"chaque politique déclenche une commande":                1,
	}
	for regle, n := range cas {
		if got := fautes(tb, regle); got != n {
			t.Errorf("%s : %d fautes, attendu %d", regle, got, n)
		}
	}
	if got := fautes(tb, "chaque commande est traitée par un agrégat ou un système"); got != -1 {
		t.Errorf("règle de conception appliquée au niveau processus")
	}
}

func TestLignes(t *testing.T) {
	got := lignes("En dessous de 1 500 €, qui chiffre ?", 15)
	want := []string{"En dessous de", "1 500 €, qui", "chiffre ?"}
	if len(got) != len(want) {
		t.Fatalf("%q, attendu %q", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("%q, attendu %q", got, want)
		}
	}
}
