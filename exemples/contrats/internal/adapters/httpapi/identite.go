package httpapi

import (
	"net/http"
	"strings"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/acces"
)

// Identite place dans le contexte de chaque requête l'acteur que le sidecar
// a authentifié (chapitre VII.2.3), d'après les en-têtes X-Forwarded-* ;
// sans eux, l'acteur est anonyme. Ils ne valent que si le sidecar est le
// seul chemin vers le service.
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
