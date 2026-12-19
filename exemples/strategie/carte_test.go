package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCarteCompagnieCoherente(t *testing.T) {
	c, err := lireCarteContextes("carte.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if !c.Verifie(&b) {
		t.Fatalf("carte refusée :\n%s", b.String())
	}
}

func TestCarteFautiveRefusee(t *testing.T) {
	c, err := lireCarteContextes("../../content/docs/decouper/carte/motifs/fautive.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if c.Verifie(&b) {
		t.Fatal("la carte fautive est acceptée")
	}
	if n := strings.Count(b.String(), "ÉCHEC"); n != 3 {
		t.Errorf("%d échecs, attendu 3 :\n%s", n, b.String())
	}
}

func TestImpactAnticorruptionArreteLeChangement(t *testing.T) {
	c, err := lireCarteContextes("carte.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	c.Impact(&b, "Gestion historique")
	if strings.Count(b.String(), "\n") != 2 || !strings.Contains(b.String(), "anticorruption") {
		t.Errorf("impact inattendu :\n%s", b.String())
	}
}

func TestUneEquipeParContexte(t *testing.T) {
	c, err := lireCarteContextes("carte.yaml")
	if err != nil {
		t.Fatal(err)
	}
	o, err := lireOrganisations("equipes.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if !o.Relations(&b, "par contexte", c) {
		t.Fatalf("organisation refusée :\n%s", b.String())
	}
	f, err := lireOrganisations("../../content/docs/decouper/equipes/proprietaire/premier-jet.yaml")
	if err != nil {
		t.Fatal(err)
	}
	b.Reset()
	if f.Relations(&b, "premier jet", c) {
		t.Fatalf("premier jet accepté :\n%s", b.String())
	}
}
