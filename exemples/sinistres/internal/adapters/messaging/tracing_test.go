package messaging_test

import (
	"context"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/telemetry"
)

// Le traitement par Sinistres rejoint la trace de la requête faite à
// Contrats : le contexte voyage dans l'en-tête traceparent du message.
func TestTracePropagation(t *testing.T) {
	if _, err := telemetry.Setup(context.Background(), telemetry.Options{}); err != nil { // propagateur W3C
		t.Fatal(err)
	}
	rec := tracetest.NewSpanRecorder()
	before := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	t.Cleanup(func() { otel.SetTracerProvider(before) })

	forEachBroker(t, func(t *testing.T, e env) {
		n := numero()
		startConsumer(t, e, only(n, e.couvertures.Handle), config(t, 5, 1))
		ctx, root := otel.Tracer("test").Start(context.Background(), "POST /v1/contrats")
		publier(ctx, t, e, "contrat.souscrit.v1", n, souscrit(n))
		root.End()
		waitFor(t, "la couverture", func() bool { return changements(e, n) == 1 })
		time.Sleep(100 * time.Millisecond) // le span « process » se termine après la transaction

		var process sdktrace.ReadOnlySpan
		for _, s := range rec.Ended() {
			if s.Name() == "contrat.souscrit.v1 process" && s.SpanKind() == trace.SpanKindConsumer &&
				s.SpanContext().TraceID() == root.SpanContext().TraceID() {
				process = s
			}
		}
		if process == nil {
			t.Fatalf("pas de span process dans la trace %s", root.SpanContext().TraceID())
		}
		if process.Parent().SpanID() != root.SpanContext().SpanID() {
			t.Errorf("parent %s, attendu %s", process.Parent().SpanID(), root.SpanContext().SpanID())
		}
	})
}
