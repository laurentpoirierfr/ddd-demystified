package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/audit"
)

// auditRepository inscrit au journal d'audit, dans la transaction du geste.
type auditRepository struct{ q *db.Queries }

// Inscrire scelle l'entrée à la suite de la tête du journal, qu'elle
// verrouille jusqu'à la fin de la transaction.
func (r auditRepository) Inscrire(ctx context.Context, e audit.Entree) error {
	tete, err := r.q.TeteAudit(ctx)
	if err != nil {
		return fmt.Errorf("audit : tête du journal : %w", err)
	}
	e.Sceller(tete.Seq, tete.Empreinte, e.Le)
	if err := r.q.InscrireAudit(ctx, db.InscrireAuditParams{
		Seq: e.Seq, Le: e.Le, ActeurID: e.ActeurID, Acteur: e.Acteur, Roles: e.Roles,
		Geste: e.Geste, Objet: e.Objet, Decision: string(e.Decision), Motif: e.Motif, Quoi: e.Quoi,
		Version: int32(e.Version), Precedente: e.Precedente, Empreinte: e.Empreinte,
	}); err != nil {
		return fmt.Errorf("audit : inscrire : %w", err)
	}
	return r.q.AvancerTeteAudit(ctx, db.AvancerTeteAuditParams{Seq: e.Seq, Empreinte: e.Empreinte})
}

// JournalAudit lit tout le journal, dans l'ordre.
func JournalAudit(ctx context.Context, pool *pgxpool.Pool) ([]audit.Entree, error) {
	lignes, err := db.New(pool).LireAudit(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]audit.Entree, len(lignes))
	for i, l := range lignes {
		out[i] = audit.Entree{
			Seq: l.Seq, Le: l.Le, ActeurID: l.ActeurID, Acteur: l.Acteur, Roles: l.Roles,
			Geste: l.Geste, Objet: l.Objet, Decision: audit.Decision(l.Decision), Motif: l.Motif, Quoi: l.Quoi,
			Version: int(l.Version), Precedente: l.Precedente, Empreinte: l.Empreinte,
		}
	}
	return out, nil
}
