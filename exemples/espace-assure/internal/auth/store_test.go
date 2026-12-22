package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Deux copies du BFF partagent leur magasin : la connexion commence sur
// l'une et revient sur l'autre, la session vaut pour les deux, et la
// déconnexion sur l'une ferme la session pour l'autre.
func TestDeuxCopies(t *testing.T) {
	f := nouveauFournisseur(t)
	magasin := NewMemoryStore()
	_, a, _ := nouveauBFFAvec(t, f, magasin)
	_, b, _ := nouveauBFFAvec(t, f, magasin)

	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/connexion?retour=/contrats", nil))
	loc, _ := url.Parse(w.Header().Get("Location"))
	f.mu.Lock()
	f.nonce = loc.Query().Get("nonce")
	f.mu.Unlock()
	retour := httptest.NewRecorder()
	b.ServeHTTP(retour, httptest.NewRequest(http.MethodGet, "/auth/retour?code=c1&state="+loc.Query().Get("state"), nil))
	if retour.Code != http.StatusFound || retour.Header().Get("Location") != "/contrats" {
		t.Fatalf("retour sur l'autre copie : %d %s", retour.Code, retour.Body)
	}
	moi := func(bff http.Handler) bool {
		w := httptest.NewRecorder()
		bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/api/moi", nil), retour))
		var m map[string]any
		_ = json.NewDecoder(w.Body).Decode(&m)
		return m["connecte"] == true
	}
	if !moi(a) || !moi(b) {
		t.Fatal("la session ne vaut pas pour les deux copies")
	}
	// Le même retour, rejoué sur la première copie : la connexion est déjà
	// terminée.
	w = httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/retour?code=c1&state="+loc.Query().Get("state"), nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("retour rejoué : %d", w.Code)
	}
	r := avecCookie(httptest.NewRequest(http.MethodPost, "/auth/deconnexion", nil), retour)
	r.Header.Set("Origin", origine)
	b.ServeHTTP(httptest.NewRecorder(), r)
	if moi(a) {
		t.Error("session encore ouverte sur l'autre copie après la déconnexion")
	}
}

// Le magasin ne voit ni l'identifiant de session ni les jetons.
func TestMagasinScelle(t *testing.T) {
	f := nouveauFournisseur(t)
	magasin := NewMemoryStore()
	_, bff, _ := nouveauBFFAvec(t, f, magasin)
	retour := connecter(t, f, bff, "/")
	var id string
	for _, c := range retour.Result().Cookies() {
		id = c.Value
	}
	magasin.mu.Lock()
	defer magasin.mu.Unlock()
	if len(magasin.entries) != 1 {
		t.Fatalf("entrées : %d, attendu 1 (la session ; la connexion est terminée)", len(magasin.entries))
	}
	for k, e := range magasin.entries {
		if !strings.HasPrefix(k, "session:") || strings.Contains(k, id) {
			t.Errorf("clé : %s", k)
		}
		if bytes.Contains(e.value, []byte("acces-")) || bytes.Contains(e.value, []byte(id)) {
			t.Error("le magasin voit le jeton ou l'identifiant en clair")
		}
	}
}

// Le magasin Valkey, dans un conteneur.
func TestValkey(t *testing.T) {
	if testing.Short() {
		t.Skip("conteneur Valkey")
	}
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "docker.io/valkey/valkey:9.0",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForLog("Ready to accept connections"),
		},
		Started: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })
	hote, _ := c.Host(ctx)
	port, _ := c.MappedPort(ctx, "6379")
	v, err := NewValkeyStore("valkey://" + hote + ":" + port.Port() + "/0")
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if err := v.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := v.Set(ctx, "k", []byte{0, 1, 2}, time.Second); err != nil {
		t.Fatal(err)
	}
	if b, err := v.Get(ctx, "k"); err != nil || !bytes.Equal(b, []byte{0, 1, 2}) {
		t.Errorf("Get : %v %v", b, err)
	}
	if b, err := v.Take(ctx, "k"); err != nil || b == nil {
		t.Errorf("Take : %v %v", b, err)
	}
	if b, err := v.Get(ctx, "k"); err != nil || b != nil {
		t.Errorf("après Take : %v %v", b, err)
	}
	_ = v.Set(ctx, "court", []byte("x"), 100*time.Millisecond)
	time.Sleep(300 * time.Millisecond)
	if b, err := v.Get(ctx, "court"); err != nil || b != nil {
		t.Errorf("après expiration : %v %v", b, err)
	}

	// Deux copies du BFF sur ce Valkey.
	f := nouveauFournisseur(t)
	_, a, _ := nouveauBFFAvec(t, f, v)
	_, b, _ := nouveauBFFAvec(t, f, v)
	retour := connecter(t, f, a, "/")
	w := httptest.NewRecorder()
	b.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/api/moi", nil), retour))
	if !strings.Contains(w.Body.String(), `"connecte":true`) {
		t.Errorf("session sur l'autre copie : %s", w.Body)
	}
}
