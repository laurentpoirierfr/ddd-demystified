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
