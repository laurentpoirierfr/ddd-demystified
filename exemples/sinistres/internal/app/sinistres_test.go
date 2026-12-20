package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/memory"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// horloge est une horloge de test, qu'on avance à la main.
type horloge struct{ t time.Time }

func (h *horloge) now() time.Time          { return h.t }
func (h *horloge) avancer(d time.Duration) { h.t = h.t.Add(d) }

func saga(t *testing.T) (*memory.Store, *app.CouvertureService, *app.SinistreService, *horloge) {
	t.Helper()
	store, h := memory.NewStore(), &horloge{time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC)}
	sinistres := app.NewSinistreService(store, h.now)
	couvertures := app.NewCouvertureService(store, sinistres.PolitiqueResiliation())
	if _, err := couvertures.Handle(context.Background(), "m0", apptest.Ouvert("H-1042")); err != nil {
		t.Fatal(err)
	}
	return store, couvertures, sinistres, h
}

func declarerDegat(t *testing.T, s *app.SinistreService) *sinistre.Sinistre {
	t.Helper()
	sin, err := s.Declarer(context.Background(), app.NouvelleDeclaration{Contrat: "H-1042", Nature: "degat-des-eaux",
		Survenu: time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), IBAN: "FR76 3000 6000 0112 3456 7890 189"})
	if err != nil {
		t.Fatal(err)
	}
	return sin
}

func TestSagaReglee(t *testing.T) {
	store, _, s, _ := saga(t)
	ctx := context.Background()
	sin := declarerDegat(t, s)
	if _, err := s.Expertiser(ctx, sin.Numero(), valeur.Euros(1000)); err != nil {
		t.Fatal(err)
	}
	cmds := store.Commandes()
	if len(cmds) != 1 || cmds[0].Demande() != "S-000001/R1" {
		t.Fatal(cmds)
	}
	rep := sinistre.ReglementEffectue{DemandeID: "S-000001/R1", Le: time.Now()}
	if ok, err := s.HandleReponse(ctx, "r1", rep); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, err := s.HandleReponse(ctx, "r1", rep); err != nil || ok {
		t.Fatal("doublon appliqué", ok, err)
	}
	if sin, _ = s.Lire(ctx, sin.Numero()); sin.Etat() != sinistre.Regle {
		t.Fatal(sin.Etat())
	}
}

func TestResiliationRetroactive(t *testing.T) {
	store, couvertures, s, _ := saga(t)
	ctx := context.Background()
	sin := declarerDegat(t, s)
	_, _ = s.Expertiser(ctx, sin.Numero(), valeur.Euros(1000))
	_, err := couvertures.Handle(ctx, "m1", couverture.ContratClos{Numero: "H-1042", Fin: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), Le: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if sin, _ = s.Lire(ctx, sin.Numero()); sin.Etat() != sinistre.AnnulationDemandee {
		t.Fatal(sin.Etat())
	}
	if cmds := store.Commandes(); len(cmds) != 2 || cmds[1].Nom() != "annuler" {
		t.Fatal(cmds)
	}
}

func TestEchoir(t *testing.T) {
	_, _, s, h := saga(t)
	ctx := context.Background()
	sin := declarerDegat(t, s)
	if n, err := s.Echoir(ctx); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	h.avancer(25 * 24 * time.Hour)
	if n, err := s.Echoir(ctx); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if sin, _ = s.Lire(ctx, sin.Numero()); !sin.Escalade() {
		t.Fatal("escalade attendue")
	}
	if n, _ := s.Echoir(ctx); n != 0 {
		t.Fatal("échéances traitées deux fois")
	}
}
