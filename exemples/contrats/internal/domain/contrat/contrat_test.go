package contrat

import (
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

var t0 = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

func garanties() []Garantie {
	f := valeur.FranchiseFixe(valeur.Euros(300))
	return []Garantie{
		{Incendie, f, valeur.Euros(140000)},
		{DegatDesEaux, f, valeur.Euros(2000)},
		{CatastropheNaturelle, valeur.FranchiseFixe(valeur.Euros(380)), valeur.Euros(140000)},
	}
}

func souscrire(t *testing.T) *Contrat {
	t.Helper()
	c, err := Souscrire("H-1042", Assure{"Mme Martin", "martin@example.com"},
		Bien{"12 rue des Lilas, Lyon", valeur.Euros(300000)}, t0, garanties(), t0)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSouscrireValideToutEnUneFois(t *testing.T) {
	_, err := Souscrire("X-1", Assure{"", "pas un courriel"}, Bien{"", valeur.Euros(1)}, t0,
		[]Garantie{{Nature: "inondation"}}, t0)
	var v *ErreurValidation
	if !errors.As(err, &v) || len(v.Champs) != 5 || !errors.Is(err, ErrInvalide) {
		t.Fatalf("erreur : %v", err)
	}
}

func TestSouscrireAppliqueLesRegles(t *testing.T) {
	_, err := Souscrire("H-1042", Assure{"Mme Martin", "martin@example.com"}, Bien{"Lyon", valeur.Euros(300000)}, t0,
		garanties()[:2], t0)
	if !errors.Is(err, ErrCatNatObligatoire) || !errors.Is(err, ErrRegle) {
		t.Fatalf("erreur : %v", err)
	}
}

func TestUnRefusNeModifieRienEtNeProduitRien(t *testing.T) {
	c := souscrire(t)
	if evs := c.RetirerEvenements(); len(evs) != 1 || evs[0].Type() != "contrat.souscrit.v1" {
		t.Fatalf("événements : %v", evs)
	}
	err := c.ChangerBien(Bien{"Bordeaux", valeur.Euros(100000)}, t0)
	if !errors.Is(err, ErrPlafondSuperieur) {
		t.Fatalf("erreur : %v", err)
	}
	if c.Bien().Valeur != valeur.Euros(300000) || len(c.RetirerEvenements()) != 0 {
		t.Error("le refus a laissé une trace")
	}
}

func TestChaqueCommandeProduitSonEvenement(t *testing.T) {
	c := souscrire(t)
	c.RetirerEvenements()
	f := valeur.FranchiseFixe(valeur.Euros(300))
	for _, err := range []error{
		c.AjouterGarantie(Garantie{Vol, f, valeur.Euros(8000)}, t0),
		c.ModifierPlafond(Incendie, valeur.Euros(200000), t0),
		c.ChangerBien(Bien{"Bordeaux", valeur.Euros(320000)}, t0),
		c.RetirerGarantie(Vol, t0),
		c.Resilier(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), "vente du bien", t0),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	var types []string
	for _, e := range c.RetirerEvenements() {
		types = append(types, e.Type())
	}
	want := []string{"contrat.garantie-ajoutee.v1", "contrat.plafond-modifie.v1", "contrat.bien-change.v1",
		"contrat.garantie-retiree.v1", "contrat.resilie.v1"}
	if len(types) != len(want) {
		t.Fatalf("types : %v", types)
	}
	for i := range want {
		if types[i] != want[i] {
			t.Errorf("événement %d : %s, attendu %s", i, types[i], want[i])
		}
	}
	if err := c.RetirerGarantie(DegatDesEaux, t0); !errors.Is(err, ErrContratResilie) {
		t.Errorf("après résiliation : %v", err)
	}
}

func TestReconstituerVerifieLesInvariants(t *testing.T) {
	e := souscrire(t).Etat()
	e.Bien.Valeur = valeur.Euros(1000)
	if _, err := Reconstituer(e); !errors.Is(err, ErrPlafondSuperieur) {
		t.Errorf("erreur : %v", err)
	}
}

func TestRefusExplique(t *testing.T) {
	c := souscrire(t)
	err := c.ModifierPlafond(DegatDesEaux, valeur.Euros(990000), t0)
	code, msg, ok := Refus(err)
	if !ok || code != "plafond-superieur" || !errors.Is(err, ErrPlafondSuperieur) ||
		msg != "le plafond dépasse la valeur déclarée du bien : degat-des-eaux, 990 000,00 € pour un bien de 300 000,00 €" {
		t.Errorf("%q %q %v", code, msg, ok)
	}
	if _, _, ok := Refus(errors.New("panne")); ok {
		t.Error("une panne n'est pas un refus")
	}
}
