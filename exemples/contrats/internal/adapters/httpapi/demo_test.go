package httpapi_test

// Les tests du chapitre V.3 : ce que chaque route fait du contrat, et ce que
// voit le client quand une demande est refusée. Ils journalisent les
// échanges (go test -v).

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/memory"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
)

// Chaque commande de l'API produit un événement, et un seul : l'intention du
// client devient un fait nommé.
func TestChaqueRouteSonEvenement(t *testing.T) {
	store := memory.NewStore()
	h := newServer(t, app.NewContratService(store, time.Now), quiet)
	vus := 0
	for _, c := range []struct{ method, path, body string }{
		{"POST", "/v1/contrats", souscription("H-1042")},
		{"POST", "/v1/contrats/H-1042/garanties", `{"nature":"vol","franchise":{"fixe_centimes":30000},"plafond_centimes":800000}`},
		{"PUT", "/v1/contrats/H-1042/garanties/degat-des-eaux/plafond", `{"plafond_centimes":500000}`},
		{"POST", "/v1/contrats/H-1042/changement-de-bien", `{"adresse":"3 quai des Chartrons, Bordeaux","valeur_centimes":32000000}`},
		{"DELETE", "/v1/contrats/H-1042/garanties/vol", ""},
		{"POST", "/v1/contrats/H-1042/resiliation", `{"fin":"2026-12-31","motif":"Vente du logement"}`},
		{"GET", "/v1/contrats/H-1042", ""},
	} {
		r := call(t, h, c.method, c.path, c.body)
		evs := store.Evenements()
		ev := "—"
		if len(evs) > vus {
			ev = evs[len(evs)-1].Type()
			if len(evs) != vus+1 {
				t.Errorf("%s %s : %d événements", c.method, c.path, len(evs)-vus)
			}
		}
		vus = len(evs)
		t.Logf("%-6s %-52s %d  %s", c.method, strings.TrimPrefix(c.path, "/v1"), r.code, ev)
	}
}

// probleme résume une réponse RFC 9457 : statut, titre, détail, et la
// position des champs en erreur.
func probleme(r response) string {
	s := fmt.Sprintf("%d %v", r.code, r.body["title"])
	if d, ok := r.body["detail"].(string); ok && d != "" {
		s += " — " + d
	}
	if typ, ok := r.body["type"].(string); ok && typ != "about:blank" {
		s += "\n         type : " + typ
	}
	if errs, ok := r.body["errors"].([]any); ok {
		for _, e := range errs {
			m := e.(map[string]any)
			s += fmt.Sprintf("\n         %v : %v", m["location"], m["message"])
		}
	}
	return s
}

// Les refus, tels que les voit le client.
func TestLesRefusEnHTTP(t *testing.T) {
	h := newServer(t, app.NewContratService(memory.NewStore(), time.Now), quiet)
	call(t, h, "POST", "/v1/contrats", souscription("H-1042"))
	plafond := "/v1/contrats/H-1042/garanties/degat-des-eaux/plafond"
	for _, c := range []struct {
		quoi, method, path, body string
		hdr                      []string
	}{
		{"mal formée (schéma)", "PUT", plafond, `{"plafond_centimes":-5}`, nil},
		{"mal formée (domaine)", "POST", "/v1/contrats/H-1042/changement-de-bien", `{"adresse":"   ","valeur_centimes":32000000}`, nil},
		{"règle du contrat", "PUT", plafond, `{"plafond_centimes":99000000}`, nil},
		{"version dépassée", "PUT", plafond, `{"plafond_centimes":500000}`, []string{"If-Match", `"7"`}},
		{"contrat inconnu", "GET", "/v1/contrats/H-9999", "", nil},
		{"déjà existant", "POST", "/v1/contrats", souscription("H-1042"), nil},
	} {
		r := call(t, h, c.method, c.path, c.body, c.hdr...)
		t.Logf("%-21s %s", c.quoi, probleme(r))
		if r.hdr.Get("Content-Type") != "application/problem+json" {
			t.Errorf("%s : %s", c.quoi, r.hdr.Get("Content-Type"))
		}
	}
}

// Le dialogue de l'ETag : lire, décider, écrire en citant la version lue.
func TestDialogueETag(t *testing.T) {
	h := newServer(t, app.NewContratService(memory.NewStore(), time.Now), quiet)
	call(t, h, "POST", "/v1/contrats", souscription("H-1042"))
	plafond := "/v1/contrats/H-1042/garanties/degat-des-eaux/plafond"
	lu := call(t, h, "GET", "/v1/contrats/H-1042", "").hdr.Get("ETag")
	t.Logf("conseillère A lit           ETag %s", lu)
	t.Logf("conseiller B lit            ETag %s", lu)
	r := call(t, h, "PUT", plafond, `{"plafond_centimes":500000}`, "If-Match", lu)
	t.Logf("A : plafond 5 000 €         If-Match %s → %d, ETag %s", lu, r.code, r.hdr.Get("ETag"))
	r = call(t, h, "PUT", plafond, `{"plafond_centimes":300000}`, "If-Match", lu)
	t.Logf("B : plafond 3 000 €         If-Match %s → %d", lu, r.code)
	g := call(t, h, "GET", "/v1/contrats/H-1042", "")
	b, _ := json.Marshal(g.body["garanties"].([]any)[1].(map[string]any)["plafond_centimes"])
	t.Logf("B relit                     ETag %s, plafond %s centimes", g.hdr.Get("ETag"), b)
}
