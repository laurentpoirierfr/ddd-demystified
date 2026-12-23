package postgres_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/audit"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

// Des gestes concurrents inscrivent sans s'attendre ; deux scelleurs
// enchaînent ensemble. La chaîne a toutes les entrées, une fois chacune,
// et elle se vérifie (chapitre VIII.9). Un geste annulé n'y laisse rien.
func TestAuditParLots(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, testenv.PostgresURL(t), 16)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	uow := postgres.NewUnitOfWork(pool, postgres.Sorties{}).AvecAudit()

	const gestes = 200
	var wg sync.WaitGroup
	for i := range gestes {
		wg.Go(func() {
			err := uow.Do(ctx, func(ctx context.Context, r app.Repositories) error {
				if err := r.Audit.Inscrire(ctx, audit.Entree{Le: time.Now(), ActeurID: "u-1", Acteur: "martin",
					Roles: []string{"assure"}, Geste: "declarer-sinistre", Objet: fmt.Sprintf("S-%06d", i),
					Decision: audit.Permis, Quoi: "catastrophe-naturelle"}); err != nil {
					return err
				}
				if i%10 == 0 {
					return fmt.Errorf("geste %d annulé", i)
				}
				return nil
			})
			if err != nil && i%10 != 0 {
				t.Error(err)
			}
		})
	}
	// Deux scelleurs pendant les gestes : le verrou de la tête les ordonne.
	fin := make(chan struct{})
	var scelleurs sync.WaitGroup
	for range 2 {
		scelleurs.Go(func() {
			for {
				if _, err := postgres.ScellerAudit(ctx, pool, 7); err != nil {
					t.Error(err)
					return
				}
				select {
				case <-fin:
					return
				default:
				}
			}
		})
	}
	wg.Wait()
	close(fin)
	scelleurs.Wait()

	journal, err := postgres.JournalAudit(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := audit.Verifier(journal); err != nil {
		t.Fatalf("chaîne : %v", err)
	}
	vus := map[string]int{}
	for _, e := range journal {
		vus[e.Objet]++
	}
	if len(journal) != gestes-gestes/10 || len(vus) != len(journal) {
		t.Errorf("%d entrées, %d objets distincts, attendu %d", len(journal), len(vus), gestes-gestes/10)
	}
}
