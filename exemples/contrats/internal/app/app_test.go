package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/memory"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

var maintenant = time.Date(2026, 3, 12, 10, 42, 0, 0, time.UTC)

func horloge() time.Time { return maintenant }

func souscription(n contrat.Numero) app.Souscription {
	return app.Souscription{Numero: n, Assure: contrat.Assure{Nom: "Mme Martin", Courriel: "martin@example.com"},
		Bien:  contrat.Bien{Adresse: "12 rue des Lilas, Lyon", Valeur: valeur.Euros(300000)},
		Effet: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Garanties: apptest.Garanties()}
}

func TestSouscrire(t *testing.T) {
	store := memory.NewStore()
	s := app.NewContratService(store, horloge)
	c, err := s.Souscrire(context.Background(), souscription("H-1042"))
	if err != nil || c.Version() != 1 {
		t.Fatalf("%v %v", c, err)
	}
	// L'événement est dans l'outbox, enregistré avec le contrat.
	evs := store.Evenements()
	if len(evs) != 1 || evs[0].Type() != "contrat.souscrit.v2" || evs[0].Concerne() != "H-1042" {
		t.Errorf("outbox : %+v", evs)
	}
	if _, err := s.Souscrire(context.Background(), souscription("H-1042")); !errors.Is(err, app.ErrDejaExistant) {
		t.Errorf("en double : %v", err)
	}
}

// Une demande refusée n'écrit rien, ni contrat ni événement.
func TestSouscriptionRefusee(t *testing.T) {
	store := memory.NewStore()
	s := app.NewContratService(store, horloge)
	cmd := souscription("H-1042")
	cmd.Garanties = cmd.Garanties[:2] // sans catastrophe naturelle
	if _, err := s.Souscrire(context.Background(), cmd); !errors.Is(err, contrat.ErrCatNatObligatoire) {
		t.Errorf("err = %v", err)
	}
	if len(store.Evenements()) != 0 {
		t.Error("un événement a été enregistré pour une souscription refusée")
	}
}

func TestModifier(t *testing.T) {
	store := memory.NewStore()
	s := app.NewContratService(store, horloge)
	ctx := context.Background()
	if _, err := s.Souscrire(ctx, souscription("H-1042")); err != nil {
		t.Fatal(err)
	}
	c, err := s.Modifier(ctx, "H-1042", nil, app.ModifierPlafond(contrat.DegatDesEaux, valeur.Euros(5000)))
	if err != nil || c.Version() != 2 {
		t.Fatalf("%v %v", c, err)
	}
	// Fondée sur la version 1, la demande suivante est refusée.
	un := 1
	if _, err := s.Modifier(ctx, "H-1042", &un, app.RetirerGarantie(contrat.Vol)); !errors.Is(err, app.ErrVersionPerimee) {
		t.Errorf("version périmée : %v", err)
	}
	// Une règle enfreinte : rien n'est écrit.
	if _, err := s.Modifier(ctx, "H-1042", nil, app.RetirerGarantie(contrat.CatastropheNaturelle)); !errors.Is(err, contrat.ErrRegle) {
		t.Errorf("règle : %v", err)
	}
	if _, err := s.Modifier(ctx, "H-9999", nil, app.RetirerGarantie(contrat.Vol)); !errors.Is(err, app.ErrIntrouvable) {
		t.Errorf("absent : %v", err)
	}
	if evs := store.Evenements(); len(evs) != 2 || evs[1].Type() != "contrat.plafond-modifie.v1" {
		t.Errorf("outbox : %+v", evs)
	}
}

func TestLister(t *testing.T) {
	s := app.NewContratService(memory.NewStore(), horloge)
	for _, n := range []contrat.Numero{"H-1001", "H-1002", "H-1003", "H-1004", "H-1005"} {
		if _, err := s.Souscrire(context.Background(), souscription(n)); err != nil {
			t.Fatal(err)
		}
	}
	p1, err := s.Lister(context.Background(), app.Filtre{Limite: 2})
	if err != nil || len(p1.Contrats) != 2 || p1.Suivant != "H-1002" {
		t.Fatalf("%+v %v", p1, err)
	}
	p2, _ := s.Lister(context.Background(), app.Filtre{Limite: 2, Apres: p1.Suivant})
	p3, _ := s.Lister(context.Background(), app.Filtre{Limite: 2, Apres: p2.Suivant})
	if len(p2.Contrats) != 2 || len(p3.Contrats) != 1 || p3.Suivant != "" {
		t.Errorf("pages : %d %d, dernier curseur %q", len(p2.Contrats), len(p3.Contrats), p3.Suivant)
	}
	if p, _ := s.Lister(context.Background(), app.Filtre{Limite: 1000}); len(p.Contrats) != 5 {
		t.Errorf("limite plafonnée : %d", len(p.Contrats))
	}
}

// Un événement livré deux fois ne produit qu'un courrier.
func TestCourrierIdempotent(t *testing.T) {
	store := memory.NewStore()
	contrats := app.NewContratService(store, horloge)
	if _, err := contrats.Souscrire(context.Background(), souscription("H-1042")); err != nil {
		t.Fatal(err)
	}
	if _, err := contrats.Modifier(context.Background(), "H-1042", nil, app.ModifierPlafond(contrat.Incendie, valeur.Euros(200000))); err != nil {
		t.Fatal(err)
	}
	courriers := app.NewCourrierService(store, horloge, func() string { return "0193f2a4-7c1e-7b55-9a40-2f1d5e8c6b01" })
	for i, e := range store.Evenements() {
		for j, attendu := range []bool{true, false} {
			cree, err := courriers.Handle(context.Background(), e.Type(), e)
			if err != nil || cree != attendu {
				t.Errorf("événement %d, livraison %d : créé %v, err %v", i, j+1, cree, err)
			}
		}
	}
	var n int
	_ = store.Do(context.Background(), func(ctx context.Context, r app.Repositories) error {
		cs, err := r.Courriers.ListerParContrat(ctx, "H-1042")
		n = len(cs)
		if n > 1 && cs[1].Destinataire != "martin@example.com" {
			t.Errorf("destinataire : %q", cs[1].Destinataire)
		}
		return err
	})
	if n != 2 {
		t.Errorf("%d courriers, attendu 2", n)
	}
}
