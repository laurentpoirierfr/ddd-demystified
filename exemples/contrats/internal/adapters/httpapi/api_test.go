package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/httpapi"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/memory"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func newServer(t *testing.T, s httpapi.ContratService, log *slog.Logger) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	httpapi.New(mux, s, log)
	return mux
}

func serviceEnMemoire() *app.ContratService {
	return app.NewContratService(memory.NewStore(), time.Now)
}

type response struct {
	code int
	hdr  http.Header
	body map[string]any
}

func call(t *testing.T, h http.Handler, method, path, body string, hdr ...string) response {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	res := response{code: w.Code, hdr: w.Header()}
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &res.body); err != nil {
			t.Fatalf("%s %s : %v : %s", method, path, err, w.Body)
		}
	}
	return res
}

func souscription(numero string) string {
	return `{"numero":"` + numero + `","assure":{"nom":"Mme Martin","courriel":"martin@example.com"},
	"bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01",
	"garanties":[
	  {"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000},
	  {"nature":"degat-des-eaux","franchise":{"fixe_centimes":30000},"plafond_centimes":200000},
	  {"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":14000000}]}`
}

func TestSouscrireEtLire(t *testing.T) {
	h := newServer(t, serviceEnMemoire(), quiet)
	r := call(t, h, "POST", "/v1/contrats", souscription("H-1042"))
	if r.code != http.StatusCreated || r.body["statut"] != "en-cours" || r.body["version"] != 1.0 || r.hdr.Get("ETag") != `"1"` {
		t.Fatalf("%d %v %v", r.code, r.hdr, r.body)
	}
	if r.hdr.Get("Location") != "/v1/contrats/H-1042" {
		t.Errorf("Location %q", r.hdr.Get("Location"))
	}
	gs, _ := r.body["garanties"].([]any)
	if catnat, _ := gs[2].(map[string]any); catnat["franchise"].(map[string]any)["pourcent"] != 10.0 {
		t.Errorf("garanties %v", gs)
	}
	if g := call(t, h, "GET", "/v1/contrats/H-1042", ""); g.code != 200 || g.body["numero"] != "H-1042" || g.hdr.Get("ETag") != `"1"` {
		t.Errorf("lire : %d %v", g.code, g.body)
	}
	if r := call(t, h, "POST", "/v1/contrats", souscription("H-1042")); r.code != http.StatusConflict {
		t.Errorf("en double : %d %v", r.code, r.body)
	}
}

// champs renvoie la position de chaque erreur d'une réponse RFC 9457.
func champs(r response) []string {
	var locs []string
	errs, _ := r.body["errors"].([]any)
	for _, e := range errs {
		if m, ok := e.(map[string]any); ok {
			locs = append(locs, m["location"].(string))
		}
	}
	return locs
}

func TestValidation(t *testing.T) {
	h := newServer(t, serviceEnMemoire(), quiet)
	// Rejeté par le schéma (Huma), avant le domaine.
	r := call(t, h, "POST", "/v1/contrats", strings.Replace(strings.Replace(souscription("H-1042"),
		`"martin@example.com"`, `"pas un courriel"`, 1), `"nature":"vol"`, `"nature":"inondation"`, 1))
	locs := strings.Join(champs(r), " ")
	if r.code != http.StatusUnprocessableEntity || r.hdr.Get("Content-Type") != "application/problem+json" ||
		!strings.Contains(locs, "body.assure.courriel") {
		t.Errorf("schéma : %d %s %v", r.code, r.hdr.Get("Content-Type"), r.body)
	}
	// Accepté par le schéma, refusé par le domaine : un nom fait d'espaces.
	r = call(t, h, "POST", "/v1/contrats", strings.Replace(souscription("H-1042"), `"Mme Martin"`, `"   "`, 1))
	if r.code != http.StatusUnprocessableEntity || strings.Join(champs(r), " ") != "body.assure.nom" {
		t.Errorf("domaine : %d %v", r.code, r.body)
	}
}

// Une demande bien formée qu'une règle du contrat refuse : 409, et le
// message de la règle.
func TestRegle(t *testing.T) {
	h := newServer(t, serviceEnMemoire(), quiet)
	call(t, h, "POST", "/v1/contrats", souscription("H-1042"))
	r := call(t, h, "DELETE", "/v1/contrats/H-1042/garanties/catastrophe-naturelle", "")
	if r.code != http.StatusConflict || !strings.Contains(r.body["detail"].(string), "catastrophe naturelle") {
		t.Errorf("%d %v", r.code, r.body)
	}
}

func TestIntrouvable(t *testing.T) {
	h := newServer(t, serviceEnMemoire(), quiet)
	if r := call(t, h, "GET", "/v1/contrats/H-9999", ""); r.code != 404 || r.body["detail"] != "contrat introuvable" {
		t.Errorf("%d %v", r.code, r.body)
	}
	if r := call(t, h, "GET", "/v1/contrats/pas-un-numero", ""); r.code != http.StatusUnprocessableEntity {
		t.Errorf("numéro invalide : %d %v", r.code, r.body)
	}
}

