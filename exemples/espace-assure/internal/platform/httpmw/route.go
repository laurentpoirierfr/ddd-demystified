package httpmw

import (
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Route nomme le span de la requête par la route que mux va choisir
// (« POST /v1/sinistres/{numero}/expertise »), et la pose dans l'attribut
// http.route. Tracing ne le peut pas seul : entre lui et mux, chaque
// middleware qui ajoute une valeur au contexte copie la requête
// (r.WithContext), et mux écrit la route (r.Pattern) sur la dernière copie,
// que Tracing ne voit jamais. Route, placé juste devant mux, demande à mux
// la route qu'il va choisir (chapitre VIII.5).
func Route(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern != "" {
			name, path := pattern, pattern
			if _, p, ok := strings.Cut(pattern, " "); ok {
				path = p
			} else {
				name = r.Method + " " + pattern
			}
			span := trace.SpanFromContext(r.Context())
			span.SetName(name)
			span.SetAttributes(attribute.String("http.route", path))
		}
		mux.ServeHTTP(w, r)
	})
}
