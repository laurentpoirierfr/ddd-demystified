package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/httpapi"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/memory"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func serveur(t *testing.T) http.Handler {
	t.Helper()
	store := memory.NewStore()
	s := app.NewCouvertureService(store)
	ctx := context.Background()
	_, _ = s.Handle(ctx, "m1", apptest.Ouvert("H-1042"))
	_, _ = s.Handle(ctx, "m2", couverture.ContratClos{Numero: "H-1042", Fin: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), Le: time.Now()})
	_, _ = s.Handle(ctx, "m3", couverture.PlafondChange{Numero: "H-1042", Nature: "degat-des-eaux", Plafond: valeur.Euros(5000), Le: time.Now()})
	mux := http.NewServeMux()
	httpapi.New(mux, s, app.NewSinistreService(store, func() time.Time { return time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC) }), quiet)
	return mux
}

func send(t *testing.T, h http.Handler, method, path, body string) (int, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewBufferString(body)))
	var b map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &b)
	return w.Code, b
}

func TestSinistre(t *testing.T) {
	h := serveur(t)
	code, b := send(t, h, "POST", "/v1/sinistres", `{"contrat":"H-1042","nature":"degat-des-eaux","survenu_le":"2026-03-14","iban":"FR76 3000 6000 0112 3456 7890 189"}`)
	if code != 201 || b["etat"] != "en_expertise" || b["iban"] != "FR76 **** **** 0189" {
		t.Fatalf("%d %v", code, b)
	}
	n := b["numero"].(string)
	code, b = send(t, h, "POST", "/v1/sinistres/"+n+"/expertise", `{"dommages_centimes":345000}`)
	if code != 200 || b["etat"] != "reglement_demande" || b["indemnite_centimes"] != 315000.0 {
		t.Fatalf("%d %v", code, b)
	}
	if code, _ := send(t, h, "POST", "/v1/sinistres/"+n+"/expertise", `{"dommages_centimes":1}`); code != 409 {
		t.Errorf("deuxième expertise : %d", code)
	}
	if code, b := send(t, h, "POST", "/v1/sinistres", `{"contrat":"H-1042","nature":"vol","survenu_le":"2026-03-14","iban":"FR76 3000 6000 0112 3456 7890 198"}`); code != 422 {
		t.Errorf("IBAN faux : %d %v", code, b)
	}
	if code, b := send(t, h, "POST", "/v1/sinistres", `{"contrat":"H-9999","nature":"vol","survenu_le":"2026-03-14","iban":"FR76 3000 6000 0112 3456 7890 189"}`); code != 404 {
		t.Errorf("contrat inconnu : %d %v", code, b)
	}
}

func get(t *testing.T, h http.Handler, path string) (int, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w.Code, body
}

func TestLire(t *testing.T) {
	code, b := get(t, serveur(t), "/v1/couvertures/H-1042")
	if code != 200 || b["fin"] != "2026-12-31" || len(b["changements"].([]any)) != 3 {
		t.Errorf("%d %v", code, b)
	}
	if code, _ := get(t, serveur(t), "/v1/couvertures/H-9999"); code != 404 {
		t.Errorf("inconnu : %d", code)
	}
}

func TestVerifier(t *testing.T) {
	h := serveur(t)
	for _, c := range []struct {
		q       string
		couvert bool
	}{
		{"nature=degat-des-eaux&date=2026-03-10", true},
		{"nature=vol&date=2026-03-10", false},
		{"nature=incendie&date=2027-01-15", false},
	} {
		code, b := get(t, h, "/v1/couvertures/H-1042/verification?"+c.q)
		if code != 200 || b["couvert"] != c.couvert {
			t.Errorf("%s : %d %v", c.q, code, b)
		}
	}
	if code, _ := get(t, h, "/v1/couvertures/H-1042/verification?nature=vol"); code != 422 {
		t.Errorf("sans date : %d", code)
	}
}

// Le contrat versionné (api/openapi.yaml) doit être celui que génère le code.
func TestOpenAPISpec(t *testing.T) {
	spec, err := httpapi.New(http.NewServeMux(), nil, nil, quiet).OpenAPI().YAML()
	if err != nil {
		t.Fatal(err)
	}
	const path = "../../../api/openapi.yaml"
	if os.Getenv("UPDATE_OPENAPI") != "" {
		if err := os.WriteFile(path, spec, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	current, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(current, spec) {
		t.Errorf("api/openapi.yaml n'est plus à jour : lancer make openapi (%v)", err)
	}
}
