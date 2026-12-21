package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

// fauxFournisseur est un fournisseur OpenID Connect minimal : découverte,
// clés publiques, et un point d'échange qui signe de vrais jetons RS256.
type fauxFournisseur struct {
	*httptest.Server
	cle      *rsa.PrivateKey
	mu       sync.Mutex
	nonce    string
	echanges []url.Values // les requêtes reçues par /token
	duree    int          // expires_in du jeton d'accès, en secondes
}

func nouveauFournisseur(t *testing.T) *fauxFournisseur {
	t.Helper()
	cle, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fauxFournisseur{cle: cle, duree: 300}
	mux := http.NewServeMux()
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": f.URL, "authorization_endpoint": f.URL + "/auth", "token_endpoint": f.URL + "/token",
			"jwks_uri": f.URL + "/jwks", "end_session_endpoint": f.URL + "/logout",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &cle.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		f.mu.Lock()
		f.echanges = append(f.echanges, r.PostForm)
		n, duree := len(f.echanges), f.duree
		nonce := f.nonce
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "acces-" + string(rune('0'+n)), "token_type": "Bearer", "expires_in": duree,
			"refresh_token": "rafraichir", "id_token": f.signer(t, nonce),
		})
	})
	return f
}

func (f *fauxFournisseur) signer(t *testing.T, nonce string) string {
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: f.cle}, (&jose.SignerOptions{}).WithHeader("kid", "k1"))
	if err != nil {
		t.Fatal(err)
	}
	claims, _ := json.Marshal(map[string]any{
		"iss": f.URL, "aud": "espace-assure", "sub": "u-martin", "nonce": nonce,
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "name": "Claire Martin",
	})
	jws, err := s.Sign(claims)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := jws.CompactSerialize()
	return c
}

const origine = "https://espace.example"

func nouveauBFF(t *testing.T, f *fauxFournisseur) (*Auth, http.Handler, *[]string) {
	t.Helper()
	a, err := New(t.Context(), Options{
		Issuer: f.URL, ClientID: "espace-assure", ClientSecret: "secret", RedirectURL: origine + "/auth/retour",
		Scopes: []string{"openid"}, CookieSecure: true, SessionTTL: time.Hour, Log: slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	// Le « backend » note l'en-tête Authorization que Transport lui joint.
	var vus []string
	backend := Transport(roundTripper(func(r *http.Request) (*http.Response, error) {
		vus = append(vus, r.Header.Get("Authorization"))
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}")), Header: http.Header{}}, nil
	}))
	mux := http.NewServeMux()
	a.Register(mux)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://contrats/v1/contrats", nil)
		resp, err := backend.RoundTrip(req)
		if err != nil {
			t.Error(err)
			return
		}
		_ = resp.Body.Close()
	})
	mux.HandleFunc("/", func(http.ResponseWriter, *http.Request) {})
	return a, a.Protect(mux), &vus
}

// connecter joue le flux complet : /auth/connexion, puis le retour du
// fournisseur avec un code. Rend la réponse du retour.
func connecter(t *testing.T, f *fauxFournisseur, bff http.Handler, retour string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	bff.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/connexion?retour="+url.QueryEscape(retour), nil))
	if w.Code != http.StatusFound {
		t.Fatalf("connexion : %d", w.Code)
	}
	loc, _ := url.Parse(w.Header().Get("Location"))
	q := loc.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		t.Errorf("connexion sans PKCE : %s", loc)
	}
	f.mu.Lock()
	f.nonce = q.Get("nonce")
	f.mu.Unlock()
	w = httptest.NewRecorder()
	bff.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/retour?code=c1&state="+q.Get("state"), nil))
	return w
}

func avecCookie(r *http.Request, w *httptest.ResponseRecorder) *http.Request {
	for _, c := range w.Result().Cookies() {
		r.AddCookie(c)
	}
	return r
}

func TestConnexion(t *testing.T) {
	f := nouveauFournisseur(t)
	_, bff, vus := nouveauBFF(t, f)
	retour := connecter(t, f, bff, "/contrats/H-1042")
	if retour.Code != http.StatusFound || retour.Header().Get("Location") != "/contrats/H-1042" {
		t.Fatalf("retour : %d vers %q", retour.Code, retour.Header().Get("Location"))
	}
	c := retour.Result().Cookies()
	if len(c) != 1 || c[0].Name != "__Host-espace_session" || !c[0].HttpOnly || !c[0].Secure || c[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie de session : %+v", c)
	}
	if strings.Contains(retour.Body.String()+c[0].Value, "acces-") {
		t.Error("le jeton d'accès est parti vers le navigateur")
	}
	if v := f.echanges[0].Get("code_verifier"); v == "" {
		t.Error("l'échange du code ne prouve pas PKCE")
	}

	w := httptest.NewRecorder()
	bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/api/moi", nil), retour))
	if !strings.Contains(w.Body.String(), `"nom":"Claire Martin"`) {
		t.Errorf("/api/moi : %s", w.Body)
	}
	w = httptest.NewRecorder()
	bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/api/espace/H-1042", nil), retour))
	if w.Code != 200 || len(*vus) != 1 || (*vus)[0] != "Bearer acces-1" {
		t.Errorf("appel du backend : %d, Authorization %q", w.Code, *vus)
	}
}

