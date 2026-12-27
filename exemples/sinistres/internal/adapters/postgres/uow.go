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

// Sorties crée, pour chaque transaction, ce qui en sort par des messages :
// l'outbox des commandes vers Indemnisation (commandes.NewOutbox), et celle
// du journal des sinistres (messaging.NewJournal).
type Sorties struct {
	Outbox  func(tx pgx.Tx) app.Outbox
	Journal func(tx pgx.Tx) app.Journal
}

// UnitOfWork exécute les cas d'usage dans des transactions PostgreSQL.
type UnitOfWork struct {
	pool    *pgxpool.Pool
	sorties Sorties
	audit   bool
	coffre  Coffre
	// faits : les dossiers sont rangés par leurs faits (chapitre V.11), avec
	// un instantané tous les instantanes faits (0 : jamais).
	faits       bool
	instantanes int
}

// ParLesFaits range les dossiers de sinistre par leurs faits, dans le dépôt
// d'événements (chapitre V.11), et non plus par leur état ; un instantané
// est écrit tous les instantanes faits (0 : jamais).
func (u *UnitOfWork) ParLesFaits(instantanes int) *UnitOfWork {
	u.faits, u.instantanes = true, instantanes
	return u
}

// AvecAudit donne aux transactions le journal d'audit (chapitre VII.4).
// L'API l'active toujours ; les tests et démonstrations des parties
// précédentes s'en passent, et leurs traces restent celles qu'ils montrent.
func (u *UnitOfWork) AvecAudit() *UnitOfWork {
	u.audit = true
	return u
}

// AvecCoffre scelle les données personnelles en base : le courriel et
// l'adresse des couvertures, l'IBAN des dossiers (chapitre VII.5).
func (u *UnitOfWork) AvecCoffre(c Coffre) *UnitOfWork {
	u.coffre = c
	return u
}

// NewUnitOfWork crée l'unité de travail. Sans outbox ou sans journal (nil),
// une commande ou un événement fait échouer la transaction : c'est le cas
// d'un programme qui n'est pas censé en produire.
func NewUnitOfWork(pool *pgxpool.Pool, sorties Sorties) *UnitOfWork {
	return &UnitOfWork{pool: pool, sorties: sorties}
}

// Do exécute f dans une transaction : validée si f réussit, annulée sinon.
func (u *UnitOfWork) Do(ctx context.Context, f func(ctx context.Context, r app.Repositories) error) error {
	return pgx.BeginTxFunc(ctx, u.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		q := db.New(tx)
		var outbox app.Outbox = noOutbox{}
		if u.sorties.Outbox != nil {
			outbox = u.sorties.Outbox(tx)
		}
		var journal app.Journal = noOutbox{}
		if u.sorties.Journal != nil {
			journal = u.sorties.Journal(tx)
		}
		var a app.Audit
		if u.audit {
			a = auditRepository{q}
		}
		var sinistres app.SinistreRepository = sinistreRepository{q, donnees{u.coffre}}
		if u.faits {
			sinistres = faitsRepository{q, donnees{u.coffre}, u.instantanes}
		}
		return f(ctx, app.Repositories{Couvertures: couvertureRepository{q, donnees{u.coffre}}, Sinistres: sinistres,
			Echeances: echeancier{q}, Outbox: outbox, Journal: journal, Inbox: inbox{q}, Idempotence: idempotence{q},
			Audit: a})
	})
}

type noOutbox struct{}

func (noOutbox) Add(_ context.Context, cs ...sinistre.Commande) error {
	return fmt.Errorf("pas d'outbox : %d commande(s) pour Indemnisation non envoyée(s)", len(cs))
}

func (noOutbox) Publier(_ context.Context, es ...sinistre.Evenement) error {
	return fmt.Errorf("pas de journal : %d événement(s) non publié(s)", len(es))
}
