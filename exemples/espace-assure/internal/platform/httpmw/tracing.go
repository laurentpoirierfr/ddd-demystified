package httpmw

import (
	"net/http"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// Tracing crée un span par requête, et reprend le contexte de trace reçu
// (en-tête traceparent). Le span est nommé par la route (« POST
// /v1/orders/{id}/cancellation ») et non par l'URL, qui contient des
// identifiants : un nom par route garde les traces regroupables. Les sondes de
// santé, interrogées en boucle, ne sont pas tracées.
//
// Le BFF est l'entrée publique : il ne reprend pas le contexte de trace que
// lui envoie le navigateur, qui choisirait sinon l'identifiant de la trace
// et la décision de l'échantillonner. Chaque requête ouvre une nouvelle
// trace, et le contexte reçu n'est gardé que comme lien (chapitre VIII.5).
func Tracing(next http.Handler) http.Handler {
	return otelhttp.NewHandler(next, "http",
		otelhttp.WithPublicEndpointFn(func(*http.Request) bool { return true }),
		// Appelé au début (route encore inconnue), puis par otelhttp après le
		// routage, une fois r.Pattern renseigné par ServeMux.
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			switch {
			case r.Pattern == "":
				return r.Method
			case strings.Contains(r.Pattern, " "):
				return r.Pattern
			}
			return r.Method + " " + r.Pattern
		}),
		otelhttp.WithFilter(func(r *http.Request) bool { return !strings.HasPrefix(r.URL.Path, "/health/") }),
	)
}
