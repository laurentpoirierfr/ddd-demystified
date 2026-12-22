package messaging

import (
	"context"
	"strings"
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// faux scelle sous le sujet, pour qu'on voie lequel a servi.
type fauxScelleur struct{}

func (fauxScelleur) Sceller(_ context.Context, sujet, clair string) (string, error) {
	return "scellé(" + sujet + ")", nil
}

// Avec un coffre, les données personnelles des événements partent scellées
// sous la clé du contrat ; le reste est inchangé.
func TestOutboxScelle(t *testing.T) {
	o := Outbox{scelleur: fauxScelleur{}}
	souscrit := contrat.ContratSouscrit{Contrat: "H-1042", Assure: contrat.Assure{Nom: "Mme Martin", Courriel: "martin@example.com"},
		Bien: contrat.Bien{Adresse: "Lyon", Valeur: valeur.Euros(300000)}, Effet: t0, Le: t0}
	e, err := o.sceller(context.Background(), souscrit)
	if err != nil {
		t.Fatal(err)
	}
	_, msg, err := Encode(e, "msg-1", t0)
	if err != nil {
		t.Fatal(err)
	}
	data := string(msg.Payload)
	for _, clair := range []string{"Mme Martin", "martin@example.com", "Lyon"} {
		if strings.Contains(data, clair) {
			t.Errorf("%q en clair dans %s", clair, data)
		}
	}
	if strings.Count(data, "scellé(H-1042)") != 3 || !strings.Contains(data, `"valeur_centimes":30000000`) {
		t.Errorf("données = %s", data)
	}

	change := contrat.BienChange{Contrat: "H-1042", Ancien: contrat.Bien{Adresse: "Lyon"}, Nouveau: contrat.Bien{Adresse: "Nantes"}, Le: t0}
	e, _ = o.sceller(context.Background(), change)
	if b := e.(contrat.BienChange); b.Ancien.Adresse != "scellé(H-1042)" || b.Nouveau.Adresse != "scellé(H-1042)" {
		t.Errorf("bien changé : %+v", b)
	}
	plafond := contrat.PlafondModifie{Contrat: "H-1042", Nature: contrat.Incendie, Le: t0}
	if e, _ = o.sceller(context.Background(), plafond); e != contrat.Evenement(plafond) {
		t.Errorf("un événement sans donnée personnelle change : %+v", e)
	}
}
