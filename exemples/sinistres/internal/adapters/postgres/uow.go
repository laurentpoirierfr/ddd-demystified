package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
)

// UnitOfWork exécute les cas d'usage dans des transactions PostgreSQL.
type UnitOfWork struct {
	pool *pgxpool.Pool
}

// NewUnitOfWork crée l'unité de travail.
func NewUnitOfWork(pool *pgxpool.Pool) *UnitOfWork {
	return &UnitOfWork{pool: pool}
}

// Do exécute f dans une transaction : validée si f réussit, annulée sinon.
func (u *UnitOfWork) Do(ctx context.Context, f func(ctx context.Context, r app.Repositories) error) error {
	return pgx.BeginTxFunc(ctx, u.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		q := db.New(tx)
		return f(ctx, app.Repositories{Couvertures: couvertureRepository{q}, Inbox: inbox{q}})
	})
}
