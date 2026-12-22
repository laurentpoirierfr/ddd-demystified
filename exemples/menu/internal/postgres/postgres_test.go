package postgres_test

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/menu"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/postgres"
)

// base démarre PostgreSQL, applique les migrations et rend le pool.
func base(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("PostgreSQL dans un conteneur : pas en -short")
	}
	ctx := context.Background()
	c, err := tcpostgres.Run(ctx, "docker.io/postgres:17-alpine",
		tcpostgres.WithDatabase("menu"), tcpostgres.WithUsername("test"), tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })
	url, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	if v, err := postgres.Migrate(url); err != nil || v != 2 {
		t.Fatalf("migrations : version %d, %v", v, err)
	}
	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestMenuEnBase(t *testing.T) {
	pool := base(t)
	ctx := t.Context()
	es, err := postgres.NewEntrees(pool).De(ctx, "espace")
	if err != nil {
		t.Fatal(err)
	}
	vu := func(profils ...menu.Profil) string {
		var cs []string
		for _, e := range menu.Composer(es, profils) {
			cs = append(cs, e.Chemin)
		}
		return strings.Join(cs, " ")
	}
	if got := vu(menu.DesRoles(false, nil)...); got != "/ /urgence /garanties /devis" {
		t.Errorf("anonyme : %s", got)
	}
	if got := vu(menu.DesRoles(true, []string{"assure"})...); got != "/ /contrats /urgence /garanties" {
		t.Errorf("assuré : %s", got)
	}
	if got := vu(menu.DesRoles(true, []string{"gestionnaire"})...); got != "/ https://intranet.assurance.example/" {
		t.Errorf("gestionnaire : %s", got)
	}

	// L'historique : chaque ligne des migrations, avec son numéro.
	var n, sans int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE migration IS DISTINCT FROM 2) FROM historique`).Scan(&n, &sans); err != nil {
		t.Fatal(err)
	}
	if n != 16 || sans != 0 {
		t.Errorf("historique : %d lignes, dont %d sans la migration 2", n, sans)
	}
	// Un changement hors migration est noté aussi, avec son auteur, et sans
	// numéro de migration.
	if _, err := pool.Exec(ctx, `UPDATE entrees SET libelle = 'Mes polices' WHERE chemin = '/contrats'`); err != nil {
		t.Fatal(err)
	}
	var par, avant, apres string
	var migration *int64
	if err := pool.QueryRow(ctx, `SELECT par, migration, avant->>'libelle', apres->>'libelle' FROM historique ORDER BY seq DESC LIMIT 1`).
		Scan(&par, &migration, &avant, &apres); err != nil {
		t.Fatal(err)
	}
	if par != "test" || migration != nil || avant != "Mes contrats" || apres != "Mes polices" {
		t.Errorf("le changement : %s, migration %v, %q → %q", par, migration, avant, apres)
	}
	// Il ne se réécrit pas.
	for _, sql := range []string{`UPDATE historique SET par = 'personne'`, `DELETE FROM historique`, `TRUNCATE historique`} {
		if _, err := pool.Exec(ctx, sql); err == nil || !strings.Contains(err.Error(), "ne se réécrit pas") {
			t.Errorf("%s : %v", sql, err)
		}
	}
	// Une visibilité vers un profil inconnu est refusée par la base.
	if _, err := pool.Exec(ctx, `INSERT INTO visibilite VALUES ('espace', '/devis', 'admin')`); err == nil {
		t.Error("un profil inconnu est accepté")
	}
}

// Chaque entrée du menu de l'espace mène à une route de l'application
// React : celles de frontend/src/routes.json, que l'application lit aussi.
// Le pendant React (menu.test.tsx) vérifie que chaque route a sa page.
func TestMenuMeneAuxRoutes(t *testing.T) {
	// ROUTES_JSON : une autre table des routes, pour la démonstration du
	// chapitre VII.7.3 (une route retirée de l'application).
	b, err := os.ReadFile(cmp.Or(os.Getenv("ROUTES_JSON"), "../../../espace-assure/frontend/src/routes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var routes []struct{ Chemin string }
	if err := json.Unmarshal(b, &routes); err != nil {
		t.Fatal(err)
	}
	es, err := postgres.NewEntrees(base(t)).De(t.Context(), "espace")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		if e.Externe {
			continue
		}
		mene := false
		for _, r := range routes {
			// :numero vaut n'importe quel morceau : path.Match avec *.
			morceaux := strings.Split(r.Chemin, "/")
			for i, m := range morceaux {
				if strings.HasPrefix(m, ":") {
					morceaux[i] = "*"
				}
			}
			if ok, _ := path.Match(strings.Join(morceaux, "/"), e.Chemin); ok {
				mene = true
			}
		}
		if !mene {
			t.Errorf("l'entrée %q (%s) ne mène à aucune route de l'application", e.Libelle, e.Chemin)
		}
	}
}
