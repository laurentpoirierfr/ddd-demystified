// Package postgres range le menu dans PostgreSQL : les migrations, et la
// lecture des entrées d'une application.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // pilote pgx v5, schéma « pgx5:// »
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/menu"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/postgres/db"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Connect ouvre le pool de connexions et vérifie qu'il répond.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL URL") // l'erreur d'origine citerait le mot de passe
	}
	cfg.MaxConns = 4
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Migrate applique les migrations, et rend la version atteinte. Changer le
// menu, c'est ajouter une migration.
func Migrate(url string) (uint, error) {
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		return 0, err
	}
	dsn := "pgx5://" + strings.TrimPrefix(strings.TrimPrefix(url, "postgres://"), "postgresql://")
	m, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		return 0, fmt.Errorf("migrations: %w", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, fmt.Errorf("migrations: %w", err)
	}
	version, dirty, err := m.Version()
	if err != nil {
		return 0, err
	}
	if dirty {
		return version, fmt.Errorf("schema left dirty at version %d", version)
	}
	return version, nil
}

// Entrees lit les entrées d'une application, avec leurs profils.
type Entrees struct{ q *db.Queries }

// NewEntrees crée le dépôt.
func NewEntrees(pool *pgxpool.Pool) Entrees { return Entrees{db.New(pool)} }

// De rend les entrées de l'application.
func (r Entrees) De(ctx context.Context, application string) ([]menu.Entree, error) {
	lignes, err := r.q.EntreesDe(ctx, application)
	if err != nil {
		return nil, err
	}
	es := make([]menu.Entree, len(lignes))
	for i, l := range lignes {
		ps := make([]menu.Profil, len(l.Profils))
		for k, p := range l.Profils {
			ps[k] = menu.Profil(p)
		}
		es[i] = menu.Entree{Chemin: l.Chemin, Libelle: l.Libelle, Ordre: int(l.Ordre), Externe: l.Externe, Profils: ps}
	}
	return es, nil
}
