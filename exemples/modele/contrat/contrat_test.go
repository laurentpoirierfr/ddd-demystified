package contrat

import (
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

func nouveau(t *testing.T) *Contrat {
	t.Helper()
	f := valeur.FranchiseFixe(valeur.Euros(300))
	c, err := Nouveau("H-1042", "Mme Martin", Bien{"12 rue des Lilas", valeur.Euros(300000)},
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Garantie{Incendie, f, valeur.Euros(250000)},
		Garantie{CatastropheNaturelle, f, valeur.Euros(250000)})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestUnRefusNeModifieRien(t *testing.T) {
	c := nouveau(t)
	err := c.RetirerGarantie(CatastropheNaturelle)
	if !errors.Is(err, ErrCatNatObligatoire) {
		t.Fatalf("erreur %v", err)
	}
	if len(c.Garanties()) != 2 {
		t.Errorf("garanties modifiées malgré le refus : %v", c.Garanties())
	}
}

func TestDemenagementVersUnBienMoinsCher(t *testing.T) {
	c := nouveau(t)
	err := c.ChangerBien(Bien{"2 rue Basse", valeur.Euros(150000)})
	if !errors.Is(err, ErrPlafondSuperieur) {
		t.Fatalf("erreur %v", err)
	}
	if c.Bien().Valeur != valeur.Euros(300000) {
		t.Error("bien modifié malgré le refus")
	}
}

func TestGarantieEnDouble(t *testing.T) {
	c := nouveau(t)
	if err := c.AjouterGarantie(Garantie{Incendie, valeur.FranchiseFixe(valeur.Euros(0)), valeur.Euros(1)}); !errors.Is(err, ErrGarantieEnDouble) {
		t.Errorf("erreur %v", err)
	}
}

func TestUnRefusNeProduitAucunEvenement(t *testing.T) {
	c := nouveau(t)
	if n := len(c.RetirerEvenements()); n != 1 {
		t.Fatalf("%d événements à la souscription, attendu 1", n)
	}
	_ = c.RetirerGarantie(CatastropheNaturelle)
	if n := len(c.RetirerEvenements()); n != 0 {
		t.Errorf("%d événements après un refus", n)
	}
	_ = c.ModifierPlafond(Incendie, valeur.Euros(200000))
	evs := c.RetirerEvenements()
	if len(evs) != 1 || evs[0].Nom() != "PlafondModifie" {
		t.Errorf("événements : %v", evs)
	}
}
