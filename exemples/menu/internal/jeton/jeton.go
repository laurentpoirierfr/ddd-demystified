// Package jeton lit le jeton d'accès d'un appel (chapitre VII.7). Le
// service du menu est le seul du système à décoder ce jeton : les autres
// services sont derrière un sidecar, qui le vérifie pour eux (chapitre
// VII.2). Il vérifie tout ce qu'un sidecar vérifierait : la signature, avec
// les clés publiées par Keycloak ; l'émetteur ; le destinataire (menu) ; et
// l'expiration.
package jeton

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// ErrInvalide : un jeton est présent, mais ne se vérifie pas. L'appel est
// refusé (401) : un jeton invalide n'est pas une absence de jeton, et ne
// fait pas de son porteur un anonyme.
var ErrInvalide = errors.New("jeton invalide")

// Personne est ce que le menu retient du jeton.
type Personne struct {
	Connecte bool
	Sujet    string
	Roles    []string
}

// Lecteur vérifie les jetons d'un émetteur, adressés à un destinataire.
type Lecteur struct {
	verifier *oidc.IDTokenVerifier
	claim    string
}

// Nouveau découvre l'émetteur (ses clés publiques, par OpenID Connect
// Discovery), en réessayant pendant attente : Keycloak démarre parfois après
// le service.
func Nouveau(ctx context.Context, emetteur, destinataire, claim string, attente time.Duration) (*Lecteur, error) {
	fin := time.Now().Add(attente)
	for {
		p, err := oidc.NewProvider(ctx, emetteur)
		if err == nil {
			return &Lecteur{verifier: p.Verifier(&oidc.Config{ClientID: destinataire}), claim: claim}, nil
		}
		if time.Now().After(fin) {
			return nil, fmt.Errorf("émetteur %s : %w", emetteur, err)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// AvecCles crée un lecteur sur des clés connues d'avance (pour les tests).
func AvecCles(emetteur, destinataire, claim string, cles oidc.KeySet) *Lecteur {
	return &Lecteur{verifier: oidc.NewVerifier(emetteur, cles, &oidc.Config{ClientID: destinataire}), claim: claim}
}

// Lire lit l'en-tête Authorization. Sans en-tête : un anonyme, sans
// erreur. Avec un en-tête : un jeton Bearer valide, ou ErrInvalide.
func (l *Lecteur) Lire(ctx context.Context, authorization string) (Personne, error) {
	if authorization == "" {
		return Personne{}, nil
	}
	brut, ok := strings.CutPrefix(authorization, "Bearer ")
	if !ok || brut == "" {
		return Personne{}, fmt.Errorf("%w : en-tête Authorization sans jeton Bearer", ErrInvalide)
	}
	t, err := l.verifier.Verify(ctx, brut)
	if err != nil {
		return Personne{}, fmt.Errorf("%w : %w", ErrInvalide, err)
	}
	var claims map[string]any
	if err := t.Claims(&claims); err != nil {
		return Personne{}, fmt.Errorf("%w : %w", ErrInvalide, err)
	}
	p := Personne{Connecte: true, Sujet: t.Subject}
	if rs, ok := claims[l.claim].([]any); ok {
		for _, r := range rs {
			if s, ok := r.(string); ok {
				p.Roles = append(p.Roles, strings.TrimPrefix(s, "/"))
			}
		}
	}
	return p, nil
}
