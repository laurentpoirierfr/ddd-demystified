package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

// Deux envois de la même déclaration sous la même clé, vraiment simultanés :
// le second a passé la vérification de la clé avant que le premier ne soit
// validé. On le provoque à coup sûr en tenant la clé dans une transaction
// ouverte (le « premier envoi ») pendant que la déclaration s'exécute.
func TestCleConcurrente(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, testenv.PostgresURL(t), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	uow := postgres.NewUnitOfWork(pool, postgres.Sorties{
		Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, watermill.NopLogger{}) },
		Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
	})
	if _, err := app.NewCouvertureService(uow).Handle(ctx, "m1", apptest.Ouvert("H-1042")); err != nil {
		t.Fatal(err)
	}
	s := app.NewSinistreService(uow, time.Now)
	decl := app.NouvelleDeclaration{Contrat: "H-1042", Nature: "degat-des-eaux",
		Survenu: time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), IBAN: "FR76 3000 6000 0112 3456 7890 189"}
	premier, _, err := s.DeclarerUneFois(ctx, "k-premier-envoi", decl)
	if err != nil {
		t.Fatal(err)
	}

	// Le premier envoi sous la clé k-concurrente, pas encore validé : il a
	// ouvert premier, avec la même déclaration.
	t0, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := t0.Exec(ctx, `INSERT INTO declarations_idempotentes (cle, empreinte, sinistre, retenue_le)
		SELECT 'k-concurrente', empreinte, sinistre, now() FROM declarations_idempotentes WHERE cle = 'k-premier-envoi'`); err != nil {
		t.Fatal(err)
	}
	t.Logf("premier envoi : %s ouvert, la clé k-concurrente retenue, transaction pas encore validée", premier.Numero())

	type resultat struct {
		numero  string
		rejouee bool
		err     error
	}
	fin := make(chan resultat, 1)
	go func() {
		sin, rejouee, err := s.DeclarerUneFois(ctx, "k-concurrente", decl)
		r := resultat{rejouee: rejouee, err: err}
		if sin != nil {
			r.numero = sin.Numero()
		}
		fin <- r
	}()
	// Le second envoi ne voit pas encore la clé : il ouvre un dossier, puis
	// attend sur la clé primaire de declarations_idempotentes.
	for {
		var attente int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type = 'Lock' AND query LIKE '%declarations_idempotentes%'`).Scan(&attente); err != nil {
			t.Fatal(err)
		}
		if attente == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	var tires int64
	_ = pool.QueryRow(ctx, `SELECT last_value FROM sinistres_numero`).Scan(&tires)
	t.Logf("second envoi : n'a pas vu la clé, a tiré le numéro S-%06d, attend la clé", tires)

	if err := t0.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	r := <-fin
	var dossiers int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM sinistres`).Scan(&dossiers)
	t.Logf("le premier validé, le second rend %s (rejouée : %v, erreur : %v) ; %d dossier(s) en base", r.numero, r.rejouee, r.err, dossiers)
	if r.err != nil || r.numero != premier.Numero() || !r.rejouee || dossiers != 1 {
		t.Errorf("attendu : %s rejoué, un seul dossier", premier.Numero())
	}
}
