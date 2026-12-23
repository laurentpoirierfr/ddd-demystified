package valeur

import (
	"errors"
	"testing"
	"time"
)

func TestLireMontant(t *testing.T) {
	for s, c := range map[string]int64{"1 500,00 €": 150000, "412": 41200, "34,5": 3450, "0,07": 7} {
		m, err := LireMontant(s)
		if err != nil || m.EnCentimes() != c {
			t.Errorf("%q : %v %v, attendu %d", s, m.EnCentimes(), err, c)
		}
	}
	for _, s := range []string{"-20", "12,345", "douze", ",5", "3,", "1,-5"} {
		if _, err := LireMontant(s); !errors.Is(err, ErrMontantInvalide) {
			t.Errorf("%q accepté", s)
		}
	}
}

func TestRepartirNePerdAucunCentime(t *testing.T) {
	for _, c := range []int64{41200, 1, 99999, 100} {
		m, _ := Centimes(c)
		for n := 1; n <= 12; n++ {
			s := Euros(0)
			for _, p := range m.Repartir(n) {
				s = s.Plus(p)
			}
			if s != m {
				t.Errorf("%s en %d : somme %s", m, n, s)
			}
		}
	}
}

func TestFranchiseNeDepassePasLesDommages(t *testing.T) {
	f, _ := FranchiseProportionnelle(10, Euros(300), Euros(1500))
	for _, d := range []int64{0, 100, 299, 300, 9000, 50000} {
		if fr := f.Sur(Euros(d)); fr.centimes > Euros(d).centimes {
			t.Errorf("dommages %d : franchise %s", d, fr)
		}
	}
}

func TestPeriodeFinExclue(t *testing.T) {
	p, _ := PeriodeDu(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC))
	if !p.Contient(time.Date(2026, 2, 27, 23, 0, 0, 0, time.UTC)) || p.Contient(time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC)) {
		t.Error("bornes de la période")
	}
}

func TestIBAN(t *testing.T) {
	if _, err := LireIBAN("fr76 3000 6000 0112 3456 7890 189"); err != nil {
		t.Fatal(err)
	}
	for _, faux := range []string{"FR76 3000 6000 0112 3456 7890 198", "FR76", "7630 0060 0011 2345 6789 0189"} {
		if _, err := LireIBAN(faux); !errors.Is(err, ErrIBANInvalide) {
			t.Errorf("%s : %v", faux, err)
		}
	}
	i, _ := LireIBAN("FR7630006000011234567890189")
	if got := i.Masque(); got != "FR76 **** **** 0189" {
		t.Error(got)
	}
}

// La vétusté se retire des dommages avant la franchise (chapitre VIII.7).
func TestApresVetuste(t *testing.T) {
	if got := ApresVetuste(Euros(1200), 30); got != Euros(840) {
		t.Errorf("1 200 € moins 30 %% : %s", got)
	}
	if got := ApresVetuste(Euros(1200), 0); got != Euros(1200) {
		t.Errorf("sans vétusté : %s", got)
	}
	if got := Indemnite(ApresVetuste(Euros(1200), 30), FranchiseFixe(Euros(150)), Euros(5000)); got != Euros(690) {
		t.Errorf("indemnité : %s", got)
	}
}
