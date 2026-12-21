package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m) }

func newUnitOfWork(t *testing.T, outbox postgres.OutboxFactory) *postgres.UnitOfWork {
	t.Helper()
	pool, err := postgres.Connect(context.Background(), testenv.PostgresURL(t), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return postgres.NewUnitOfWork(pool, outbox)
}

// La même suite de contrat que l'adaptateur en mémoire.
func TestContract(t *testing.T) {
	apptest.Run(t, func(t *testing.T) app.UnitOfWork { return newUnitOfWork(t, nil) })
}

// Relancer les migrations ne change rien.
func TestMigrateIdempotent(t *testing.T) {
	v, err := postgres.Migrate(testenv.PostgresURL(t))
	if err != nil || v != 3 {
		t.Errorf("version %d, err %v", v, err)
	}
}

// Sans outbox configurée, publier un événement est une erreur, et toute la
// transaction est annulée : le contrat n'est pas enregistré non plus.
func TestNoOutbox(t *testing.T) {
	s := app.NewContratService(newUnitOfWork(t, nil), time.Now)
	c := apptest.Souscrire(t, "H-1042", "martin@example.com").Etat()
	_, err := s.Souscrire(context.Background(), app.Souscription{
		Numero: c.Numero, Assure: c.Assure, Bien: c.Bien, Effet: c.Periode.Debut(), Garanties: c.Garanties,
	})
	if err == nil || !strings.Contains(err.Error(), "no outbox") {
		t.Fatalf("err = %v", err)
	}
	if page, err := s.Lister(context.Background(), app.Filtre{}); err != nil || len(page.Contrats) != 0 {
		t.Errorf("contrat gardé après annulation : %d, %v", len(page.Contrats), err)
	}
}
