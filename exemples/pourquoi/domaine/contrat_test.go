package domaine

import (
	"errors"
	"testing"
	"time"
)

func date(a int, m time.Month, j int) time.Time { return time.Date(a, m, j, 0, 0, 0, 0, time.UTC) }

func contratH1042(t *testing.T) *Contrat {
	t.Helper()
	c := NouveauContrat("H-1042", date(2026, 1, 1), map[string]Garantie{
		"degats-des-eaux": {Franchise: Euros(300), Plafond: Euros(2000)},
	})
	if err := c.Resilier(date(2026, 2, 28)); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIndemnite(t *testing.T) {
	cas := []struct {
		nom        string
		nature     string
		survenance time.Time
		dommages   Montant
		attendu    Montant
		erreur     error
	}{
		{"plafonnée après franchise", "degats-des-eaux", date(2026, 2, 20), Euros(2800), Euros(2000), nil},
		{"sous le plafond", "degats-des-eaux", date(2026, 2, 20), Euros(1000), Euros(700), nil},
		{"franchise plus grande que les dommages", "degats-des-eaux", date(2026, 2, 20), Euros(200), Euros(0), nil},
		{"dernier jour couvert", "degats-des-eaux", date(2026, 2, 28), Euros(1000), Euros(700), nil},
		{"lendemain de la fin", "degats-des-eaux", date(2026, 3, 1), Euros(1000), Euros(0), ErrHorsPeriode},
		{"avant l'effet", "degats-des-eaux", date(2025, 12, 31), Euros(1000), Euros(0), ErrHorsPeriode},
		{"garantie absente", "vol", date(2026, 2, 20), Euros(1000), Euros(0), ErrGarantieAbsente},
	}
	for _, tc := range cas {
		t.Run(tc.nom, func(t *testing.T) {
			got, err := contratH1042(t).Indemnite(tc.nature, tc.survenance, tc.dommages)
			if !errors.Is(err, tc.erreur) {
				t.Fatalf("erreur %v, attendu %v", err, tc.erreur)
			}
			if got != tc.attendu {
				t.Fatalf("indemnité %v, attendu %v", got, tc.attendu)
			}
		})
	}
}

func TestInvalidesRefuses(t *testing.T) {
	if _, err := NouveauMontant(-1); !errors.Is(err, ErrMontantNegatif) {
		t.Fatalf("montant négatif accepté : %v", err)
	}
	c := NouveauContrat("H-1043", date(2026, 1, 1), nil)
	if err := c.Resilier(date(2025, 6, 1)); !errors.Is(err, ErrPeriodeInversee) {
		t.Fatalf("résiliation avant l'effet acceptée : %v", err)
	}
}