func TestSansSession(t *testing.T) {
	f := nouveauFournisseur(t)
	_, bff, vus := nouveauBFF(t, f)
	for _, c := range []struct {
		requete *http.Request
		code    int
	}{
		{httptest.NewRequest(http.MethodGet, "/api/espace/H-1042", nil), 401},
		{httptest.NewRequest(http.MethodPost, "/api/espace/H-1042/sinistres", strings.NewReader("{}")), 401},
		{httptest.NewRequest(http.MethodGet, "/api/moi", nil), 200},
		{httptest.NewRequest(http.MethodGet, "/contrats/H-1042", nil), 200}, // l'application elle-même
	} {
		w := httptest.NewRecorder()
		c.requete.AddCookie(&http.Cookie{Name: "__Host-espace_session", Value: "devine"})
		bff.ServeHTTP(w, c.requete)
		if w.Code != c.code {
			t.Errorf("%s %s : %d, attendu %d", c.requete.Method, c.requete.URL.Path, w.Code, c.code)
		}
	}
	if len(*vus) != 0 {
		t.Errorf("un backend a été appelé sans session : %q", *vus)
	}
}

func TestEcritureVenueDAilleurs(t *testing.T) {
	f := nouveauFournisseur(t)
	_, bff, vus := nouveauBFF(t, f)
	retour := connecter(t, f, bff, "/")
	for origin, code := range map[string]int{"https://pirate.example": 403, "": 403, origine: 200} {
		r := avecCookie(httptest.NewRequest(http.MethodPost, "/api/espace/H-1042/sinistres", strings.NewReader("{}")), retour)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		bff.ServeHTTP(w, r)
		if w.Code != code {
			t.Errorf("POST depuis %q : %d, attendu %d", origin, w.Code, code)
		}
	}
	if len(*vus) != 1 {
		t.Errorf("appels du backend : %d, attendu 1", len(*vus))
	}
}

func TestJetonRenouvele(t *testing.T) {
	f := nouveauFournisseur(t)
	f.duree = 1 // expiré tout de suite : oauth2 renouvelle 10 s avant l'échéance
	_, bff, vus := nouveauBFF(t, f)
	retour := connecter(t, f, bff, "/")
	w := httptest.NewRecorder()
	bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/api/espace/H-1042", nil), retour))
	if len(f.echanges) != 2 || f.echanges[1].Get("grant_type") != "refresh_token" {
		t.Fatalf("échanges : %v", f.echanges)
	}
	if (*vus)[0] != "Bearer acces-2" {
		t.Errorf("Authorization : %q, attendu le jeton renouvelé", (*vus)[0])
	}
}

func TestRetourSeulementDansLApplication(t *testing.T) {
	f := nouveauFournisseur(t)
	_, bff, _ := nouveauBFF(t, f)
	for _, retour := range []string{"//pirate.example/", "https://pirate.example/", `/\pirate.example`, ""} {
		if loc := connecter(t, f, bff, retour).Header().Get("Location"); loc != "/" {
			t.Errorf("retour=%q : redirigé vers %q", retour, loc)
		}
	}
}

func TestRetourInconnu(t *testing.T) {
	f := nouveauFournisseur(t)
	_, bff, _ := nouveauBFF(t, f)
	w := httptest.NewRecorder()
	bff.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/retour?code=c1&state=invente", nil))
	if w.Code != http.StatusBadRequest || len(w.Result().Cookies()) != 0 {
		t.Errorf("retour inventé : %d, cookies %v", w.Code, w.Result().Cookies())
	}
}

func TestDeconnexion(t *testing.T) {
	f := nouveauFournisseur(t)
	_, bff, _ := nouveauBFF(t, f)
	retour := connecter(t, f, bff, "/")
	r := avecCookie(httptest.NewRequest(http.MethodPost, "/auth/deconnexion", nil), retour)
	r.Header.Set("Origin", origine)
	w := httptest.NewRecorder()
	bff.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), f.URL+"/logout?id_token_hint=") {
		t.Errorf("déconnexion : %s", w.Body)
	}
	w = httptest.NewRecorder()
	bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/api/espace/H-1042", nil), retour))
	if w.Code != 401 {
		t.Errorf("après déconnexion : %d, attendu 401", w.Code)
	}
}
