package httpapi_test

// Les tests du chapitre V.9 : le devis par l'API, sans compte ; son
// explication après une correction de grille ; la correction, réservée aux
// gestionnaires.

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/httpapi"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/memory"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/tarif"
)

const prospect = `{"maison":false,"surface":92,"zone":3,"residence_principale":true,"serrure_3_points":true,"options":["vol","bris-de-glace"]}`

func serveurDeDevis(t *testing.T, h *horloge) http.Handler {
	t.Helper()
	store := memory.NewStore()
	devis := app.NewDevisService(store, h.maintenant, func() string { return uuid.Must(uuid.NewV7()).String() }).ExigerAutorisation()
	if _, err := devis.Amorcer(context.Background(), tarif.Reference()); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	api := httpapi.New(mux, app.NewContratService(store, h.maintenant), quiet)
	httpapi.EnregistrerDevis(api, devis, quiet)
	return httpapi.Identite(mux)
}

func enResume(r response) string {
	if r.code >= 300 {
		return probleme(r)
	}
	b := r.body
	if d, ok := b["devis"].(map[string]any); ok {
		return fmt.Sprintf("%d — %v : refaite %v centimes, à l'identique %v ; aujourd'hui %v, %v centimes",
			r.code, d["grille"], b["refait_centimes"], b["a_l_identique"], b["grille_aujourdhui"], b["prime_aujourdhui_centimes"])
	}
	if lignes, ok := b["lignes"].([]any); ok {
		return fmt.Sprintf("%d — %v, prime %v centimes, %d lignes, expire le %v", r.code, b["grille"], b["prime_centimes"], len(lignes), b["expire_le"])
	}
	if ref, ok := b["ref"]; ok {
		return fmt.Sprintf("%d — %v publiée le %v", r.code, ref, b["publiee_le"])
	}
	return fmt.Sprint(r.code)
}

func TestLeDevisParLAPI(t *testing.T) {
	h := &horloge{t: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)}
	srv := serveurDeDevis(t, h)
	gestionnaire := []string{"X-Forwarded-User", "g-1", "X-Forwarded-Preferred-Username", "bruno", "X-Forwarded-Groups", "gestionnaire"}
	correction := `{"depuis":"2027-01-01","motif":"zone 3 : 135 % et non 140 %","parametres":{"centimes_m2_maison":218,
		"centimes_m2_appart":166,"zones":{"1":100,"2":115,"3":135},"par_sinistre":15,"secondaire":20,
		"option_vol_centimes":4800,"option_bris_centimes":2500,"minimum_centimes":12500}}`

	t.Log("le 20/12/2026, sans compte :")
	r := call(t, srv, "POST", "/v1/devis", `{"risque":`+prospect+`,"effet":"2027-01-01"}`)
	id, _ := r.body["id"].(string)
	t.Logf("  POST /v1/devis, appartement 92 m² en zone 3 → %s", enResume(r))
	r = call(t, srv, "POST", "/v1/devis", `{"risque":{"surface":60,"zone":1,"inondable":true,"residence_principale":false,"options":["vol"]},"effet":"2027-01-01"}`)
	t.Logf("  POST /v1/devis, secondaire inondable    → %s", enResume(r))
	r = call(t, srv, "POST", "/v1/devis", `{"risque":{"surface":60,"zone":4,"residence_principale":true},"effet":"2027-01-01"}`)
	t.Logf("  POST /v1/devis, zone 4                  → %s", enResume(r))

	h.t = time.Date(2027, 1, 5, 14, 0, 0, 0, time.UTC)
	t.Log("le 05/01/2027, la correction de la grille 2027 :")
	t.Logf("  sans compte                → %s", enResume(call(t, srv, "POST", "/v1/grilles/corrections", correction)))
	t.Logf("  par un gestionnaire        → %s", enResume(call(t, srv, "POST", "/v1/grilles/corrections", correction, gestionnaire...)))

	h.t = time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	t.Log("le 10/01/2027 :")
	t.Logf("  GET /v1/devis/{id}/explication → %s", enResume(call(t, srv, "GET", "/v1/devis/"+id+"/explication", "")))
	t.Logf("  GET /v1/devis/{autre id}       → %s", enResume(call(t, srv, "GET", "/v1/devis/"+uuid.NewString(), "")))
	t.Logf("  GET /v1/grilles, sans compte    → %s", enResume(call(t, srv, "GET", "/v1/grilles", "")))
	g := call(t, srv, "GET", "/v1/grilles", "", gestionnaire...)
	for _, x := range g.body["grilles"].([]any) {
		x := x.(map[string]any)
		t.Logf("  GET /v1/grilles, gestionnaire : %v, depuis le %v, « %v »", x["ref"], x["depuis"], x["motif"])
	}
}
