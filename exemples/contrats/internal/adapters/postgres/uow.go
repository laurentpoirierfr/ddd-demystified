package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

// OutboxFactory crée l'outbox d'une transaction : les événements sont écrits
// avec la même transaction pgx que les données. L'implémentation (Watermill)
// est fournie par l'assemblage, dans cmd/.
type OutboxFactory func(tx pgx.Tx) app.Outbox

// UnitOfWork exécute les cas d'usage dans des transactions PostgreSQL.
type UnitOfWork struct {
	pool   *pgxpool.Pool
	outbox OutboxFactory
	audit  bool
}

// AvecAudit donne aux transactions le journal d'audit (chapitre VII.4).
// L'API l'active toujours ; les tests et démonstrations des parties
// précédentes s'en passent, et leurs traces SQL restent celles qu'ils
// montrent.
func (u *UnitOfWork) AvecAudit() *UnitOfWork {
	u.audit = true
	return u
}

// NewUnitOfWork assemble l'unité de travail. outbox peut être nil pour un
// binaire qui ne publie rien (le worker) : Outbox.Add renvoie alors une erreur.
func NewUnitOfWork(pool *pgxpool.Pool, outbox OutboxFactory) *UnitOfWork {
	return &UnitOfWork{pool: pool, outbox: outbox}
}

// Do exécute f dans une transaction : validée si f réussit, annulée sinon
// (et aussi si f panique).
func (u *UnitOfWork) Do(ctx context.Context, f func(ctx context.Context, r app.Repositories) error) error {
	return pgx.BeginTxFunc(ctx, u.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		q := db.New(tx)
		var outbox app.Outbox = noOutbox{}
		if u.outbox != nil {
			outbox = u.outbox(tx)
		}
		var a app.Audit
		if u.audit {
			a = auditRepository{q}
		}
		return f(ctx, app.Repositories{
			Contrats:     contratRepository{q},
			Outbox:       outbox,
			Courriers:    courrierRepository{q},
			Inbox:        inbox{q},
			Audit:        a,
			Tarifs:       tarifRepository{q},
			Encaissement: encaissementRepository{q},
			Archives:     archiveRepository{q},
		})
	})
}

type noOutbox struct{}

func (noOutbox) Add(context.Context, ...contrat.Evenement) error {
	return errors.New("no outbox configured for this unit of work")
}
