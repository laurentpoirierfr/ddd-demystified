package httpapi_test

// Les tests du chapitre V.8 : les avenants datés par l'API, et la question
// de Sinistres, « quelles garanties couvraient ce contrat le jour du
// sinistre ? ». Ils journalisent les échanges (go test -v).

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/memory"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
)

// horloge rend l'instant qu'on lui a donné : le test fait passer les jours.
type horloge struct{ t time.Time }

func (h *horloge) maintenant() time.Time { return h.t }

// enBref résume une couverture : couvert ou non, et le plafond dégât des
// eaux.
func enBref(r response) string {
	if r.code != 200 {
		return probleme(r)
	}
	s := fmt.Sprintf("couvert %v", r.body["couvert"])
	if raison, ok := r.body["raison"].(string); ok {
		s += " (" + raison + ")"
	}
	gs, _ := r.body["garanties"].([]any)
	for _, g := range gs {
		if g := g.(map[string]any); g["nature"] == "degat-des-eaux" {
			b, _ := json.Marshal(g["plafond_centimes"])
			s += ", dégât des eaux " + string(b) + " centimes"
		}
	}
	return s
}

func TestLesAvenantsDatesParLAPI(t *testing.T) {
	store := memory.NewStore()
	h := &horloge{t: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	srv := newServer(t, app.NewContratService(store, h.maintenant), quiet)
	call(t, srv, "POST", "/v1/contrats", souscription("H-1042"))
	vus := len(store.Evenements())
	for _, c := range []struct {
		le                 time.Time
		method, path, body string
	}{
		{time.Date(2026, 4, 5, 10, 0, 0, 0, time.UTC), "PUT", "/v1/contrats/H-1042/garanties/degat-des-eaux/plafond",
			`{"plafond_centimes":500000,"effet":"2026-03-01"}`},
		{time.Date(2026, 5, 2, 9, 0, 0, 0, time.UTC), "POST", "/v1/contrats/H-1042/suspension",
			`{"effet":"2026-05-01","motif":"Prime impayée"}`},
		{time.Date(2026, 5, 20, 15, 0, 0, 0, time.UTC), "POST", "/v1/contrats/H-1042/remise-en-vigueur",
			`{"effet":"2026-05-20"}`},
		{time.Date(2026, 5, 20, 16, 0, 0, 0, time.UTC), "PUT", "/v1/contrats/H-1042/garanties/degat-des-eaux/plafond",
			`{"plafond_centimes":600000,"effet":"2026-06-01"}`},
	} {
		h.t = c.le
		r := call(t, srv, c.method, c.path, c.body)
		t.Logf("le %s  %-4s %s", c.le.Format("02/01"), c.method, strings.TrimPrefix(c.path, "/v1/contrats/H-1042"))
		t.Logf("           %s", c.body)
		if r.code != 200 {
			t.Logf("           → %s", probleme(r))
			continue
		}
		evs := store.Evenements()
		var types []string
		for _, e := range evs[vus:] {
			types = append(types, e.Type())
		}
		vus = len(evs)
		t.Logf("           → %d, %s", r.code, strings.Join(types, " + "))
	}
	t.Log("la couverture, demandée le 25/05 :")
	h.t = time.Date(2026, 5, 25, 9, 0, 0, 0, time.UTC)
	for _, q := range []string{
		"jour=2026-03-10&connu_le=2026-03-20T12:00:00Z",
		"jour=2026-03-10",
		"jour=2026-05-12",
		"jour=2026-05-25",
		"jour=2025-12-31",
	} {
		r := call(t, srv, "GET", "/v1/contrats/H-1042/couverture?"+q, "")
		t.Logf("  ?%-46s %s", q, enBref(r))
	}
}
