package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

// La projection du tableau : un dossier change de case, un événement relu
// ne compte pas deux fois, un événement plus ancien que le dernier appliqué
// est écarté.
func TestTableauProjection(t *testing.T) {
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, testenv.PostgresURL(t), 4)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tab := postgres.NewTableau(pool)
	t0 := time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC)
	evt := func(numero string, seq int, typ sinistre.TypeEvenement, etat sinistre.Etat, euros int64, escalade bool) sinistre.Evenement {
		return sinistre.Evenement{Type: typ, Sequence: seq, Le: t0.Add(time.Duration(seq) * time.Hour), Dossier: sinistre.Resume{
			Numero: numero, Contrat: "H-1042", Nature: "degat-des-eaux", DeclareLe: t0, Etat: etat, Indemnite: valeur.Euros(euros), Escalade: escalade}}
	}
	appliquer := func(e sinistre.Evenement, attendu bool) {
		t.Helper()
		ok, err := tab.Appliquer(ctx, e)
		if err != nil || ok != attendu {
			t.Fatalf("%s %d : %v %v", e.Dossier.Numero, e.Sequence, ok, err)
		}
	}
	declare := evt("S-000001", 1, sinistre.EvtDeclare, sinistre.EnExpertise, 0, false)
	demande := evt("S-000001", 3, sinistre.EvtReglementDemande, sinistre.ReglementDemande, 900, false)
	appliquer(declare, true)
	appliquer(evt("S-000002", 1, sinistre.EvtDeclare, sinistre.EnExpertise, 0, false), true)
	appliquer(evt("S-000002", 2, sinistre.EvtDossierEscalade, sinistre.EnExpertise, 0, true), true)
	appliquer(demande, true)
	appliquer(demande, false)                                                                     // relivré
	appliquer(evt("S-000001", 2, sinistre.EvtExpertise, sinistre.EnExpertise, 900, false), false) // plus ancien
	appliquer(declare, false)

	got, err := tab.Tableau(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Evenements != 4 || !got.AJourAu.Equal(t0.Add(3*time.Hour)) || len(got.Compteurs) != 2 {
		t.Fatalf("%+v", got)
	}
	for _, c := range got.Compteurs {
		ok := (c.Etat == "en_expertise" && c.Nombre == 1 && c.Indemnites.EstNul()) ||
			(c.Etat == "reglement_demande" && c.Nombre == 1 && c.Indemnites == valeur.Euros(900))
		if !ok {
			t.Errorf("%+v", c)
		}
	}
	if len(got.Escalades) != 1 || got.Escalades[0].Numero != "S-000002" {
		t.Errorf("escalades : %+v", got.Escalades)
	}
	if err := tab.Vider(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := tab.Tableau(ctx); got.Evenements != 0 || len(got.Compteurs) != 0 || !got.AJourAu.IsZero() {
		t.Errorf("après vidage : %+v", got)
	}
}
