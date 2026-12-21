// Package auth connecte l'assuré par OpenID Connect (chapitre VII.2 du
// livre) : le BFF mène le flux « code d'autorisation » avec PKCE, garde les
// jetons côté serveur et ne donne au navigateur qu'un cookie de session.
//
// Le BFF lit le jeton d'identité, qui lui est adressé, pour savoir qui s'est
// connecté. Il ne lit pas le jeton d'accès : il le joint, tel quel, aux
// appels vers les backends, dont le sidecar le vérifie.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Options règle la connexion.
type Options struct {
	Issuer       string // https://idp/realms/assurance
	ClientID     string
	ClientSecret string
	RedirectURL  string // https://espace/auth/retour : son origine est celle du BFF
	Scopes       []string
	CookieSecure bool // faux seulement en développement, sur http
	SessionTTL   time.Duration
	Log          *slog.Logger
}

// Auth porte la configuration OpenID Connect et les sessions.
type Auth struct {
	o          Options
	oauth      oauth2.Config
	verifier   *oidc.IDTokenVerifier
	endSession string
	origin     string // https://espace : seule origine admise pour écrire
	cookie     string

	mu       sync.Mutex
	sessions map[string]*session
	pending  map[string]pendingLogin
}

type session struct {
	token   *oauth2.Token
	idToken string
	name    string
	expires time.Time
}

// pendingLogin : une connexion commencée, en attente du retour du
// fournisseur d'identité.
type pendingLogin struct {
	verifier, nonce, back string
	expires               time.Time
}

// New découvre le fournisseur d'identité (son document
// .well-known/openid-configuration) et prépare la connexion.
func New(ctx context.Context, o Options) (*Auth, error) {
	provider, err := oidc.NewProvider(ctx, o.Issuer)
	if err != nil {
		return nil, fmt.Errorf("auth: discovery %s: %w", o.Issuer, err)
	}
	var meta struct {
		EndSession string `json:"end_session_endpoint"`
	}
	_ = provider.Claims(&meta)
	redirect, err := url.Parse(o.RedirectURL)
	if err != nil {
		return nil, fmt.Errorf("auth: redirect url: %w", err)
	}
	a := &Auth{
		o: o,
		oauth: oauth2.Config{
			ClientID: o.ClientID, ClientSecret: o.ClientSecret, RedirectURL: o.RedirectURL,
			Endpoint: provider.Endpoint(), Scopes: o.Scopes,
		},
		verifier:   provider.Verifier(&oidc.Config{ClientID: o.ClientID}),
		endSession: meta.EndSession,
		origin:     redirect.Scheme + "://" + redirect.Host,
		cookie:     "espace_session",
		sessions:   map[string]*session{},
		pending:    map[string]pendingLogin{},
	}
	if o.CookieSecure {
		// Le préfixe __Host- impose Secure, Path=/ et aucun Domain : le
		// cookie ne peut être posé ni lu par un sous-domaine.
		a.cookie = "__Host-espace_session"
	}
	return a, nil
}

// Register enregistre les routes de connexion et GET /api/moi.
func (a *Auth) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/connexion", a.login)
	mux.HandleFunc("GET /auth/retour", a.callback)
	mux.HandleFunc("POST /auth/deconnexion", a.logout)
	mux.HandleFunc("GET /api/moi", a.me)
}

// login part vers le fournisseur d'identité. retour est la page où revenir :
// un chemin de l'application, jamais une autre adresse.
func (a *Auth) login(w http.ResponseWriter, r *http.Request) {
	back := r.URL.Query().Get("retour")
	if !localPath(back) {
		back = "/"
	}
	state, nonce := random(), random()
	verifier := oauth2.GenerateVerifier()
	a.mu.Lock()
	a.purge()
	a.pending[state] = pendingLogin{verifier: verifier, nonce: nonce, back: back, expires: time.Now().Add(10 * time.Minute)}
	a.mu.Unlock()
	http.Redirect(w, r, a.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}

// callback reçoit le code, l'échange contre les jetons, vérifie le jeton
// d'identité et ouvre la session.
func (a *Auth) callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	a.mu.Lock()
	p, ok := a.pending[q.Get("state")]
	delete(a.pending, q.Get("state"))
	a.mu.Unlock()
	if !ok || time.Now().After(p.expires) {
		problem(w, http.StatusBadRequest, "login expired or unknown, please sign in again")
		return
	}
	if e := q.Get("error"); e != "" {
		a.o.Log.WarnContext(r.Context(), "login refused by identity provider", "error", e)
		problem(w, http.StatusUnauthorized, "login refused")
		return
	}
	token, err := a.oauth.Exchange(r.Context(), q.Get("code"), oauth2.VerifierOption(p.verifier))
	if err != nil {
		a.o.Log.WarnContext(r.Context(), "code exchange failed", "err", err)
		problem(w, http.StatusUnauthorized, "login failed")
		return
	}
	rawID, _ := token.Extra("id_token").(string)
	idToken, err := a.verifier.Verify(r.Context(), rawID)
	if err != nil || idToken.Nonce != p.nonce {
		a.o.Log.WarnContext(r.Context(), "id token rejected", "err", err)
		problem(w, http.StatusUnauthorized, "login failed")
		return
	}
	var claims struct {
		Name     string `json:"name"`
		Username string `json:"preferred_username"`
	}
	_ = idToken.Claims(&claims)
	if claims.Name == "" {
		claims.Name = claims.Username
	}
	id := random()
	a.mu.Lock()
	a.sessions[id] = &session{token: token, idToken: rawID, name: claims.Name, expires: time.Now().Add(a.o.SessionTTL)}
	a.mu.Unlock()
	a.o.Log.InfoContext(r.Context(), "signed in", "subject", idToken.Subject)
	http.SetCookie(w, &http.Cookie{
		Name: a.cookie, Value: id, Path: "/", MaxAge: int(a.o.SessionTTL.Seconds()),
		HttpOnly: true, Secure: a.o.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, p.back, http.StatusFound)
}

// logout ferme la session, et rend l'adresse où finir la déconnexion chez le
// fournisseur d'identité (sans quoi sa propre session resterait ouverte).
func (a *Auth) logout(w http.ResponseWriter, r *http.Request) {
	if !a.sameOrigin(r) {
		problem(w, http.StatusForbidden, "cross-site request refused")
		return
	}
	next := "/"
	if c, err := r.Cookie(a.cookie); err == nil {
		a.mu.Lock()
		if s, ok := a.sessions[c.Value]; ok && a.endSession != "" {
			v := url.Values{"id_token_hint": {s.idToken}, "post_logout_redirect_uri": {a.origin + "/"}}
			next = a.endSession + "?" + v.Encode()
		}
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: a.cookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.o.CookieSecure, SameSite: http.SameSiteLaxMode})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"redirection": next})
}

