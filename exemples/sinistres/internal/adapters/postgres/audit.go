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

// Inscrire met l'entrée en attente, dans la transaction du geste, sans
// verrou : ScellerAudit l'enchaînera peu après (chapitre VIII.9). Le geste
// et son entrée restent inséparables : l'un n'est jamais validé sans
// l'autre.
func (r auditRepository) Inscrire(ctx context.Context, e audit.Entree) error {
	if err := r.q.MettreEnAttenteAudit(ctx, db.MettreEnAttenteAuditParams{
		Le: e.Le, ActeurID: e.ActeurID, Acteur: e.Acteur, Roles: e.Roles, Geste: e.Geste, Objet: e.Objet,
		Decision: string(e.Decision), Motif: e.Motif, Quoi: e.Quoi, Version: int32(e.Version),
	}); err != nil {
		return fmt.Errorf("audit : inscrire : %w", err)
	}
	return nil
}

// ScellerAudit enchaîne au plus max entrées en attente, dans l'ordre
// d'arrivée, en une transaction : la tête est verrouillée une fois par lot,
// et non une fois par geste. Plusieurs workers peuvent sceller ensemble :
// le verrou de la tête les fait passer l'un après l'autre. Rend le nombre
// d'entrées scellées.
func ScellerAudit(ctx context.Context, pool *pgxpool.Pool, max int32) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	tete, err := q.TeteAudit(ctx)
	if err != nil {
		return 0, fmt.Errorf("audit : tête du journal : %w", err)
	}
	attente, err := q.AuditEnAttente(ctx, max)
	if err != nil || len(attente) == 0 {
		return 0, err
	}
	seq, empreinte := tete.Seq, tete.Empreinte
	ids := make([]int64, 0, len(attente))
	for _, l := range attente {
		e := audit.Entree{ActeurID: l.ActeurID, Acteur: l.Acteur, Roles: l.Roles, Geste: l.Geste, Objet: l.Objet,
			Decision: audit.Decision(l.Decision), Motif: l.Motif, Quoi: l.Quoi, Version: int(l.Version)}
		e.Sceller(seq, empreinte, l.Le)
		if err := q.InscrireAudit(ctx, db.InscrireAuditParams{
			Seq: e.Seq, Le: e.Le, ActeurID: e.ActeurID, Acteur: e.Acteur, Roles: e.Roles,
			Geste: e.Geste, Objet: e.Objet, Decision: string(e.Decision), Motif: e.Motif, Quoi: e.Quoi,
			Version: int32(e.Version), Precedente: e.Precedente, Empreinte: e.Empreinte,
		}); err != nil {
			return 0, fmt.Errorf("audit : sceller : %w", err)
		}
		seq, empreinte = e.Seq, e.Empreinte
		ids = append(ids, l.ID)
	}
	if err := q.RetirerAttenteAudit(ctx, ids); err != nil {
		return 0, err
	}
	if err := q.AvancerTeteAudit(ctx, db.AvancerTeteAuditParams{Seq: seq, Empreinte: empreinte}); err != nil {
		return 0, err
	}
	return len(attente), tx.Commit(ctx)
}

// JournalAudit lit tout le journal, dans l'ordre, après avoir scellé ce qui
// attendait : le lecteur voit chaque geste validé.
func JournalAudit(ctx context.Context, pool *pgxpool.Pool) ([]audit.Entree, error) {
	for {
		n, err := ScellerAudit(ctx, pool, 1000)
		if err != nil {
			return nil, err
		}
		if n == 0 {
			break
		}
	}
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
