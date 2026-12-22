package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres/db"
)

// EffacerDonneesPersonnelles vide le nom, le courriel et l'adresse de
// l'assuré du contrat (chapitre VII.5). Les garanties, les montants et
// l'historique restent : ils ne désignent personne. Rend vrai si le contrat
// existe.
func EffacerDonneesPersonnelles(ctx context.Context, pool *pgxpool.Pool, numero string) (bool, error) {
	n, err := db.New(pool).EffacerDonneesPersonnelles(ctx, numero)
	return n == 1, err
}
