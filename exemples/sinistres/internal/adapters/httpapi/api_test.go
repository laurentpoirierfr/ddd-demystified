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
	"strings"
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
	httpapi.New(mux, s, app.NewSinistreService(store, func() time.Time { return time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC) }), tableauFixe{}, quiet)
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
	code, b = get(t, h, "/v1/sinistres?contrat=H-1042")
	if items, _ := b["items"].([]any); code != 200 || len(items) != 1 {
		t.Errorf("sinistres du contrat : %d %v", code, b)
	}
	if code, _ := get(t, h, "/v1/sinistres"); code != 422 {
		t.Errorf("sans contrat : %d", code)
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

// Le numéro de sinistre a au moins six chiffres, et davantage passé le
// millionième dossier (S-%06d) : la tempête du chapitre VIII.9 l'a dépassé,
// et les dossiers suivants se déclaraient sans pouvoir être relus.
func TestNumeroDeSinistre(t *testing.T) {
	h := serveur(t)
	for _, c := range []struct {
		numero string
		code   int
	}{
		{"S-000001", 404}, {"S-1000000", 404}, {"S-12345", 422}, {"S-12345678901", 422}, {"X-000001", 422},
	} {
		if code, b := get(t, h, "/v1/sinistres/"+c.numero); code != c.code {
			t.Errorf("%s : %d, attendu %d (%v)", c.numero, code, c.code, b)
		}
	}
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
	spec, err := httpapi.New(http.NewServeMux(), nil, nil, nil, quiet).OpenAPI().YAML()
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

// tableauFixe est un modèle de lecture figé : l'API le lit tel quel.
type tableauFixe struct{}

func (tableauFixe) Tableau(context.Context) (app.Tableau, error) {
	le := time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC)
	return app.Tableau{AJourAu: le, Evenements: 3,
		Compteurs: []app.Compteur{{Nature: "degat-des-eaux", Etat: "regle", Nombre: 2, Indemnites: valeur.Euros(1500)}},
		Escalades: []app.DossierTableau{{Numero: "S-000007", Contrat: "H-1042", Nature: "vol", Etat: "en_expertise", DeclareLe: le, DerniereAction: le}},
	}, nil
}

func (tableauFixe) DelaisExpertise(context.Context) ([]app.DelaiExpertise, error) {
	return []app.DelaiExpertise{{Mois: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), Dossiers: 4, Jours: 6.5}}, nil
}

func TestTableau(t *testing.T) {
	h := serveur(t)
	code, b := send(t, h, "GET", "/v1/tableau", "")
	c, _ := b["compteurs"].([]any)
	e, _ := b["escalades"].([]any)
	if code != 200 || b["a_jour_au"] != "2026-03-16T09:00:00Z" || len(c) != 1 || len(e) != 1 {
		t.Fatalf("%d %v", code, b)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/v1/tableau/delais-expertise", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"mois":"2026-03"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestIdempotencyKey(t *testing.T) {
	h := serveur(t)
	const declaration = `{"contrat":"H-1042","nature":"degat-des-eaux","survenu_le":"2026-03-14","iban":"FR76 3000 6000 0112 3456 7890 189"}`
	poster := func(cle, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/v1/sinistres", bytes.NewBufferString(body))
		if cle != "" {
			r.Header.Set("Idempotency-Key", cle)
		}
		h.ServeHTTP(w, r)
		return w
	}
	numero := func(w *httptest.ResponseRecorder) string {
		var b map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &b)
		n, _ := b["numero"].(string)
		return n
	}
	premier := poster("4f1c2a9e-0b7d-4c55-9e1a-6d2b8f3c7a10", declaration)
	second := poster("4f1c2a9e-0b7d-4c55-9e1a-6d2b8f3c7a10", declaration)
	if premier.Code != 201 || second.Code != 201 || numero(premier) != numero(second) {
		t.Fatalf("rejouée : %d %s, %d %s", premier.Code, numero(premier), second.Code, numero(second))
	}
	if premier.Header().Get("Idempotent-Replayed") != "" || second.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("en-tête : %q puis %q", premier.Header().Get("Idempotent-Replayed"), second.Header().Get("Idempotent-Replayed"))
	}
	autre := strings.Replace(declaration, "2026-03-14", "2026-03-15", 1)
	if w := poster("4f1c2a9e-0b7d-4c55-9e1a-6d2b8f3c7a10", autre); w.Code != 422 {
		t.Errorf("clé réutilisée : %d %s", w.Code, w.Body)
	}
	if w := poster("x", declaration); w.Code != 422 {
		t.Errorf("clé trop courte : %d", w.Code)
	}
	if a, b := numero(poster("", declaration)), numero(poster("", declaration)); a == b {
		t.Errorf("sans clé, deux dossiers attendus : %s %s", a, b)
	}
}

// Un refus du métier nomme la règle (type) et le champ en cause (location) :
// l'écran place le message à côté du bon champ sans lire le texte.
func TestRefusTypes(t *testing.T) {
	h := serveur(t)
	for _, c := range []struct{ corps, typ, location string }{
		{`{"contrat":"H-1042","nature":"vol","survenu_le":"2026-03-14","iban":"FR76 3000 6000 0112 3456 7890 198"}`,
			"urn:sinistres:regle:iban-invalide", "body.iban"},
		{`{"contrat":"H-1042","nature":"vol","survenu_le":"2099-01-01","iban":"FR76 3000 6000 0112 3456 7890 189"}`,
			"urn:sinistres:regle:survenu-dans-le-futur", "body.survenu_le"},
	} {
		code, b := send(t, h, "POST", "/v1/sinistres", c.corps)
		errs, _ := b["errors"].([]any)
		if code != 422 || b["type"] != c.typ || len(errs) != 1 || errs[0].(map[string]any)["location"] != c.location {
			t.Errorf("%d %v", code, b)
		}
	}
}
