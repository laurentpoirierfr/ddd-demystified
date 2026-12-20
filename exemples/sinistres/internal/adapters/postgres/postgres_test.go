package postgres_test

import (
	"context"
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m) }

func newUnitOfWork(t *testing.T) *postgres.UnitOfWork {
	t.Helper()
	pool, err := postgres.Connect(context.Background(), testenv.PostgresURL(t), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return postgres.NewUnitOfWork(pool, postgres.Sorties{})
}

// La même suite de contrat que l'adaptateur en mémoire.
func TestContract(t *testing.T) {
	apptest.Run(t, func(t *testing.T) app.UnitOfWork { return newUnitOfWork(t) })
}

// Relancer les migrations ne change rien.
func TestMigrateIdempotent(t *testing.T) {
	v, err := postgres.Migrate(testenv.PostgresURL(t))
	if err != nil || v != 3 {
		t.Errorf("version %d, err %v", v, err)
	}
}
