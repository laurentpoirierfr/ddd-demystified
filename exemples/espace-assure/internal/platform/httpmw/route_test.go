package httpmw

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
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

// Le BFF ne reprend pas un traceparent reçu : nouvelle trace, et un lien
// vers le contexte reçu.
func TestEntreePublique(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	before := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	defer otel.SetTracerProvider(before)
	beforeProp := otel.GetTextMapPropagator()
	otel.SetTextMapPropagator(propagation.TraceContext{})
	defer otel.SetTextMapPropagator(beforeProp)

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	Tracing(http.NotFoundHandler()).ServeHTTP(httptest.NewRecorder(), req)
	s := rec.Ended()[0]
	if s.SpanContext().TraceID().String() == "0af7651916cd43dd8448eb211c80319c" {
		t.Error("la trace imposée par l'appelant est reprise")
	}
	if len(s.Links()) != 1 || s.Links()[0].SpanContext.TraceID().String() != "0af7651916cd43dd8448eb211c80319c" {
		t.Errorf("liens : %v", s.Links())
	}
}
