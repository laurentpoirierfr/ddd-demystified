package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/acces"
)

// Identite place dans le contexte de chaque requête l'acteur que le sidecar
// a authentifié (chapitre VII.2.3) : X-Forwarded-User (le sub du jeton),
// X-Forwarded-Preferred-Username, X-Forwarded-Email, X-Forwarded-Groups
// (les rôles). Sans ces en-têtes, l'acteur est anonyme.
//
// Ces en-têtes ne valent que si le sidecar est le seul chemin vers le
// service : il remplace ceux que fournit l'appelant. Le service, lui,
// n'écoute pas ailleurs (partie VIII).
func Identite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := acces.Acteur{
			ID:          r.Header.Get("X-Forwarded-User"),
			Identifiant: r.Header.Get("X-Forwarded-Preferred-Username"),
			Courriel:    r.Header.Get("X-Forwarded-Email"),
		}
		for g := range strings.SplitSeq(r.Header.Get("X-Forwarded-Groups"), ",") {
			if g = strings.TrimSpace(g); g != "" {
				a.Roles = append(a.Roles, acces.Role(g))
			}
		}
		next.ServeHTTP(w, r.WithContext(acces.DansContexte(r.Context(), a)))
	})
}

// Option règle l'API.
type Option func(*handlers)

// AvecAutorisation réserve les couvertures et le tableau de bord aux
// gestionnaires (les gestes sur les dossiers, eux, sont contrôlés par le
// service : app.SinistreService.ExigerAutorisation).
func AvecAutorisation() Option {
	return func(h *handlers) { h.autoriser = true }
}

// piloter : le contrôle des lectures de pilotage (couvertures, tableau).
func (h handlers) piloter(ctx context.Context) error {
	if !h.autoriser {
		return nil
	}
	var r acces.Refus
	if err := acces.Piloter(acces.Du(ctx)); errors.As(err, &r) {
		return huma.Error403Forbidden(r.Motif)
	} else if err != nil {
		return huma.Error403Forbidden("geste refusé")
	}
	return nil
}
