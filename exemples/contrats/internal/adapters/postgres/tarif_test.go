package postgres_test

// Les tests du chapitre V.9 : les grilles et les devis en base. Ils
// journalisent les lignes des tables, l'explication d'un devis après une
// correction, et ce que la base refuse d'une grille publiée.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/tarif"
)

func instant(a int, m time.Month, j, h int) time.Time {
	return time.Date(a, m, j, h, 0, 0, 0, time.UTC)
}

func nouvelID() string { return uuid.Must(uuid.NewV7()).String() }

var prospect = tarif.Risque{Surface: 92, Zone: 3, ResidencePrincipale: true, Serrure3Points: true,
	Options: []contrat.Nature{contrat.Vol, contrat.BrisDeGlace}}

// tarification : un service de devis sur une base neuve, les grilles de
// référence publiées, et un devis du 20/12/2026 pour un effet au 01/01/2027.
func tarification(t *testing.T) (*pgxpool.Pool, *app.DevisService, *horloge, tarif.Devis) {
	t.Helper()
	pool, uow, _ := avecJournal(t)
	h := &horloge{t: instant(2026, 12, 16, 8)}
	s := app.NewDevisService(uow, h.maintenant, nouvelID)
	ctx := context.Background()
	if _, err := s.Amorcer(ctx, tarif.Reference()); err != nil {
		t.Fatal(err)
	}
	h.t = instant(2026, 12, 20, 10)
	d, err := s.Etablir(ctx, prospect, instant(2027, 1, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	return pool, s, h, d
}

func TestLesGrillesEtLesDevisEnBase(t *testing.T) {
	pool, s, h, d := tarification(t)
	ctx := context.Background()
	h.t = instant(2027, 1, 5, 14)
	p := tarif.Reference()[1].Parametres
	p.Zones = map[int]int64{1: 100, 2: 115, 3: 135}
	if _, err := s.Corriger(ctx, instant(2027, 1, 1, 0), p, "zone 3 : 135 % et non 140 %"); err != nil {
		t.Fatal(err)
	}
	t.Log("les grilles :")
	for _, l := range lignes(t, pool, `
		SELECT format('id %s  version %s  depuis le %s  publiée le %s  zone 3 : %s %%  « %s »',
		       id, version, to_char(depuis, 'DD/MM/YYYY'),
		       to_char(publiee_le AT TIME ZONE 'UTC', 'DD/MM/YYYY HH24"h"'), parametres->'zones'->>'3', motif)
		FROM grilles ORDER BY id`) {
		t.Log("  " + l)
	}
	t.Log("le devis du 20/12/2026 :")
	for _, l := range lignes(t, pool, `
		SELECT format('effet le %s  grille_id %s  prime %s centimes  %s lignes  expire le %s',
		       to_char(effet, 'DD/MM/YYYY'), grille_id, prime, jsonb_array_length(lignes),
		       to_char(expire_le AT TIME ZONE 'UTC', 'DD/MM/YYYY'))
		FROM devis`) {
		t.Log("  " + l)
	}
	h.t = instant(2027, 1, 10, 9)
	e, err := s.Expliquer(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("le 10/01/2027, son explication : %s refaite %s, à l'identique %v ; aujourd'hui %s, %s",
		e.Devis.GrilleRef, e.Refait, e.AIdentique, e.Aujourdhui, e.PrimeAujour)
}

// Une grille publiée ne se modifie ni ne s'efface, même à la main : un
// devis la cite, et doit pouvoir se refaire.
func TestUneGrillePublieeNeBougePas(t *testing.T) {
	pool, _, _, _ := tarification(t)
	for _, sql := range []string{
		`UPDATE grilles SET parametres = jsonb_set(parametres, '{zones,3}', '135') WHERE version = 1 AND depuis = '2027-01-01'`,
		`DELETE FROM grilles WHERE depuis = '2027-01-01'`,
	} {
		_, err := pool.Exec(context.Background(), sql)
		var pe *pgconn.PgError
		if !errors.As(err, &pe) {
			t.Fatalf("accepté : %s", sql)
		}
		t.Logf("%s", sql)
		t.Logf("  refusé (%s) : %s", pe.Code, pe.Message)
	}
}
