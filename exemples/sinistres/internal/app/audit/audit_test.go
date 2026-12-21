package audit

import (
	"errors"
	"testing"
	"time"
)

func journal(n int) []Entree {
	tete, out := Origine, []Entree{}
	le := time.Date(2026, 12, 21, 9, 0, 0, 123456789, time.UTC)
	for i := range n {
		e := Entree{ActeurID: "u-1", Acteur: "garnier", Roles: []string{"gestionnaire", "gestionnaire-senior"},
			Geste: "modifier-plafond", Objet: "H-1042", Decision: Permis, Quoi: "incendie : 200 000,00 €", Version: i + 2}
		e.Sceller(int64(i), tete, le.Add(time.Duration(i)*time.Second))
		tete = e.Empreinte
		out = append(out, e)
	}
	return out
}

func TestChaine(t *testing.T) {
	j := journal(4)
	if _, err := Verifier(j); err != nil {
		t.Fatalf("journal intact : %v", err)
	}
	if j[0].Le.Nanosecond() != 123456000 {
		t.Errorf("date non tronquée à la microseconde : %v", j[0].Le)
	}
	cas := map[string]func([]Entree) []Entree{
		"contenu modifié": func(j []Entree) []Entree { j[2].Acteur = "lefebvre"; return j },
		"entrée retirée":  func(j []Entree) []Entree { return append(j[:1], j[2:]...) },
		"ordre changé":    func(j []Entree) []Entree { j[1], j[2] = j[2], j[1]; return j },
	}
	for nom, alterer := range cas {
		_, err := Verifier(alterer(journal(4)))
		var r *Rupture
		if !errors.As(err, &r) {
			t.Errorf("%s : pas de rupture (%v)", nom, err)
		}
	}
}
