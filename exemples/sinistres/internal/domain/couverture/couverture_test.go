package couverture

import (
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

func jour(m time.Month, j int) time.Time { return time.Date(2026, m, j, 0, 0, 0, 0, time.UTC) }

func ouverte() *Couverture {
	f := valeur.FranchiseFixe(valeur.Euros(300))
	return Ouvrir(ContratOuvert{Numero: "H-1042", Courriel: "martin@example.com", Adresse: "Lyon", Effet: jour(1, 1),
		Garanties: []Garantie{{"incendie", f, valeur.Euros(140000), 0}, {"degat-des-eaux", f, valeur.Euros(2000), 0}}, Le: jour(1, 1)})
}

func TestCouvre(t *testing.T) {
	c := ouverte()
	if g, err := c.Couvre("degat-des-eaux", jour(3, 10)); err != nil || g.Plafond != valeur.Euros(2000) {
		t.Errorf("%v %v", g, err)
	}
	if _, err := c.Couvre("vol", jour(3, 10)); !errors.Is(err, ErrNonCouverte) {
		t.Errorf("vol : %v", err)
	}
	if _, err := c.Couvre("incendie", time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)); !errors.Is(err, ErrHorsPeriode) {
		t.Errorf("avant l'effet : %v", err)
	}
}

func TestAppliquer(t *testing.T) {
	c := ouverte()
	for _, f := range []Fait{
		PlafondChange{"H-1042", "degat-des-eaux", valeur.Euros(5000), jour(3, 1)},
		GarantieRetiree{"H-1042", "incendie", jour(4, 1)},
		ContratClos{"H-1042", jour(6, 30), jour(5, 2)},
	} {
		if err := c.Appliquer(f); err != nil {
			t.Fatal(err)
		}
	}
	if g, err := c.Couvre("degat-des-eaux", jour(6, 1)); err != nil || g.Plafond != valeur.Euros(5000) {
		t.Errorf("%v %v", g, err)
	}
	if _, err := c.Couvre("degat-des-eaux", jour(7, 1)); !errors.Is(err, ErrHorsPeriode) {
		t.Errorf("après la fin : %v", err)
	}
	if n := len(c.Changements()); n != 4 {
		t.Errorf("%d changements", n)
	}
	if err := c.Appliquer(GarantieRetiree{"H-1042", "vol", jour(5, 3)}); !errors.Is(err, ErrFaitIncoherent) {
		t.Errorf("incohérent : %v", err)
	}
	if err := c.Appliquer(PlafondChange{"H-9999", "incendie", valeur.Euros(1), jour(5, 3)}); !errors.Is(err, ErrFaitIncoherent) {
		t.Errorf("autre contrat : %v", err)
	}
}
