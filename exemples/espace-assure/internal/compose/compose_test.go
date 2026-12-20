package compose

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// Des réponses comme celles de Contrats et de Sinistres, champs internes
// compris : le test vérifie qu'ils ne sortent pas du BFF.
const (
	contratH1042 = `{"numero":"H-1042","assure":{"nom":"Mme Martin","courriel":"martin@example.com"},
		"bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01","statut":"en-cours",
		"garanties":[{"nature":"degat-des-eaux","franchise":{"fixe_centimes":30000},"plafond_centimes":200000}],
		"version":3,"souscrit_le":"2026-01-01T09:00:00Z","modifie_le":"2026-03-01T10:00:00Z"}`
	sinistreS1 = `{"numero":"S-000001","contrat":"H-1042","nature":"degat-des-eaux","survenu_le":"2026-03-14","etat":"regle",
		"indemnite_centimes":170000,"iban":"FR76 **** **** 0189","escalade":true,"version":4,
		"historique":[{"le":"2026-03-16T09:00:00Z","quoi":"déclaration"},{"le":"2026-03-20T10:00:00Z","quoi":"règlement effectué"}]}`
)

func fixe(code int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}
}

func backend(t *testing.T, name string, h http.Handler, path string, timeout time.Duration) Backend {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL + path)
	return Backend{Name: name, URL: u, Timeout: timeout}
}

func newMux(contrats, sinistres Backend) *http.ServeMux {
	mux := http.NewServeMux()
	New(contrats, sinistres, http.DefaultTransport, quiet).Register(mux)
	return mux
}

func call(t *testing.T, h http.Handler, method, path, body string) (int, string) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w.Code, w.Body.String()
}

func TestEspace(t *testing.T) {
	var vu string
	sinistres := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vu = r.URL.RawQuery
		fixe(200, `{"items":[`+sinistreS1+`]}`)(w, r)
	})
	mux := newMux(backend(t, "contrats", fixe(200, contratH1042), "/v1/contrats", time.Second),
		backend(t, "sinistres", sinistres, "/v1/sinistres", time.Second))
	code, body := call(t, mux, "GET", "/api/espace/H-1042", "")
	var e Espace
	if err := json.Unmarshal([]byte(body), &e); err != nil || code != 200 {
		t.Fatalf("%d %v %s", code, err, body)
	}
	if vu != "contrat=H-1042" || e.Partial || e.Contrat.Titulaire != "Mme Martin" || len(e.Sinistres) != 1 ||
		e.Sinistres[0].Etat != "regle" || !e.Sinistres[0].Depuis.Equal(time.Date(2026, 3, 20, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("%+v", e)
	}
	for _, interne := range []string{"courriel", "valeur_centimes", "version", "iban", "escalade", "historique"} {
		if strings.Contains(body, interne) {
			t.Errorf("%s sort du BFF : %s", interne, body)
		}
	}
}

// Sans Sinistres, l'espace s'affiche, sans les dossiers ; sans Contrats, il
// n'y a pas d'espace.
func TestEspaceDegrade(t *testing.T) {
	contrats := backend(t, "contrats", fixe(200, contratH1042), "/v1/contrats", time.Second)
	enPanne := backend(t, "sinistres", fixe(500, `{}`), "/v1/sinistres", time.Second)
	code, body := call(t, newMux(contrats, enPanne), "GET", "/api/espace/H-1042", "")
	var e Espace
	_ = json.Unmarshal([]byte(body), &e)
	if code != 200 || !e.Partial || e.Sinistres != nil || len(e.Warnings) != 1 || e.Warnings[0] != "backend sinistres answered 500" {
		t.Errorf("%d %s", code, body)
	}
	lent := backend(t, "contrats", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}), "/v1/contrats", 50*time.Millisecond)
	code, body = call(t, newMux(lent, enPanne), "GET", "/api/espace/H-1042", "")
	if code != 504 || strings.Contains(body, "127.0.0.1") {
		t.Errorf("%d %s", code, body)
	}
	if code, _ := call(t, newMux(contrats, enPanne), "GET", "/api/espace/x", ""); code != 404 {
		t.Errorf("numéro invalide : %d", code)
	}
}

func TestDeclarer(t *testing.T) {
	var recu map[string]any
	sinistres := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&recu)
		if recu["iban"] == "faux" {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(422)
			_, _ = io.WriteString(w, `{"title":"Unprocessable Entity","status":422,"detail":"IBAN invalide"}`)
			return
		}
		fixe(201, sinistreS1)(w, r)
	})
	mux := newMux(backend(t, "contrats", fixe(200, contratH1042), "/v1/contrats", time.Second),
		backend(t, "sinistres", sinistres, "/v1/sinistres", time.Second))
	code, body := call(t, mux, "POST", "/api/espace/H-1042/sinistres", `{"nature":"degat-des-eaux","survenu_le":"2026-03-14","iban":"FR76"}`)
	if code != 201 || recu["contrat"] != "H-1042" || strings.Contains(body, "iban") {
		t.Errorf("%d %v %s", code, recu, body)
	}
	if code, body := call(t, mux, "POST", "/api/espace/H-1042/sinistres", `{"nature":"vol","survenu_le":"2026-03-14","iban":"faux"}`); code != 422 || !strings.Contains(body, "IBAN invalide") {
		t.Errorf("refus du métier : %d %s", code, body)
	}
	// Un champ de plus que ce que l'écran saisit est refusé, avant tout appel.
	recu = nil
	if code, _ := call(t, mux, "POST", "/api/espace/H-1042/sinistres", `{"nature":"vol","contrat":"H-9999"}`); code != 400 || recu != nil {
		t.Errorf("champ glissé : %d %v", code, recu)
	}
}
