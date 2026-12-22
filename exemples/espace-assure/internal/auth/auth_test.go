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
	saisie   time.Time    // auth_time : quand le mot de passe a été saisi (zéro : maintenant)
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
		nonce, saisie := f.nonce, f.saisie
		f.mu.Unlock()
		if saisie.IsZero() {
			saisie = time.Now()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "acces-" + string(rune('0'+n)), "token_type": "Bearer", "expires_in": duree,
			"refresh_token": "rafraichir", "id_token": f.signer(t, nonce, saisie),
		})
	})
	return f
}

func (f *fauxFournisseur) signer(t *testing.T, nonce string, saisie time.Time) string {
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: f.cle}, (&jose.SignerOptions{}).WithHeader("kid", "k1"))
	if err != nil {
		t.Fatal(err)
	}
	claims, _ := json.Marshal(map[string]any{
		"iss": f.URL, "aud": "espace-assure", "sub": "u-martin", "nonce": nonce,
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "name": "Claire Martin",
		"auth_time": saisie.Unix(),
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
	return nouveauBFFAvec(t, f, nil)
}

// nouveauBFFAvec : une copie du BFF qui range ses sessions dans store (en
// mémoire, à elle seule, si nil).
func nouveauBFFAvec(t *testing.T, f *fauxFournisseur, store Store) (*Auth, http.Handler, *[]string) {
	t.Helper()
	a, err := New(t.Context(), Options{
		Store:  store,
		Issuer: f.URL, ClientID: "espace-assure", ClientSecret: "secret", RedirectURL: origine + "/auth/retour",
		Scopes: []string{"openid"}, CookieSecure: true, SessionTTL: time.Hour, Log: slog.New(slog.DiscardHandler),
		Sensitive: []string{"PUT /api/espace/*/sinistres/*/coordonnees"}, Recent: 5 * time.Minute,
		Anonymous: []string{"/api/menu"},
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

// Le menu s'ouvre sans session, en lecture seulement : l'anonyme a son
// menu ; avec une session, le jeton suit comme ailleurs (chapitre VII.7).
func TestRouteAnonyme(t *testing.T) {
	f := nouveauFournisseur(t)
	_, bff, vus := nouveauBFF(t, f)
	for _, c := range []struct {
		methode, chemin string
		code            int
	}{
		{http.MethodGet, "/api/menu/espace", 200},
		{http.MethodGet, "/api/menu", 200},
		{http.MethodPost, "/api/menu/espace", 401}, // une écriture demande une session
		{http.MethodGet, "/api/menuiserie", 401},   // un préfixe, pas un début de mot
	} {
		w := httptest.NewRecorder()
		bff.ServeHTTP(w, httptest.NewRequest(c.methode, c.chemin, nil))
		if w.Code != c.code {
			t.Errorf("%s %s : %d, attendu %d", c.methode, c.chemin, w.Code, c.code)
		}
	}
	if len(*vus) != 2 || (*vus)[0] != "" || (*vus)[1] != "" {
		t.Fatalf("l'anonyme : Authorization %q", *vus)
	}
	retour := connecter(t, f, bff, "/")
	w := httptest.NewRecorder()
	bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/api/menu/espace", nil), retour))
	if w.Code != 200 || (*vus)[2] != "Bearer acces-1" {
		t.Errorf("avec une session : %d, Authorization %q", w.Code, *vus)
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

// Changer l'IBAN de l'indemnité (exigence E2) : une session ouverte depuis
// dix minutes ne suffit pas ; la personne confirme son identité, et le
// BFF vérifie qu'elle a vraiment ressaisi son mot de passe.
func TestGesteSensible(t *testing.T) {
	f := nouveauFournisseur(t)
	f.saisie = time.Now().Add(-10 * time.Minute)
	_, bff, vus := nouveauBFF(t, f)
	ancien := connecter(t, f, bff, "/")

	rectifier := func(session *httptest.ResponseRecorder, chemin string) *httptest.ResponseRecorder {
		r := avecCookie(httptest.NewRequest(http.MethodPut, chemin, strings.NewReader("{}")), session)
		r.Header.Set("Origin", origine)
		w := httptest.NewRecorder()
		bff.ServeHTTP(w, r)
		return w
	}
	for _, chemin := range []string{"/api/espace/H-1042/sinistres/S-000001/coordonnees", "/api/espace/H-1042/sinistres/S-000001/./coordonnees"} {
		w := rectifier(ancien, chemin)
		var p map[string]any
		_ = json.NewDecoder(w.Body).Decode(&p)
		if w.Code != http.StatusUnauthorized || p["type"] != TypeReauth {
			t.Errorf("%s, mot de passe saisi il y a 10 min : %d %v", chemin, w.Code, p)
		}
	}
	w := httptest.NewRecorder()
	bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/api/espace/H-1042", nil), ancien))
	if w.Code != http.StatusOK {
		t.Errorf("lecture, même session : %d", w.Code)
	}

	// La confirmation demande max_age=0.
	renouveler := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/auth/connexion?renouveler=1&retour=/", nil), ancien))
		loc, _ := url.Parse(w.Header().Get("Location"))
		if loc.Query().Get("max_age") != "0" {
			t.Errorf("confirmation sans max_age=0 : %s", loc)
		}
		f.mu.Lock()
		f.nonce = loc.Query().Get("nonce")
		f.mu.Unlock()
		w = httptest.NewRecorder()
		bff.ServeHTTP(w, avecCookie(httptest.NewRequest(http.MethodGet, "/auth/retour?code=c2&state="+loc.Query().Get("state"), nil), ancien))
		return w
	}
	// Un fournisseur qui n'aurait pas redemandé le mot de passe : refusé.
	if w := renouveler(); w.Code != http.StatusUnauthorized {
		t.Errorf("auth_time ancien après max_age=0 : %d", w.Code)
	}
	f.mu.Lock()
	f.saisie = time.Time{}
	f.mu.Unlock()
	nouveau := renouveler()
	if nouveau.Code != http.StatusFound {
		t.Fatalf("confirmation : %d", nouveau.Code)
	}
	avant := len(*vus)
	if w := rectifier(nouveau, "/api/espace/H-1042/sinistres/S-000001/coordonnees"); w.Code != http.StatusOK || len(*vus) != avant+1 {
		t.Errorf("après confirmation : %d", w.Code)
	}
	// L'ancienne session est fermée : la confirmation en ouvre une neuve.
	if w := rectifier(ancien, "/api/espace/H-1042/sinistres/S-000001/coordonnees"); w.Code != http.StatusUnauthorized {
		t.Errorf("ancienne session après confirmation : %d", w.Code)
	}
}