// me dit à l'écran si quelqu'un est connecté, et son nom.
func (a *Auth) me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if s := a.session(r); s != nil {
		_ = json.NewEncoder(w).Encode(map[string]any{"connecte": true, "nom": s.name})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"connecte": false})
}

// Protect exige une session sur /api/ (sauf /api/moi), refuse les écritures
// venues d'une autre origine, renouvelle le jeton d'accès s'il a expiré, et
// le place dans le contexte de la requête pour Transport.
func (a *Auth) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/moi" {
			next.ServeHTTP(w, r)
			return
		}
		s := a.session(r)
		if s == nil {
			problem(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if !safe(r.Method) && !a.sameOrigin(r) {
			problem(w, http.StatusForbidden, "cross-site request refused")
			return
		}
		token, err := a.fresh(r.Context(), s)
		if err != nil {
			a.o.Log.InfoContext(r.Context(), "session ended: token refresh failed", "err", err)
			a.drop(r)
			problem(w, http.StatusUnauthorized, "session expired, please sign in again")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), tokenKey{}, token)))
	})
}

// fresh rend un jeton d'accès valide, renouvelé par le jeton de
// rafraîchissement s'il a expiré.
func (a *Auth) fresh(ctx context.Context, s *session) (string, error) {
	a.mu.Lock()
	current := s.token
	a.mu.Unlock()
	t, err := a.oauth.TokenSource(ctx, current).Token()
	if err != nil {
		return "", err
	}
	if t.AccessToken != current.AccessToken {
		a.mu.Lock()
		s.token = t
		a.mu.Unlock()
	}
	return t.AccessToken, nil
}

type tokenKey struct{}

// Transport joint le jeton d'accès de la session aux appels vers les
// backends (le proxy et les API de composition).
func Transport(base http.RoundTripper) http.RoundTripper {
	return roundTripper(func(r *http.Request) (*http.Response, error) {
		if t, ok := r.Context().Value(tokenKey{}).(string); ok {
			r = r.Clone(r.Context())
			r.Header.Set("Authorization", "Bearer "+t)
		}
		return base.RoundTrip(r)
	})
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func (a *Auth) session(r *http.Request) *session {
	c, err := r.Cookie(a.cookie)
	if err != nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.sessions[c.Value]
	if !ok || time.Now().After(s.expires) {
		delete(a.sessions, c.Value)
		return nil
	}
	return s
}

func (a *Auth) drop(r *http.Request) {
	if c, err := r.Cookie(a.cookie); err == nil {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
}

// sameOrigin : la requête vient d'une page du BFF. Un navigateur envoie
// toujours l'en-tête Origin avec une écriture (POST, PUT, DELETE) ; une
// page d'un autre site ne peut pas le falsifier.
func (a *Auth) sameOrigin(r *http.Request) bool {
	return r.Header.Get("Origin") == a.origin
}

// purge retire les connexions commencées et jamais revenues ; appelée sous
// verrou.
func (a *Auth) purge() {
	now := time.Now()
	for k, p := range a.pending {
		if now.After(p.expires) {
			delete(a.pending, k)
		}
	}
}

func safe(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

// localPath : un chemin de l'application (/contrats/H-1042), pas une adresse
// ailleurs (//pirate.example, /\pirate.example, https://…).
func localPath(p string) bool {
	return strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "//") && !strings.HasPrefix(p, "/\\")
}

func random() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func problem(w http.ResponseWriter, code int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"type": "about:blank", "title": http.StatusText(code), "status": code, "detail": detail})
}
