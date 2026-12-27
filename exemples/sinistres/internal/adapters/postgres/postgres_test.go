package postgres_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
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

// Les scénarios du service, sur PostgreSQL, avec les vraies outbox.
func TestService(t *testing.T) {
	apptest.Service(t, func(t *testing.T) app.UnitOfWork {
		pool, err := postgres.Connect(context.Background(), testenv.PostgresURL(t), 4)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pool.Close)
		return postgres.NewUnitOfWork(pool, postgres.Sorties{
			Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, watermill.NopLogger{}) },
			Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
		})
	})
}

// Les mêmes suites, les dossiers rangés par leurs faits (chapitre V.11) :
// sans instantané, puis avec un instantané tous les deux faits.
func TestParLesFaits(t *testing.T) {
	for _, n := range []int{0, 2} {
		t.Run(fmt.Sprintf("instantanes=%d", n), func(t *testing.T) {
			t.Run("Contract", func(t *testing.T) {
				apptest.Run(t, func(t *testing.T) app.UnitOfWork { return newUnitOfWork(t).ParLesFaits(n) })
			})
			t.Run("Service", func(t *testing.T) {
				apptest.Service(t, func(t *testing.T) app.UnitOfWork {
					pool, err := postgres.Connect(context.Background(), testenv.PostgresURL(t), 4)
					if err != nil {
						t.Fatal(err)
					}
					t.Cleanup(pool.Close)
					return postgres.NewUnitOfWork(pool, postgres.Sorties{
						Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, watermill.NopLogger{}) },
						Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
					}).ParLesFaits(n)
				})
			})
		})
	}
}

// Relancer les migrations ne change rien.
func TestMigrateIdempotent(t *testing.T) {
	v, err := postgres.Migrate(testenv.PostgresURL(t))
	if err != nil || v != 7 {
		t.Errorf("version %d, err %v", v, err)
	}
}
