// Package apptest contient les tests de contrat des ports : toute
// implémentation de l'unité de travail (mémoire, PostgreSQL) doit les passer.
package apptest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// NewUnitOfWork crée une unité de travail sur une base vide.
type NewUnitOfWork func(t *testing.T) app.UnitOfWork

var t0 = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

// Garanties est un jeu de garanties valide, pour les tests.
func Garanties() []contrat.Garantie {
	f := valeur.FranchiseFixe(valeur.Euros(300))
	p, _ := valeur.FranchiseProportionnelle(10, valeur.Euros(380), valeur.Euros(1500))
	return []contrat.Garantie{
		{Nature: contrat.Incendie, Franchise: f, Plafond: valeur.Euros(140000)},
		{Nature: contrat.DegatDesEaux, Franchise: f, Plafond: valeur.Euros(2000), Vetuste: 20},
		{Nature: contrat.CatastropheNaturelle, Franchise: p, Plafond: valeur.Euros(140000)},
	}
}

// Souscrire crée un contrat valide, non enregistré.
func Souscrire(t *testing.T, n contrat.Numero, courriel string) *contrat.Contrat {
	t.Helper()
	c, err := contrat.Souscrire(n, contrat.Assure{Nom: "Mme Martin", Courriel: courriel},
		contrat.Bien{Adresse: "12 rue des Lilas, Lyon", Valeur: valeur.Euros(300000)}, t0, Garanties(), t0)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func do(t *testing.T, uow app.UnitOfWork, f func(context.Context, app.Repositories) error) {
	t.Helper()
	if err := uow.Do(context.Background(), f); err != nil {
		t.Fatal(err)
	}
}

func lire(t *testing.T, uow app.UnitOfWork, n contrat.Numero) *contrat.Contrat {
	t.Helper()
	var c *contrat.Contrat
	do(t, uow, func(ctx context.Context, r app.Repositories) error {
		var err error
		c, err = r.Contrats.Lire(ctx, n)
		return err
	})
	return c
}

// Run lance tous les tests de contrat.
func Run(t *testing.T, newUoW NewUnitOfWork) {
	t.Run("CreerEtLire", func(t *testing.T) {
		uow := newUoW(t)
		c := Souscrire(t, "H-1042", "martin@example.com")
		do(t, uow, func(ctx context.Context, r app.Repositories) error { return r.Contrats.Creer(ctx, c) })
		got := lire(t, uow, "H-1042").Etat()
		want := c.Etat()
		if got.Numero != want.Numero || got.Assure != want.Assure || got.Bien != want.Bien ||
			got.Periode != want.Periode || got.Version != 1 || !got.SouscritLe.Equal(want.SouscritLe) ||
			!slices.Equal(got.Garanties, want.Garanties) {
			t.Errorf("lu %+v, écrit %+v", got, want)
		}
	})

	t.Run("LireAbsent", func(t *testing.T) {
		err := newUoW(t).Do(context.Background(), func(ctx context.Context, r app.Repositories) error {
			_, err := r.Contrats.Lire(ctx, "H-9999")
			return err
		})
		if !errors.Is(err, app.ErrIntrouvable) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("CreerEnDouble", func(t *testing.T) {
		uow := newUoW(t)
		c := Souscrire(t, "H-1042", "martin@example.com")
		do(t, uow, func(ctx context.Context, r app.Repositories) error { return r.Contrats.Creer(ctx, c) })
		err := uow.Do(context.Background(), func(ctx context.Context, r app.Repositories) error { return r.Contrats.Creer(ctx, c) })
		if !errors.Is(err, app.ErrDejaExistant) {
			t.Errorf("err = %v", err)
		}
	})

	// Une erreur dans la transaction annule tout ce qu'elle a écrit.
	t.Run("Annulation", func(t *testing.T) {
		uow := newUoW(t)
		c := Souscrire(t, "H-1042", "martin@example.com")
		boom := errors.New("boom")
		err := uow.Do(context.Background(), func(ctx context.Context, r app.Repositories) error {
			if err := r.Contrats.Creer(ctx, c); err != nil {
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
			if _, err := r.Contrats.Lire(ctx, "H-1042"); !errors.Is(err, app.ErrIntrouvable) {
				t.Errorf("contrat gardé après annulation : %v", err)
			}
			if premier, err := r.Inbox.MarkProcessed(ctx, "c", "m1"); err != nil || !premier {
				t.Errorf("boîte de réception gardée après annulation : %v %v", premier, err)
			}
			return nil
		})
	})

	// Le verrou optimiste : un enregistrement fondé sur une version périmée
	// est refusé, et les garanties suivent le contrat.
	t.Run("VerrouOptimiste", func(t *testing.T) {
		uow := newUoW(t)
		do(t, uow, func(ctx context.Context, r app.Repositories) error {
			return r.Contrats.Creer(ctx, Souscrire(t, "H-1042", "martin@example.com"))
		})
		a, b := lire(t, uow, "H-1042"), lire(t, uow, "H-1042")
		if err := a.ModifierPlafond(contrat.DegatDesEaux, valeur.Euros(5000), t0); err != nil {
			t.Fatal(err)
		}
		if err := b.RetirerGarantie(contrat.DegatDesEaux, t0); err != nil {
			t.Fatal(err)
		}
		do(t, uow, func(ctx context.Context, r app.Repositories) error { return r.Contrats.Enregistrer(ctx, a) })
		err := uow.Do(context.Background(), func(ctx context.Context, r app.Repositories) error { return r.Contrats.Enregistrer(ctx, b) })
		if !errors.Is(err, app.ErrConflit) {
			t.Errorf("err = %v", err)
		}
		got := lire(t, uow, "H-1042")
		if got.Version() != 2 || len(got.Garanties()) != 3 || got.Garanties()[1].Plafond != valeur.Euros(5000) {
			t.Errorf("%+v", got.Etat())
		}
	})

	t.Run("EnregistrerAbsent", func(t *testing.T) {
		c := Souscrire(t, "H-1042", "martin@example.com")
		err := newUoW(t).Do(context.Background(), func(ctx context.Context, r app.Repositories) error { return r.Contrats.Enregistrer(ctx, c) })
		if !errors.Is(err, app.ErrIntrouvable) {
			t.Errorf("err = %v", err)
		}
	})

	// La liste : par numéro croissant, filtre par courriel, curseur, limite.
	t.Run("Lister", func(t *testing.T) {
		uow := newUoW(t)
		nums := []contrat.Numero{"H-1001", "H-1002", "H-1003", "H-1004", "H-1005"}
		for i, n := range nums {
			courriel := "martin@example.com"
			if i%2 == 1 {
				courriel = "bernard@example.com"
			}
			c := Souscrire(t, n, courriel)
			do(t, uow, func(ctx context.Context, r app.Repositories) error { return r.Contrats.Creer(ctx, c) })
		}
		lister := func(f app.Filtre) []contrat.Numero {
			var res []contrat.Numero
			do(t, uow, func(ctx context.Context, r app.Repositories) error {
				cs, err := r.Contrats.Lister(ctx, f)
				for _, c := range cs {
					res = append(res, c.Numero())
				}
				return err
			})
			return res
		}
		if got := lister(app.Filtre{Limite: 10}); !slices.Equal(got, nums) {
			t.Errorf("tous : %v", got)
		}
		if got := lister(app.Filtre{Limite: 2}); !slices.Equal(got, nums[:2]) {
			t.Errorf("limite : %v", got)
		}
		if got := lister(app.Filtre{Limite: 10, Apres: "H-1002"}); !slices.Equal(got, nums[2:]) {
			t.Errorf("après : %v", got)
		}
		if got := lister(app.Filtre{Limite: 10, Courriel: "bernard@example.com"}); !slices.Equal(got, []contrat.Numero{"H-1002", "H-1004"}) {
			t.Errorf("courriel : %v", got)
		}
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
		if !marquer("courriers", "m1") || marquer("courriers", "m1") || !marquer("audit", "m1") {
			t.Error("un message est traité une fois par consommateur")
		}
	})

	t.Run("Courriers", func(t *testing.T) {
		uow := newUoW(t)
		do(t, uow, func(ctx context.Context, r app.Repositories) error {
			return r.Courriers.Creer(ctx, app.Courrier{ID: "0193f2a4-7c1e-7b55-9a40-2f1d5e8c6b01", Contrat: "H-1042",
				Sorte: "contrat.souscrit.v1", Destinataire: "martin@example.com", CreeLe: t0})
		})
		do(t, uow, func(ctx context.Context, r app.Repositories) error {
			cs, err := r.Courriers.ListerParContrat(ctx, "H-1042")
			if err == nil && (len(cs) != 1 || cs[0].Sorte != "contrat.souscrit.v1" || cs[0].Destinataire != "martin@example.com") {
				t.Errorf("%+v", cs)
			}
			return err
		})
	})
}
