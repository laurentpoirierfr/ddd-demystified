package messaging_test

// Le test du chapitre V.8 : ce que Sinistres fait des faits que Contrats
// publie pour les avenants datés, tant qu'il ne les a pas appris.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
)

func TestCeQueSinistresFaitDesAvenantsDates(t *testing.T) {
	ctx := context.Background()
	_, msg := evenement(ctx, "contrat.souscrit.v1", "H-1042", souscrit("H-1042"))
	f, err := messaging.Decode(msg)
	if err != nil {
		t.Fatal(err)
	}
	cv := couverture.Ouvrir(f.(couverture.ContratOuvert))
	for _, e := range []struct {
		typ  string
		data m
	}{
		{"contrat.plafond-modifie.v1", plafond("H-1042", 500000)},
		{"contrat.avenant-retroactif.v1", m{"contrat": "H-1042", "effet": "2026-03-01", "quoi": "plafond degat-des-eaux : 5 000,00 €",
			"versions": []m{}, "le": time.Date(2026, 4, 5, 10, 0, 0, 0, time.UTC)}},
		{"contrat.suspendu.v1", m{"contrat": "H-1042", "effet": "2026-05-01", "motif": "prime impayée",
			"le": time.Date(2026, 5, 2, 9, 0, 0, 0, time.UTC)}},
	} {
		_, msg := evenement(ctx, e.typ, "H-1042", e.data)
		f, err := messaging.Decode(msg)
		switch {
		case errors.Is(err, messaging.ErrIgnore):
			t.Logf("%-30s : ignoré", e.typ)
		case err != nil:
			t.Fatalf("%s : %v", e.typ, err)
		default:
			if err := cv.Appliquer(f); err != nil {
				t.Fatal(err)
			}
			t.Logf("%-30s : appliqué", e.typ)
		}
	}
	for _, j := range []time.Time{time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC), time.Date(2026, 5, 12, 0, 0, 0, 0, time.UTC)} {
		g, err := cv.Couvre("degat-des-eaux", j)
		if err != nil {
			t.Logf("dégât des eaux le %s : %v", j.Format("02/01"), err)
			continue
		}
		t.Logf("dégât des eaux le %s : couvert, plafond %s", j.Format("02/01"), g.Plafond)
	}
}
