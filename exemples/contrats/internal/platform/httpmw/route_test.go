package httpmw

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

type cle struct{}

// copie imite un middleware qui ajoute une valeur au contexte : il passe une
// copie de la requête à la suite.
func copie(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), cle{}, true)))
	})
}

// Avec un middleware entre Tracing et le routeur, seul Route nomme le span
// par sa route.
func TestRoute(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	before := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	defer otel.SetTracerProvider(before)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/sinistres/{numero}/expertise", func(http.ResponseWriter, *http.Request) {})
	appel := func(h http.Handler) string {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/v1/sinistres/S-000001/expertise", nil))
		spans := rec.Ended()
		return spans[len(spans)-1].Name()
	}
	if got := appel(Tracing(copie(mux))); got != "POST" {
		t.Errorf("sans Route : %q, attendu POST (la route est perdue)", got)
	}
	if got := appel(Tracing(copie(Route(mux)))); got != "POST /v1/sinistres/{numero}/expertise" {
		t.Errorf("avec Route : %q", got)
	}
}
