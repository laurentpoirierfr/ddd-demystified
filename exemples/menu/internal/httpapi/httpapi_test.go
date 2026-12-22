package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/httpapi"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/jeton"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/menu"
)

type entrees []menu.Entree

func (e entrees) De(_ context.Context, application string) ([]menu.Entree, error) {
	if application != "espace" {
		return nil, nil
	}
	return e, nil
}

// lecteur : « Bearer assure » est un assuré, tout autre jeton est faux.
type lecteur struct{}

func (lecteur) Lire(_ context.Context, a string) (jeton.Personne, error) {
	switch a {
	case "":
		return jeton.Personne{}, nil
	case "Bearer assure":
		return jeton.Personne{Connecte: true, Roles: []string{"assure"}}, nil
	}
	return jeton.Personne{}, jeton.ErrInvalide
}

var quiet = slog.New(slog.DiscardHandler)

func serveur() *http.ServeMux {
	mux := http.NewServeMux()
	httpapi.New(mux, entrees{
		{Chemin: "/", Libelle: "Accueil", Ordre: 10, Profils: []menu.Profil{menu.Anonyme, menu.Authentifie}},
		{Chemin: "/contrats", Libelle: "Mes contrats", Ordre: 20, Profils: []menu.Profil{menu.Assure}},
		{Chemin: "/devis", Libelle: "Demander un devis", Ordre: 50, Profils: []menu.Profil{menu.Anonyme}},
	}, lecteur{}, quiet)
	return mux
}

func appel(t *testing.T, chemin, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, chemin, nil)
	if authorization != "" {
		r.Header.Set("Authorization", authorization)
	}
	w := httptest.NewRecorder()
	serveur().ServeHTTP(w, r)
	return w
}

func chemins(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var b struct {
		Entrees []httpapi.EntreeDTO `json:"entrees"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	var cs []string
	for _, e := range b.Entrees {
		cs = append(cs, e.Chemin)
	}
	return strings.Join(cs, " ")
}

func TestMenu(t *testing.T) {
	if w := appel(t, "/v1/menu/espace", ""); w.Code != 200 || chemins(t, w) != "/ /devis" {
		t.Errorf("anonyme : %d %s", w.Code, w.Body)
	}
	w := appel(t, "/v1/menu/espace", "Bearer assure")
	if w.Code != 200 || chemins(t, w) != "/ /contrats" {
		t.Errorf("assuré : %d %s", w.Code, w.Body)
	}
	if w.Header().Get("Cache-Control") != "private, no-store" || w.Header().Get("Vary") != "Authorization" {
		t.Errorf("un menu propre à la personne se met en cache : %v", w.Header())
	}
	// Un jeton faux n'est pas un anonyme, et la réponse ne dit pas pourquoi.
	if w := appel(t, "/v1/menu/espace", "Bearer forge"); w.Code != 401 || strings.Contains(w.Body.String(), "forge") {
		t.Errorf("jeton faux : %d %s", w.Code, w.Body)
	}
	if w := appel(t, "/v1/menu/intranet", ""); w.Code != 404 {
		t.Errorf("application inconnue : %d", w.Code)
	}
	if w := appel(t, "/v1/menu/Espace%20x", ""); w.Code != 422 {
		t.Errorf("nom d'application invalide : %d", w.Code)
	}
}

func TestOpenAPISpec(t *testing.T) {
	spec, err := httpapi.New(http.NewServeMux(), entrees{}, lecteur{}, quiet).OpenAPI().YAML()
	if err != nil {
		t.Fatal(err)
	}
	const path = "../../api/openapi.yaml"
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
