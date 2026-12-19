package messaging_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// La traduction lit le langage publié par Contrats, et n'en garde que ce
// dont Sinistres a besoin.
func TestDecode(t *testing.T) {
	ctx := context.Background()
	_, msg := evenement(ctx, "contrat.souscrit.v1", "H-1042", souscrit("H-1042"))
	f, err := messaging.Decode(msg)
	o, ok := f.(couverture.ContratOuvert)
	if err != nil || !ok || o.Numero != "H-1042" || o.Courriel != "martin@example.com" || len(o.Garanties) != 3 {
		t.Fatalf("%+v %v", f, err)
	}
	if g := o.Garanties[2]; g.Plafond != valeur.Euros(140000) || g.Franchise.Sur(valeur.Euros(2000)) != valeur.Euros(380) {
		t.Errorf("catastrophe naturelle : %+v", g)
	}
	_, msg = evenement(ctx, "contrat.plafond-modifie.v1", "H-1042", plafond("H-1042", 500000))
	if f, err := messaging.Decode(msg); err != nil || f.(couverture.PlafondChange).Plafond != valeur.Euros(5000) {
		t.Errorf("%+v %v", f, err)
	}
}

// Un événement inconnu est ignoré ; une version inconnue d'un événement
// connu est refusée.
func TestDecodeInconnus(t *testing.T) {
	ctx := context.Background()
	_, msg := evenement(ctx, "contrat.prime-recalculee.v1", "H-1042", map[string]any{"contrat": "H-1042"})
	if _, err := messaging.Decode(msg); !errors.Is(err, messaging.ErrIgnore) {
		t.Errorf("nom inconnu : %v", err)
	}
	_, msg = evenement(ctx, "contrat.plafond-modifie.v2", "H-1042", plafond("H-1042", 1))
	if _, err := messaging.Decode(msg); err == nil || errors.Is(err, messaging.ErrIgnore) || !strings.Contains(err.Error(), "version inconnue") {
		t.Errorf("version inconnue : %v", err)
	}
	_, msg = evenement(ctx, "contrat.plafond-modifie.v1", "H-1042", map[string]any{"nature": "vol"})
	if _, err := messaging.Decode(msg); err == nil {
		t.Error("sans numéro de contrat : accepté")
	}
}
