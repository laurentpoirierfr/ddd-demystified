// Package depot est l'adaptateur PostgreSQL de l'agrégat Contrat : pgx
// pour la connexion, sqlc pour les requêtes (db/, généré), golang-migrate
// pour le schéma (migrations/, embarqué dans le binaire). Il convertit
// entre les lignes générées et l'agrégat : le domaine ne voit jamais les
// types de sqlc.
package depot

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // pilote « pgx5:// »
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/depot/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

// ErrConflit : le contrat a été modifié par quelqu'un d'autre depuis sa
// lecture.
var ErrConflit = errors.New("conflit : le contrat a changé depuis sa lecture")

//go:embed migrations/*.sql
var migrations embed.FS

func migrateur(url string) (*migrate.Migrate, error) {
	src, err := iofs.New(migrations, "migrations")
	if err != nil {
		return nil, err
	}
	dsn := "pgx5://" + strings.TrimPrefix(strings.TrimPrefix(url, "postgres://"), "postgresql://")
	return migrate.NewWithSourceInstance("iofs", src, dsn)
}

// Migrer amène le schéma à la version voulue (0 : la dernière), et renvoie
// la version atteinte.
func Migrer(url string, version uint) (uint, error) {
	m, err := migrateur(url)
	if err != nil {
		return 0, err
	}
	defer m.Close()
	if version == 0 {
		err = m.Up()
	} else {
		err = m.Migrate(version)
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, err
	}
	v, _, err := m.Version()
	return v, err
}

// Depot range les contrats dans PostgreSQL.
type Depot struct {
	pool *pgxpool.Pool
}

// Ouvrir se connecte à la base.
func Ouvrir(ctx context.Context, url string) (*Depot, error) {
	p, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	return &Depot{p}, nil
}

// Fermer ferme les connexions.
func (d *Depot) Fermer() { d.pool.Close() }

func jour(t time.Time, ok bool) pgtype.Date { return pgtype.Date{Time: t, Valid: ok} }

// dansTransaction exécute f dans une transaction, validée si f réussit.
func (d *Depot) dansTransaction(ctx context.Context, f func(*db.Queries) error) error {
	return pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) error { return f(db.New(tx)) })
}

func ecrireGaranties(ctx context.Context, q *db.Queries, e contrat.Etat) error {
	if err := q.SupprimerGaranties(ctx, string(e.Numero)); err != nil {
		return err
	}
	for i, g := range e.Garanties {
		fixe, pc, mn, mx := g.Franchise.Parametres()
		if err := q.AjouterGarantie(ctx, db.AjouterGarantieParams{
			Numero: string(e.Numero), Rang: int32(i), Nature: string(g.Nature),
			FranchiseFixe: fixe.EnCentimes(), FranchisePourcent: int32(pc),
			FranchiseMin: mn.EnCentimes(), FranchiseMax: mx.EnCentimes(), Plafond: g.Plafond.EnCentimes(),
		}); err != nil {
			return err
		}
	}
	return nil
}

// Creer enregistre un nouveau contrat.
func (d *Depot) Creer(ctx context.Context, c *contrat.Contrat) error {
	e := c.Etat()
	fin, close := e.Periode.Fin()
	return d.dansTransaction(ctx, func(q *db.Queries) error {
		if err := q.CreerContrat(ctx, db.CreerContratParams{
			Numero: string(e.Numero), Assure: e.Assure, Adresse: e.Bien.Adresse,
			ValeurBien: e.Bien.Valeur.EnCentimes(), Debut: jour(e.Periode.Debut(), true),
			Fin: jour(fin, close), Resilie: e.Resilie,
		}); err != nil {
			return err
		}
		return ecrireGaranties(ctx, q, e)
	})
}

