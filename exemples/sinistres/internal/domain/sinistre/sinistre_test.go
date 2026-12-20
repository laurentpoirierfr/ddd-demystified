package sinistre_test

import (
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

var (
	t0      = time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC)
	survenu = time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)
)

func iban(t *testing.T, s string) valeur.IBAN {
	t.Helper()
	i, err := valeur.LireIBAN(s)
	if err != nil {
		t.Fatal(err)
	}
	return i
}

// couvertureH1042 : dégât des eaux, franchise fixe 300 €, plafond 2 000 €.
func couvertureH1042() *couverture.Couverture {
	return couverture.Ouvrir(couverture.ContratOuvert{Numero: "H-1042", Effet: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Garanties: []couverture.Garantie{{Nature: "degat-des-eaux", Franchise: valeur.FranchiseFixe(valeur.Euros(300)), Plafond: valeur.Euros(2000)}}})
}

func declarer(t *testing.T, nature couverture.Nature) *sinistre.Sinistre {
	t.Helper()
	s, err := sinistre.Declarer(sinistre.Declaration{Numero: "S-000001", Contrat: "H-1042", Nature: nature, Survenu: survenu,
		IBAN: iban(t, "FR76 3000 6000 0112 3456 7890 189")}, couvertureH1042(), t0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestIBAN(t *testing.T) {
	if _, err := valeur.LireIBAN("fr76 3000 6000 0112 3456 7890 189"); err != nil {
		t.Fatal(err)
	}
	for _, faux := range []string{"FR76 3000 6000 0112 3456 7890 198", "FR76", "7630 0060 0011 2345 6789 0189"} {
		if _, err := valeur.LireIBAN(faux); !errors.Is(err, valeur.ErrIBANInvalide) {
			t.Errorf("%s : %v", faux, err)
		}
	}
	if got := iban(t, "FR7630006000011234567890189").Masque(); got != "FR76 **** **** 0189" {
		t.Error(got)
	}
}

func TestDeclarationNonCouverteRefusee(t *testing.T) {
	s := declarer(t, "vol")
	if s.Etat() != sinistre.Refuse {
		t.Fatal(s.Etat())
	}
	if c, e, _ := s.Effets(); len(c) != 0 || len(e) != 0 {
		t.Fatal(c, e)
	}
}

func TestSagaJusquAuReglement(t *testing.T) {
	s := declarer(t, "degat-des-eaux")
	_, ech, _ := s.Effets()
	if s.Etat() != sinistre.EnExpertise || len(ech) != 2 || ech[0].Le != t0.Add(sinistre.DelaiRelanceExpert) {
		t.Fatal(s.Etat(), ech)
	}
	if err := s.EnregistrerExpertise(valeur.Euros(3450), t0); err != nil {
		t.Fatal(err)
	}
	cmds, ech, _ := s.Effets()
	regler, ok := cmds[0].(sinistre.ReglerIndemnite)
	if !ok || regler.DemandeID != "S-000001/R1" || regler.Montant != valeur.Euros(2000) || len(ech) != 1 {
		t.Fatal(cmds, ech)
	}
	if s.Recevoir(sinistre.ReglementEffectue{DemandeID: "S-000001/R0"}, t0) {
		t.Fatal("réponse périmée appliquée")
	}
	if !s.Recevoir(sinistre.ReglementEffectue{DemandeID: "S-000001/R1", Le: t0}, t0) || s.Etat() != sinistre.Regle {
		t.Fatal(s.Etat())
	}
	if s.Recevoir(sinistre.ReglementEffectue{DemandeID: "S-000001/R1", Le: t0}, t0) {
		t.Fatal("doublon appliqué")
	}
}

func TestRejetPuisRectification(t *testing.T) {
	s := declarer(t, "degat-des-eaux")
	_ = s.EnregistrerExpertise(valeur.Euros(1000), t0)
	s.Effets()
	s.Recevoir(sinistre.ReglementRejete{DemandeID: "S-000001/R1", Motif: "compte clos"}, t0)
	if s.Etat() != sinistre.CoordonneesARectifier {
		t.Fatal(s.Etat())
	}
	if err := s.RectifierCoordonnees(iban(t, "FR7630004000031234567890143"), t0); err != nil {
		t.Fatal(err)
	}
	cmds, _, _ := s.Effets()
	if r := cmds[0].(sinistre.ReglerIndemnite); r.DemandeID != "S-000001/R2" || r.Montant != valeur.Euros(700) {
		t.Fatal(r)
	}
	if err := s.RectifierCoordonnees(iban(t, "FR7630004000031234567890143"), t0); !errors.Is(err, sinistre.ErrEtat) {
		t.Fatal(err)
	}
}

func TestCompensations(t *testing.T) {
	avant, apres := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	s := declarer(t, "degat-des-eaux")
	if s.ContratClos(apres, t0) {
		t.Fatal("résiliation postérieure au sinistre : rien à compenser")
	}
	if !s.ContratClos(avant, t0) || s.Etat() != sinistre.Refuse {
		t.Fatal(s.Etat())
	}

	s = declarer(t, "degat-des-eaux")
	_ = s.EnregistrerExpertise(valeur.Euros(1000), t0)
	s.Effets()
	s.ContratClos(avant, t0)
	cmds, _, _ := s.Effets()
	if _, ok := cmds[0].(sinistre.AnnulerReglement); !ok || s.Etat() != sinistre.AnnulationDemandee {
		t.Fatal(cmds, s.Etat())
	}
	s.Recevoir(sinistre.ReglementEffectue{DemandeID: "S-000001/R1", Le: t0}, t0)
	cmds, _, _ = s.Effets()
	if _, ok := cmds[0].(sinistre.RecouvrerIndemnite); !ok || s.Etat() != sinistre.ARecouvrer {
		t.Fatal(cmds, s.Etat())
	}
}

func TestEcheances(t *testing.T) {
	s := declarer(t, "degat-des-eaux")
	_, ech, _ := s.Effets()
	if !s.Echoir(ech[0], ech[0].Le) || !s.Echoir(ech[1], ech[1].Le) || !s.Escalade() {
		t.Fatal("relance puis escalade attendues")
	}
	if s.Echoir(ech[1], ech[1].Le) {
		t.Fatal("escalade appliquée deux fois")
	}

	s = declarer(t, "degat-des-eaux")
	_, ech, _ = s.Effets()
	_ = s.EnregistrerExpertise(valeur.Euros(1000), t0)
	if s.Echoir(ech[0], ech[0].Le) || s.Echoir(ech[1], ech[1].Le) {
		t.Fatal("échéances périmées appliquées")
	}
	_, relance, _ := s.Effets()
	for i := range sinistre.RelancesReglementMax {
		if !s.Echoir(relance[0], relance[0].Le) {
			t.Fatal("relance", i)
		}
		cmds, suivante, _ := s.Effets()
		if cmds[0].Demande() != "S-000001/R1" {
			t.Fatal("la relance renvoie la même demande", cmds)
		}
		relance = suivante
	}
	if !s.Echoir(relance[0], relance[0].Le) || !s.Escalade() {
		t.Fatal("escalade après les relances")
	}
}

// Chaque changement publie un événement qui porte l'état nouveau, numéroté
// dans la vie du dossier.
func TestEvenements(t *testing.T) {
	type vu struct {
		t   sinistre.TypeEvenement
		seq int
		e   sinistre.Etat
	}
	lire := func(s *sinistre.Sinistre) []vu {
		_, _, evts := s.Effets()
		var out []vu
		for _, e := range evts {
			out = append(out, vu{e.Type, e.Sequence, e.Dossier.Etat})
		}
		return out
	}
	egal := func(got, want []vu) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%v, attendu %v", got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%v, attendu %v", got, want)
			}
		}
	}

	refuse := declarer(t, "vol")
	egal(lire(refuse), []vu{{sinistre.EvtDeclare, 1, sinistre.Refuse}, {sinistre.EvtRefuse, 2, sinistre.Refuse}})

	s := declarer(t, "degat-des-eaux")
	egal(lire(s), []vu{{sinistre.EvtDeclare, 1, sinistre.EnExpertise}})
	if err := s.EnregistrerExpertise(valeur.Euros(3450), t0); err != nil {
		t.Fatal(err)
	}
	egal(lire(s), []vu{{sinistre.EvtExpertise, 2, sinistre.EnExpertise}, {sinistre.EvtReglementDemande, 3, sinistre.ReglementDemande}})
	s.Recevoir(sinistre.ReglementEffectue{DemandeID: "S-000001/R1", Le: t0}, t0)
	evts := lire(s)
	egal(evts, []vu{{sinistre.EvtRegle, 4, sinistre.Regle}})

	petit := declarer(t, "degat-des-eaux")
	lire(petit)
	if err := petit.EnregistrerExpertise(valeur.Euros(200), t0); err != nil {
		t.Fatal(err)
	}
	egal(lire(petit), []vu{{sinistre.EvtExpertise, 2, sinistre.SansIndemnite}})
}