func TestCommandes(t *testing.T) {
	h := newServer(t, serviceEnMemoire(), quiet)
	call(t, h, "POST", "/v1/contrats", souscription("H-1042"))
	for i, c := range []struct{ method, path, body string }{
		{"POST", "/v1/contrats/H-1042/garanties", `{"nature":"vol","franchise":{"fixe_centimes":30000},"plafond_centimes":800000}`},
		{"PUT", "/v1/contrats/H-1042/garanties/degat-des-eaux/plafond", `{"plafond_centimes":500000}`},
		{"POST", "/v1/contrats/H-1042/changement-de-bien", `{"adresse":"3 quai des Chartrons, Bordeaux","valeur_centimes":32000000}`},
		{"DELETE", "/v1/contrats/H-1042/garanties/vol", ""},
		{"POST", "/v1/contrats/H-1042/resiliation", `{"fin":"2026-12-31","motif":"Vente du logement"}`},
	} {
		r := call(t, h, c.method, c.path, c.body)
		if r.code != 200 || r.body["version"] != float64(i+2) {
			t.Fatalf("%s %s : %d %v", c.method, c.path, r.code, r.body)
		}
	}
	r := call(t, h, "GET", "/v1/contrats/H-1042", "")
	if r.body["statut"] != "resilie" || r.body["fin"] != "2026-12-31" || r.body["bien"].(map[string]any)["adresse"] != "3 quai des Chartrons, Bordeaux" {
		t.Errorf("%v", r.body)
	}
	if r := call(t, h, "DELETE", "/v1/contrats/H-1042/garanties/degat-des-eaux", ""); r.code != http.StatusConflict {
		t.Errorf("après résiliation : %d %v", r.code, r.body)
	}
}

// If-Match : une demande fondée sur une version dépassée est refusée (412).
func TestIfMatch(t *testing.T) {
	h := newServer(t, serviceEnMemoire(), quiet)
	etag := call(t, h, "POST", "/v1/contrats", souscription("H-1042")).hdr.Get("ETag")
	plafond := "/v1/contrats/H-1042/garanties/degat-des-eaux/plafond"
	r := call(t, h, "PUT", plafond, `{"plafond_centimes":500000}`, "If-Match", etag)
	if r.code != 200 || r.hdr.Get("ETag") != `"2"` {
		t.Fatalf("%d %v", r.code, r.body)
	}
	if r := call(t, h, "PUT", plafond, `{"plafond_centimes":300000}`, "If-Match", etag); r.code != http.StatusPreconditionFailed {
		t.Errorf("version dépassée : %d %v", r.code, r.body)
	}
	if r := call(t, h, "PUT", plafond, `{"plafond_centimes":300000}`, "If-Match", "pas un etag"); r.code != http.StatusBadRequest {
		t.Errorf("ETag mal formé : %d %v", r.code, r.body)
	}
}

func TestLister(t *testing.T) {
	h := newServer(t, serviceEnMemoire(), quiet)
	nums := []string{"H-1001", "H-1002", "H-1003", "H-1004", "H-1005"}
	for _, n := range nums {
		call(t, h, "POST", "/v1/contrats", souscription(n))
	}
	var vus []string
	path := "/v1/contrats?limite=2"
	for range 10 {
		r := call(t, h, "GET", path, "")
		if r.code != 200 {
			t.Fatalf("%d %v", r.code, r.body)
		}
		for _, it := range r.body["contrats"].([]any) {
			vus = append(vus, it.(map[string]any)["numero"].(string))
		}
		suivant, ok := r.body["suivant"].(string)
		if !ok {
			break
		}
		path = "/v1/contrats?limite=2&apres=" + suivant
	}
	if strings.Join(vus, ",") != strings.Join(nums, ",") {
		t.Errorf("pagination : %v", vus)
	}
	for _, q := range []string{"limite=0", "limite=101", "courriel=x"} {
		if r := call(t, h, "GET", "/v1/contrats?"+q, ""); r.code != http.StatusUnprocessableEntity {
			t.Errorf("%s : %d", q, r.code)
		}
	}
}

// enPanne simule une base en panne ou une modification concurrente.
type enPanne struct {
	httpapi.ContratService
	err error
}

func (p enPanne) Modifier(context.Context, contrat.Numero, *int, app.Commande) (*contrat.Contrat, error) {
	return nil, p.err
}

func TestConflitEtErreurInterne(t *testing.T) {
	path := "/v1/contrats/H-1042/resiliation"
	body := `{"fin":"2026-12-31"}`
	if r := call(t, newServer(t, enPanne{err: app.ErrConflit}, quiet), "POST", path, body); r.code != http.StatusConflict {
		t.Errorf("conflit : %d", r.code)
	}
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	r := call(t, newServer(t, enPanne{err: errors.New("pq: password authentication failed for user admin")}, log), "POST", path, body)
	if r.code != 500 || r.body["detail"] != "erreur interne" {
		t.Errorf("%d %v", r.code, r.body)
	}
	// Le détail reste dans le journal, jamais dans la réponse.
	if !strings.Contains(logs.String(), "password authentication failed") {
		t.Errorf("journal : %s", logs.String())
	}
}

// Le contrat versionné (api/openapi.yaml) doit être celui que génère le code.
// make openapi le régénère.
func TestOpenAPISpec(t *testing.T) {
	mux := http.NewServeMux()
	api := httpapi.New(mux, nil, quiet)
	httpapi.EnregistrerDevis(api, nil, quiet)
	spec, err := api.OpenAPI().YAML()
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
