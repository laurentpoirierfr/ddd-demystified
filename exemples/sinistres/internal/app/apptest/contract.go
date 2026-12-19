// Package apptest contient les tests de contrat des ports : toute
// implémentation de l'unité de travail (mémoire, PostgreSQL) doit les passer.
package apptest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// NewUnitOfWork crée une unité de travail sur une base vide.
type NewUnitOfWork func(t *testing.T) app.UnitOfWork

var t0 = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

// Ouvert est le fait de souscription d'un contrat, pour les tests.
func Ouvert(numero string) couverture.ContratOuvert {
	p, _ := valeur.FranchiseProportionnelle(10, valeur.Euros(380), valeur.Euros(1500))
	f := valeur.FranchiseFixe(valeur.Euros(300))
	return couverture.ContratOuvert{Numero: numero, Courriel: "martin@example.com", Adresse: "12 rue des Lilas, Lyon",
		Effet: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Le: t0, Garanties: []couverture.Garantie{
			{Nature: "incendie", Franchise: f, Plafond: valeur.Euros(140000)},
			{Nature: "degat-des-eaux", Franchise: f, Plafond: valeur.Euros(2000)},
			{Nature: "catastrophe-naturelle", Franchise: p, Plafond: valeur.Euros(140000)},
		}}
}

func do(t *testing.T, uow app.UnitOfWork, f func(context.Context, app.Repositories) error) {
	t.Helper()
	if err := uow.Do(context.Background(), f); err != nil {
		t.Fatal(err)
	}
}

func lire(t *testing.T, uow app.UnitOfWork, n string) *couverture.Couverture {
	t.Helper()
	var c *couverture.Couverture
	do(t, uow, func(ctx context.Context, r app.Repositories) error {
		var err error
		c, err = r.Couvertures.Lire(ctx, n)
		return err
	})
	return c
}

// Run lance tous les tests de contrat.
func Run(t *testing.T, newUoW NewUnitOfWork) {
	t.Run("CreerEtLire", func(t *testing.T) {
		uow := newUoW(t)
		c := couverture.Ouvrir(Ouvert("H-1042"))
		do(t, uow, func(ctx context.Context, r app.Repositories) error { return r.Couvertures.Creer(ctx, c) })
		got, want := lire(t, uow, "H-1042").Etat(), c.Etat()
		if got.Contrat != want.Contrat || got.Courriel != want.Courriel || got.Adresse != want.Adresse ||
			got.Periode != want.Periode || got.Version != 1 || !slices.Equal(got.Garanties, want.Garanties) ||
			len(got.Changements) != 1 || !got.Changements[0].Le.Equal(t0) || got.Changements[0].Quoi != "souscription" {
			t.Errorf("lu %+v, écrit %+v", got, want)
		}
	})

	t.Run("LireAbsent", func(t *testing.T) {
		err := newUoW(t).Do(context.Background(), func(ctx context.Context, r app.Repositories) error {
			_, err := r.Couvertures.Lire(ctx, "H-9999")
			return err
		})
		if !errors.Is(err, app.ErrIntrouvable) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("CreerEnDouble", func(t *testing.T) {
		uow := newUoW(t)
		c := couverture.Ouvrir(Ouvert("H-1042"))
		do(t, uow, func(ctx context.Context, r app.Repositories) error { return r.Couvertures.Creer(ctx, c) })
		err := uow.Do(context.Background(), func(ctx context.Context, r app.Repositories) error { return r.Couvertures.Creer(ctx, c) })
		if !errors.Is(err, app.ErrDejaExistant) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("VerrouOptimiste", func(t *testing.T) {
		uow := newUoW(t)
		do(t, uow, func(ctx context.Context, r app.Repositories) error {
			return r.Couvertures.Creer(ctx, couverture.Ouvrir(Ouvert("H-1042")))
		})
		a, b := lire(t, uow, "H-1042"), lire(t, uow, "H-1042")
		_ = a.Appliquer(couverture.PlafondChange{Numero: "H-1042", Nature: "degat-des-eaux", Plafond: valeur.Euros(5000), Le: t0})
		_ = b.Appliquer(couverture.BienDeplace{Numero: "H-1042", Adresse: "Bordeaux", Le: t0})
		do(t, uow, func(ctx context.Context, r app.Repositories) error { return r.Couvertures.Enregistrer(ctx, a) })
		err := uow.Do(context.Background(), func(ctx context.Context, r app.Repositories) error { return r.Couvertures.Enregistrer(ctx, b) })
		if !errors.Is(err, app.ErrConflit) {
			t.Errorf("err = %v", err)
		}
		if got := lire(t, uow, "H-1042"); got.Version() != 2 || got.Adresse() != "12 rue des Lilas, Lyon" {
			t.Errorf("%+v", got.Etat())
		}
	})

	t.Run("Annulation", func(t *testing.T) {
		uow := newUoW(t)
		boom := errors.New("boom")
		err := uow.Do(context.Background(), func(ctx context.Context, r app.Repositories) error {
			if err := r.Couvertures.Creer(ctx, couverture.Ouvrir(Ouvert("H-1042"))); err != nil {
				return err
			}
			if _, err := r.Inbox.MarkProcessed(ctx, "c", "m1"); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
		do(t, uow, func(ctx context.Context, r app.Repositories) error {
			if _, err := r.Couvertures.Lire(ctx, "H-1042"); !errors.Is(err, app.ErrIntrouvable) {
				t.Errorf("couverture gardée après annulation : %v", err)
			}
			if premier, err := r.Inbox.MarkProcessed(ctx, "c", "m1"); err != nil || !premier {
				t.Errorf("boîte de réception gardée après annulation : %v %v", premier, err)
			}
			return nil
		})
	})

	t.Run("Inbox", func(t *testing.T) {
		uow := newUoW(t)
		marquer := func(consumer, id string) bool {
			var premier bool
			do(t, uow, func(ctx context.Context, r app.Repositories) error {
				var err error
				premier, err = r.Inbox.MarkProcessed(ctx, consumer, id)
				return err
			})
			return premier
		}
		if !marquer("couvertures", "m1") || marquer("couvertures", "m1") || !marquer("audit", "m1") {
			t.Error("un message est traité une fois par consommateur")
		}
	})
}