// Lire charge un contrat et reconstitue l'agrégat, invariants vérifiés.
func (d *Depot) Lire(ctx context.Context, n contrat.Numero) (*contrat.Contrat, error) {
	q := db.New(d.pool)
	l, err := q.LireContrat(ctx, string(n))
	if err != nil {
		return nil, fmt.Errorf("contrat %s : %w", n, err)
	}
	gs, err := q.LireGaranties(ctx, string(n))
	if err != nil {
		return nil, err
	}
	periode := valeur.NouvellePeriode(l.Debut.Time)
	if l.Fin.Valid {
		if periode, err = valeur.PeriodeDu(l.Debut.Time, l.Fin.Time); err != nil {
			return nil, err
		}
	}
	valeurBien, err := valeur.Centimes(l.ValeurBien)
	if err != nil {
		return nil, err
	}
	e := contrat.Etat{Numero: n, Assure: l.Assure, Periode: periode, Resilie: l.Resilie,
		Version: int(l.Version), Bien: contrat.Bien{Adresse: l.Adresse, Valeur: valeurBien}}
	for _, g := range gs {
		f, err := franchise(g)
		if err != nil {
			return nil, err
		}
		p, err := valeur.Centimes(g.Plafond)
		if err != nil {
			return nil, err
		}
		e.Garanties = append(e.Garanties, contrat.Garantie{Nature: contrat.Nature(g.Nature), Franchise: f, Plafond: p})
	}
	return contrat.Reconstituer(e)
}

func franchise(g db.LireGarantiesRow) (valeur.Franchise, error) {
	m := func(c int64) valeur.Montant { v, _ := valeur.Centimes(c); return v }
	if g.FranchisePourcent == 0 {
		return valeur.FranchiseFixe(m(g.FranchiseFixe)), nil
	}
	return valeur.FranchiseProportionnelle(int64(g.FranchisePourcent), m(g.FranchiseMin), m(g.FranchiseMax))
}

// Ecraser enregistre le contrat sans verrou : le dernier qui écrit gagne.
// À ne pas faire ; il sert à la démonstration.
func (d *Depot) Ecraser(ctx context.Context, c *contrat.Contrat) error {
	e := c.Etat()
	fin, close := e.Periode.Fin()
	return d.dansTransaction(ctx, func(q *db.Queries) error {
		if err := q.EcraserContrat(ctx, db.EcraserContratParams{
			Numero: string(e.Numero), Assure: e.Assure, Adresse: e.Bien.Adresse,
			ValeurBien: e.Bien.Valeur.EnCentimes(), Fin: jour(fin, close), Resilie: e.Resilie,
		}); err != nil {
			return err
		}
		return ecrireGaranties(ctx, q, e)
	})
}

// Enregistrer enregistre le contrat avec un verrou optimiste : si la
// version en base n'est plus celle qui a été lue, rien n'est écrit et
// l'erreur est ErrConflit.
func (d *Depot) Enregistrer(ctx context.Context, c *contrat.Contrat) error {
	e := c.Etat()
	fin, close := e.Periode.Fin()
	return d.dansTransaction(ctx, func(q *db.Queries) error {
		n, err := q.EnregistrerContrat(ctx, db.EnregistrerContratParams{
			Numero: string(e.Numero), Assure: e.Assure, Adresse: e.Bien.Adresse,
			ValeurBien: e.Bien.Valeur.EnCentimes(), Fin: jour(fin, close), Resilie: e.Resilie,
			Version: int32(e.Version),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("contrat %s, version %d : %w", e.Numero, e.Version, ErrConflit)
		}
		return ecrireGaranties(ctx, q, e)
	})
}

// ChangerBien et ModifierPlafond écrivent directement en base, sans
// passer par l'agrégat : chaque écran fait sa mise à jour. À ne pas faire ;
// ils servent à la démonstration.
func (d *Depot) ChangerBien(ctx context.Context, n contrat.Numero, b contrat.Bien) error {
	return db.New(d.pool).ChangerBien(ctx, db.ChangerBienParams{Numero: string(n), Adresse: b.Adresse, ValeurBien: b.Valeur.EnCentimes()})
}

// ModifierPlafond : voir ChangerBien.
func (d *Depot) ModifierPlafond(ctx context.Context, n contrat.Numero, nat contrat.Nature, p valeur.Montant) error {
	return db.New(d.pool).ModifierPlafond(ctx, db.ModifierPlafondParams{Numero: string(n), Nature: string(nat), Plafond: p.EnCentimes()})
}

// Supprimer efface un contrat, pour remettre la démonstration à zéro.
func (d *Depot) Supprimer(ctx context.Context, n contrat.Numero) error {
	_, err := d.pool.Exec(ctx, "DELETE FROM contrat WHERE numero = $1", string(n))
	return err
}

// Colonnes liste les colonnes d'une table, pour montrer le schéma.
func (d *Depot) Colonnes(ctx context.Context, table string) ([]string, error) {
	rows, err := d.pool.Query(ctx, `SELECT column_name FROM information_schema.columns
		WHERE table_name = $1 ORDER BY ordinal_position`, table)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
