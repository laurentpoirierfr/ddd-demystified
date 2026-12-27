package tarif

// Les tests du chapitre V.9 : la tarification dans le service. Ils
// journalisent les devis, leur grille et leur explication (go test -v).

import (
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

func le(a int, m time.Month, j, h int) time.Time { return time.Date(a, m, j, h, 0, 0, 0, time.UTC) }

// publiees : les grilles de référence, avec leurs identifiants en base.
func publiees() []Grille {
	gs := Reference()
	for i := range gs {
		gs[i].ID = int64(i + 1)
	}
	return gs
}

// prospect : un appartement de 92 m² en zone 3, résidence principale, avec
// les options vol et bris de glace.
var prospect = Risque{Surface: 92, Zone: 3, ResidencePrincipale: true, Serrure3Points: true,
	Options: []contrat.Nature{contrat.Vol, contrat.BrisDeGlace}}

func etablir(t *testing.T, gs []Grille, effet, maintenant time.Time) Devis {
	t.Helper()
	d, err := Etablir("d", prospect, effet, gs, maintenant)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// La grille se choisit à deux dates : l'effet du contrat, et l'instant du
// devis.
func TestLaGrilleSeChoisitADeuxDates(t *testing.T) {
	gs := publiees()
	for _, c := range []struct {
		quoi              string
		effet, maintenant time.Time
	}{
		{"le 10/12/2026, effet au 01/01/2027", le(2027, 1, 1, 0), le(2026, 12, 10, 10)},
		{"le 20/12/2026, effet au 01/01/2027", le(2027, 1, 1, 0), le(2026, 12, 20, 10)},
		{"le 20/12/2026, effet au 28/12/2026", le(2026, 12, 28, 0), le(2026, 12, 20, 10)},
	} {
		d := etablir(t, gs, c.effet, c.maintenant)
		t.Logf("  devis du %s : %-26s %s", c.quoi[3:], d.GrilleRef, d.Prime)
	}
	d := etablir(t, gs, le(2027, 1, 1, 0), le(2026, 12, 20, 10))
	t.Log("le calcul du devis du 20/12, effet au 01/01/2027 :")
	for _, l := range d.Lignes {
		t.Logf("  %-12s %-38s %12s", l.Regle, l.Texte, l.Apres)
	}
	t.Logf("  valable jusqu'au %s", d.ExpireLe.Format("02/01/2006"))
}

// Une grille fausse se corrige par une nouvelle version ; le devis établi
// avec l'ancienne se refait à l'identique.
func TestUneCorrectionNeRefaitPasLePasse(t *testing.T) {
	gs := publiees()
	devis := etablir(t, gs, le(2027, 1, 1, 0), le(2026, 12, 20, 10))
	p := gs[1].Parametres
	p.Zones = map[int]int64{1: 100, 2: 115, 3: 135}
	v2, err := Corriger(gs, le(2027, 1, 1, 0), p, "zone 3 : 135 % et non 140 %", le(2027, 1, 5, 14))
	if err != nil {
		t.Fatal(err)
	}
	v2.ID = 3
	gs = append(gs, v2)
	t.Logf("le 05/01/2027, correction publiée : %s (%s)", v2.Ref(), v2.Motif)
	voisin := etablir(t, gs, le(2027, 2, 1, 0), le(2027, 1, 6, 10))
	t.Logf("  devis du voisin, le 06/01, même risque : %s, %s", voisin.GrilleRef, voisin.Prime)
	e, err := Expliquer(devis, gs[1], gs, le(2027, 1, 10, 9))
	if err != nil {
		t.Fatal(err)
	}
	t.Log("le 10/01, le prospect demande pourquoi son devis du 20/12 vaut plus :")
	t.Logf("  grille du devis            : %s", e.Devis.GrilleRef)
	t.Logf("  prime du devis             : %s", e.Devis.Prime)
	t.Logf("  refaite avec cette grille  : %s, à l'identique : %v", e.Refait, e.AIdentique)
	t.Logf("  grille d'aujourd'hui       : %s, %s", e.Aujourdhui, e.PrimeAujour)
	t.Logf("  devis encore valable       : %v (jusqu'au %s)", le(2027, 1, 10, 9).Before(devis.ExpireLe), devis.ExpireLe.Format("02/01/2006"))
	if !e.AIdentique || e.PrimeAujour == devis.Prime {
		t.Errorf("explication : %+v", e)
	}
}

// Ce que le devis refuse, et pourquoi.
func TestLesRefusDuDevis(t *testing.T) {
	gs := publiees()
	maintenant := le(2026, 12, 20, 10)
	for _, c := range []struct {
		quoi  string
		r     Risque
		effet time.Time
	}{
		{"résidence secondaire inondable, vol sans serrure", Risque{Surface: 60, Zone: 1, Inondable: true,
			Options: []contrat.Nature{contrat.Vol}}, le(2027, 1, 1, 0)},
		{"maison de 450 m², 4 sinistres en trois ans     ", Risque{Maison: true, Surface: 450, Zone: 2, SinistresTroisAns: 4,
			ResidencePrincipale: true}, le(2027, 1, 1, 0)},
		{"zone 4                                         ", Risque{Surface: 60, Zone: 4, ResidencePrincipale: true}, le(2027, 1, 1, 0)},
		{"effet au 01/12/2026, déjà passé                ", prospect, le(2026, 12, 1, 0)},
	} {
		_, err := Etablir("d", c.r, c.effet, gs, maintenant)
		if code, msg, ok := contrat.Refus(err); ok {
			t.Logf("  %s : refusé (%s) — %s", c.quoi, code, msg)
		} else {
			t.Logf("  %s : %v", c.quoi, err)
		}
		if err == nil {
			t.Errorf("%s : accepté", c.quoi)
		}
	}
	_, err := Etablir("d", prospect, le(2025, 12, 20, 0), gs, le(2025, 12, 1, 10))
	t.Logf("  le 01/12/2025, effet au 20/12/2025           : %v", err)
	if !errors.Is(err, ErrAucuneGrille) {
		t.Errorf("sans grille : %v", err)
	}
}

// Le calcul de Mme Petit (chapitre IV.5) donne le même résultat dans le
// service : la règle a été portée, pas réécrite.
func TestLaRegleDuChapitreIV5(t *testing.T) {
	petit := Risque{Maison: true, Surface: 180, Zone: 3, Inondable: true, SinistresTroisAns: 2,
		Options: []contrat.Nature{contrat.Vol, contrat.BrisDeGlace}}
	p, _ := publiees()[0].Calculer(petit)
	t.Logf("  Mme Petit, grille habitation 2026 : %s", p)
	if p != mustCentimes(83658) {
		t.Errorf("prime %s, 836,58 € attendus", p)
	}
}

func mustCentimes(c int64) valeur.Montant {
	m, _ := valeur.Centimes(c)
	return m
}
