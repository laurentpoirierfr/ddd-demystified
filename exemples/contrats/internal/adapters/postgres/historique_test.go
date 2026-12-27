package postgres_test

// Les tests du chapitre V.8 : l'historique bitemporel des garanties en
// base. Ils journalisent les lignes de versions_garanties, une lecture
// bitemporelle en SQL, et ce que la contrainte d'exclusion refuse.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// horloge rend l'instant qu'on lui a donné : le test fait passer les jours.
type horloge struct{ t time.Time }

func (h *horloge) maintenant() time.Time { return h.t }

func le(mois time.Month, jour, heure int) time.Time {
	return time.Date(2026, mois, jour, heure, 0, 0, 0, time.UTC)
}

// histoireDeMmeMartin : souscrit le 01/01, vol ajouté le 21/03, et le
// 05/04 l'avenant du courrier égaré, plafond dégât des eaux 5 000 € au 01/03.
func histoireDeMmeMartin(t *testing.T, pool *pgxpool.Pool, s *app.ContratService, h *horloge) {
	t.Helper()
	ctx := context.Background()
	h.t = le(1, 1, 9)
	if _, err := s.Souscrire(ctx, souscription("H-1042")); err != nil {
		t.Fatal(err)
	}
	h.t = le(3, 21, 10)
	vol := contrat.Garantie{Nature: contrat.Vol, Franchise: valeur.FranchiseFixe(valeur.Euros(300)), Plafond: valeur.Euros(8000)}
	if _, err := s.Modifier(ctx, "H-1042", nil, app.AjouterGarantie(vol)); err != nil {
		t.Fatal(err)
	}
	h.t = le(4, 5, 10)
	if _, err := s.Modifier(ctx, "H-1042", nil, app.ModifierPlafondAu(contrat.DegatDesEaux, valeur.Euros(5000), le(3, 1, 0))); err != nil {
		t.Fatal(err)
	}
}

func lignes(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var res []string
	for rows.Next() {
		v, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		cols := make([]any, len(v))
		for i, x := range v {
			cols[i] = afficher(x)
		}
		res = append(res, colonnes(cols...))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return res
}

// colonnes aligne des valeurs sur 13 caractères.
func colonnes(v ...any) string {
	s := ""
	for _, x := range v {
		s += fmt.Sprintf("%-13v", x)
	}
	return strings.TrimRight(s, " ")
}

func afficher(x any) string {
	switch v := x.(type) {
	case nil:
		return "—"
	case time.Time:
		if v.Hour() == 0 && v.Minute() == 0 {
			return v.Format("02/01")
		}
		return v.UTC().Format("02/01 15h")
	default:
		return fmt.Sprint(v)
	}
}

// Les lignes de l'historique après l'avenant : rien n'est effacé, les
// versions remplacées portent l'instant où elles ont cessé d'être vraies.
func TestLHistoriqueEnBase(t *testing.T) {
	pool, uow, j := avecJournal(t)
	h := &horloge{}
	s := app.NewContratService(uow, h.maintenant)
	histoireDeMmeMartin(t, pool, s, h)

	t.Log(colonnes("du", "au", "saisie_le", "remplacee_le", "dde", "garanties"))
	for _, l := range lignes(t, pool, `
		SELECT du, au, saisie_le, remplacee_le,
		       (SELECT g->>'plafond' FROM jsonb_array_elements(garanties) g WHERE g->>'nature' = 'degat-des-eaux') AS dde,
		       jsonb_array_length(garanties) AS natures
		FROM versions_garanties WHERE numero = 'H-1042' ORDER BY saisie_le, du`) {
		t.Log(l)
	}
	_ = j.vider()

	// Un avenant rétroactif, vu de la base : ce que la transaction envoie.
	h.t = le(4, 6, 9)
	if _, err := s.Modifier(context.Background(), "H-1042", nil,
		app.ModifierPlafondAu(contrat.Vol, valeur.Euros(9000), le(3, 25, 0))); err != nil {
		t.Fatal(err)
	}
	t.Log("le 06/04, plafond vol 9 000 € au 25/03 : les instructions envoyées")
	for i, l := range j.vider() {
		t.Logf("%2d  %s", i+1, l)
	}
}

// La lecture bitemporelle en SQL : un jour d'effet, un instant de
// connaissance, deux intervalles qui les contiennent.
func TestLaLectureBitemporelleEnSQL(t *testing.T) {
	pool, uow, _ := avecJournal(t)
	h := &horloge{}
	histoireDeMmeMartin(t, pool, app.NewContratService(uow, h.maintenant), h)
	const q = `
		SELECT g->>'plafond'
		FROM versions_garanties v, jsonb_array_elements(v.garanties) g
		WHERE v.numero = 'H-1042' AND g->>'nature' = 'degat-des-eaux'
		  AND daterange(v.du, v.au) @> $1::date
		  AND tstzrange(v.saisie_le, v.remplacee_le) @> $2::timestamptz`
	for _, c := range []struct {
		quoi          string
		jour, connuLe time.Time
	}{
		{"le 10/03, connu le 20/03 à midi", le(3, 10, 0), le(3, 20, 12)},
		{"le 10/03, connu le 06/04       ", le(3, 10, 0), le(4, 6, 0)},
	} {
		var plafond string
		if err := pool.QueryRow(context.Background(), q, c.jour, c.connuLe).Scan(&plafond); err != nil {
			t.Fatal(err)
		}
		t.Logf("dégât des eaux %s : %s centimes", c.quoi, plafond)
	}
}

// L'invariant bitemporel gardé par la base : une version écrite à la main,
// qui recouvre une version tenue pour vraie au même instant, est refusée.
func TestLaBaseRefuseDeuxVersionsPourUnMemeJour(t *testing.T) {
	pool, uow, _ := avecJournal(t)
	h := &horloge{}
	histoireDeMmeMartin(t, pool, app.NewContratService(uow, h.maintenant), h)
	_, err := pool.Exec(context.Background(), `
		INSERT INTO versions_garanties (numero, du, au, garanties, saisie_le)
		VALUES ('H-1042', '2026-03-15', '2026-03-16', '[]', '2026-04-05 18:00+00')`)
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		t.Logf("du 15/03 au 16/03, saisie le 05/04 à 18 h : refusée (%s)", pe.Code)
		t.Logf("  %s", pe.Message)
		t.Logf("  %s", pe.Detail)
	} else {
		t.Fatalf("acceptée : %v", err)
	}
}
