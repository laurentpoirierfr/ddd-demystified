package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
)

// OutboxFactory crée l'outbox d'une transaction (messaging.NewOutbox, pour
// les commandes vers Indemnisation).
type OutboxFactory func(tx pgx.Tx) app.Outbox

// UnitOfWork exécute les cas d'usage dans des transactions PostgreSQL.
type UnitOfWork struct {
	pool   *pgxpool.Pool
	outbox OutboxFactory
}

// NewUnitOfWork crée l'unité de travail. Sans outbox (nil), une commande
// pour Indemnisation fait échouer la transaction : c'est le cas d'un
// programme qui n'est pas censé en envoyer.
func NewUnitOfWork(pool *pgxpool.Pool, outbox OutboxFactory) *UnitOfWork {
	return &UnitOfWork{pool: pool, outbox: outbox}
}

// Do exécute f dans une transaction : validée si f réussit, annulée sinon.
func (u *UnitOfWork) Do(ctx context.Context, f func(ctx context.Context, r app.Repositories) error) error {
	return pgx.BeginTxFunc(ctx, u.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		q := db.New(tx)
		var outbox app.Outbox = noOutbox{}
		if u.outbox != nil {
			outbox = u.outbox(tx)
		}
		return f(ctx, app.Repositories{Couvertures: couvertureRepository{q}, Sinistres: sinistreRepository{q},
			Echeances: echeancier{q}, Outbox: outbox, Inbox: inbox{q}})
	})
}

type noOutbox struct{}

func (noOutbox) Add(_ context.Context, cs ...sinistre.Commande) error {
	return fmt.Errorf("pas d'outbox : %d commande(s) pour Indemnisation non envoyée(s)", len(cs))
}
