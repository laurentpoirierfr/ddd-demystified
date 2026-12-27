package encaissement_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/encaissement"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

func jour(a int, m time.Month, j int) time.Time { return time.Date(a, m, j, 0, 0, 0, 0, time.UTC) }

func echeancierMartin(t *testing.T, fois int) encaissement.Echeancier {
	t.Helper()
	e, err := encaissement.NouvelEcheancier(encaissement.Echeancier{Contrat: "H-1042", PrimeAnnuelle: valeur.Euros(365),
		Fois: fois, Debut: jour(2026, 1, 5), Mandat: encaissement.Mandat{RUM: "RUM-H-1042", IBAN: "FR7630006000011234567890189"}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestLesEcheances(t *testing.T) {
	ech := echeancierMartin(t, 12).Echeances(jour(2027, 1, 5))
	if len(ech) != 13 {
		t.Fatalf("%d échéances jusqu'au 05/01/2027, attendu 13", len(ech))
	}
	total := valeur.Montant{}
	for _, e := range ech[:12] {
		total = total.Plus(e.Montant)
	}
	if total != valeur.Euros(365) || ech[0].Montant.String() != "30,42 €" || ech[11].Montant.String() != "30,41 €" {
		t.Errorf("total %s, première %s, douzième %s", total, ech[0].Montant, ech[11].Montant)
	}
	if !ech[12].Le.Equal(jour(2027, 1, 5)) || ech[12].Montant != ech[0].Montant {
		t.Errorf("treizième : %s %s", ech[12].Le, ech[12].Montant)
	}
	if _, err := encaissement.NouvelEcheancier(encaissement.Echeancier{Contrat: "H-1042", PrimeAnnuelle: valeur.Euros(365), Fois: 5}); !errors.Is(err, encaissement.ErrEcheancier) {
		t.Errorf("cinq fois : %v", err)
	}
}

func appel(t *testing.T) *encaissement.Appel {
	t.Helper()
	e := echeancierMartin(t, 12)
	return encaissement.NouvelAppel(e, e.Echeances(jour(2026, 4, 5))[3])
}

func TestLaVieDUnAppel(t *testing.T) {
	type pas struct {
		quoi    string
		faire   func(a *encaissement.Appel) error
		etat    encaissement.Etat
		courant string
	}
	presenter := func(le time.Time) func(a *encaissement.Appel) error {
		return func(a *encaissement.Appel) error { _, err := a.Presenter(le); return err }
	}
	constater := func(id string, paye bool, m encaissement.Motif, le time.Time) func(a *encaissement.Appel) error {
		return func(a *encaissement.Appel) error {
			if !a.Constater(encaissement.Resultat{Prelevement: id, Paye: paye, Motif: m}, le) {
				return errors.New("résultat ignoré")
			}
			return nil
		}
	}
	scenarios := []struct {
		nom string
		pas []pas
	}{
		{"payé du premier coup", []pas{
			{"présenté le 05/04", presenter(jour(2026, 4, 5)), encaissement.Presente, "H-1042/2026-04/P1"},
			{"passé", constater("H-1042/2026-04/P1", true, "", jour(2026, 4, 7)), encaissement.Paye, "H-1042/2026-04/P1"},
		}},
		{"provision insuffisante, puis payé à la représentation", []pas{
			{"présenté", presenter(jour(2026, 4, 5)), encaissement.Presente, "H-1042/2026-04/P1"},
			{"rejeté, provision insuffisante", constater("H-1042/2026-04/P1", false, encaissement.ProvisionInsuffisante, jour(2026, 4, 8)), encaissement.APresenter, "H-1042/2026-04/P1"},
			{"représenté le 15/04", presenter(jour(2026, 4, 15)), encaissement.Presente, "H-1042/2026-04/P2"},
			{"passé", constater("H-1042/2026-04/P2", true, "", jour(2026, 4, 17)), encaissement.Paye, "H-1042/2026-04/P2"},
		}},
		{"deux rejets : impayé", []pas{
			{"présenté", presenter(jour(2026, 4, 5)), encaissement.Presente, "H-1042/2026-04/P1"},
			{"rejeté", constater("H-1042/2026-04/P1", false, encaissement.ProvisionInsuffisante, jour(2026, 4, 8)), encaissement.APresenter, "H-1042/2026-04/P1"},
			{"représenté", presenter(jour(2026, 4, 15)), encaissement.Presente, "H-1042/2026-04/P2"},
			{"rejeté encore", constater("H-1042/2026-04/P2", false, encaissement.ProvisionInsuffisante, jour(2026, 4, 17)), encaissement.Impaye, "H-1042/2026-04/P2"},
		}},
		{"compte clos : impayé sans représentation", []pas{
			{"présenté", presenter(jour(2026, 4, 5)), encaissement.Presente, "H-1042/2026-04/P1"},
			{"rejeté, compte clos", constater("H-1042/2026-04/P1", false, encaissement.CompteClos, jour(2026, 4, 8)), encaissement.Impaye, "H-1042/2026-04/P1"},
		}},
	}
	for _, sc := range scenarios {
		t.Run(sc.nom, func(t *testing.T) {
			a := appel(t)
			for _, p := range sc.pas {
				if err := p.faire(a); err != nil {
					t.Fatalf("%s : %v", p.quoi, err)
				}
				if a.Etat != p.etat || a.Courant() != p.courant {
					t.Fatalf("%s : %s %s, attendu %s %s", p.quoi, a.Etat, a.Courant(), p.etat, p.courant)
				}
			}
		})
	}
}

func TestLesGardeFous(t *testing.T) {
	a := appel(t)
	if _, err := a.Presenter(jour(2026, 4, 4)); !errors.Is(err, encaissement.ErrEtat) {
		t.Errorf("présenté avant l'échéance : %v", err)
	}
	if _, err := a.Presenter(jour(2026, 4, 5)); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Presenter(jour(2026, 4, 5)); !errors.Is(err, encaissement.ErrEtat) {
		t.Errorf("présenté deux fois : %v", err)
	}
	if a.Constater(encaissement.Resultat{Prelevement: "H-1042/2026-03/P1", Paye: true}, jour(2026, 4, 6)) {
		t.Error("un résultat d'un autre prélèvement a été appliqué")
	}
	a.Constater(encaissement.Resultat{Prelevement: "H-1042/2026-04/P1", Motif: encaissement.CompteClos}, jour(2026, 4, 8))
	if !a.SuspendreLe().Equal(jour(2026, 5, 8)) {
		t.Errorf("suspension le %s, attendu le 08/05", a.SuspendreLe())
	}
	if err := a.Suspendre(jour(2026, 5, 7)); !errors.Is(err, encaissement.ErrEtat) {
		t.Errorf("suspendu avant trente jours : %v", err)
	}
	if err := a.Suspendre(jour(2026, 5, 8)); err != nil || a.Etat != encaissement.Suspendu {
		t.Errorf("suspendu le 08/05 : %v, %s", err, a.Etat)
	}
}

func TestRapprocher(t *testing.T) {
	ligne := func(id string, euros int64) encaissement.LigneReleve {
		return encaissement.LigneReleve{ID: "L1", Prelevement: id, Montant: valeur.Euros(euros), Paye: true}
	}
	a := appel(t)
	if _, err := a.Presenter(jour(2026, 4, 5)); err != nil {
		t.Fatal(err)
	}
	m := a.Montant
	cas := []struct {
		a     *encaissement.Appel
		l     encaissement.LigneReleve
		issue encaissement.Issue
	}{
		{nil, ligne("H-9999/2026-04/P1", 30), encaissement.Inconnue},
		{a, ligne("H-1042/2026-04/P1", 300), encaissement.EcartDeMontant},
		{a, encaissement.LigneReleve{Prelevement: "H-1042/2026-04/P1", Montant: m, Paye: true}, encaissement.Rapprochee},
		{a, encaissement.LigneReleve{Prelevement: "H-1042/2026-04/P1", Montant: m, Paye: true}, encaissement.Perimee},
	}
	for _, c := range cas {
		if got := encaissement.Rapprocher(c.a, c.l, jour(2026, 4, 7)); got != c.issue {
			t.Errorf("%s %s : %s, attendu %s", c.l.Prelevement, c.l.Montant, got, c.issue)
		}
	}
}

func TestLeTrenteEtUn(t *testing.T) {
	e := echeancierMartin(t, 12)
	e.Debut = jour(2026, 1, 31)
	var dates []string
	for _, x := range e.Echeances(jour(2026, 5, 31)) {
		dates = append(dates, x.Le.Format("02/01"))
	}
	if got := strings.Join(dates, " "); got != "31/01 28/02 31/03 30/04 31/05" {
		t.Errorf("échéances : %s", got)
	}
}
