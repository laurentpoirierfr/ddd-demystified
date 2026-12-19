package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/memory"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

var mars = time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)

func TestHandleEtVerifier(t *testing.T) {
	s := app.NewCouvertureService(memory.NewStore())
	ctx := context.Background()
	for i, f := range []couverture.Fait{
		apptest.Ouvert("H-1042"),
		couverture.PlafondChange{Numero: "H-1042", Nature: "degat-des-eaux", Plafond: valeur.Euros(5000), Le: mars},
	} {
		if ok, err := s.Handle(ctx, string(rune('a'+i)), f); err != nil || !ok {
			t.Fatalf("%d : %v %v", i, ok, err)
		}
	}
	if g, err := s.Verifier(ctx, "H-1042", "degat-des-eaux", mars); err != nil || g.Plafond != valeur.Euros(5000) {
		t.Errorf("%v %v", g, err)
	}
	if _, err := s.Verifier(ctx, "H-1042", "vol", mars); !errors.Is(err, couverture.ErrNonCouverte) {
		t.Errorf("vol : %v", err)
	}
	if _, err := s.Verifier(ctx, "H-9999", "vol", mars); !errors.Is(err, app.ErrIntrouvable) {
		t.Errorf("inconnu : %v", err)
	}
}

// Livré deux fois, un message n'est appliqué qu'une fois : l'historique des
// changements n'a pas de doublon.
func TestHandleIdempotent(t *testing.T) {
	s := app.NewCouvertureService(memory.NewStore())
	ctx := context.Background()
	f := couverture.PlafondChange{Numero: "H-1042", Nature: "degat-des-eaux", Plafond: valeur.Euros(5000), Le: mars}
	_, _ = s.Handle(ctx, "m1", apptest.Ouvert("H-1042"))
	for i, attendu := range []bool{true, false} {
		if ok, err := s.Handle(ctx, "m2", f); err != nil || ok != attendu {
			t.Errorf("livraison %d : %v %v", i+1, ok, err)
		}
	}
	// Republié sous un autre identifiant, la souscription ne recrée rien.
	if ok, err := s.Handle(ctx, "m3", apptest.Ouvert("H-1042")); err != nil || ok {
		t.Errorf("souscription republiée : %v %v", ok, err)
	}
	c, _ := s.Lire(ctx, "H-1042")
	if n := len(c.Changements()); n != 2 {
		t.Errorf("%d changements, attendu 2", n)
	}
}

// Un fait sur un contrat inconnu (arrivé avant la souscription) échoue, et
// n'est pas marqué traité : relivré plus tard, il passera.
func TestFaitAvantSouscription(t *testing.T) {
	s := app.NewCouvertureService(memory.NewStore())
	ctx := context.Background()
	f := couverture.PlafondChange{Numero: "H-1042", Nature: "degat-des-eaux", Plafond: valeur.Euros(5000), Le: mars}
	if _, err := s.Handle(ctx, "m2", f); !errors.Is(err, app.ErrIntrouvable) {
		t.Fatalf("err = %v", err)
	}
	_, _ = s.Handle(ctx, "m1", apptest.Ouvert("H-1042"))
	if ok, err := s.Handle(ctx, "m2", f); err != nil || !ok {
		t.Errorf("relivré : %v %v", ok, err)
	}
}
