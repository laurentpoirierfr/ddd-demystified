package main

// Les traces d'Indemnisation (chapitre VIII.5). La saga traverse NATS deux
// fois : Sinistres écrit le contexte de trace (en-tête traceparent) dans la
// commande, Indemnisation le reprend, trace son traitement, et le réécrit
// dans sa réponse. La trace d'une expertise va ainsi de l'appel HTTP chez
// Sinistres jusqu'au règlement, et revient.
//
// La configuration suit les variables standard d'OpenTelemetry
// (OTEL_EXPORTER_OTLP_ENDPOINT, OTEL_SERVICE_NAME…) : sans adresse, aucune
// trace n'est exportée.

import (
	"context"
	"log/slog"
	"os"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("github.com/laurentpoirierfr/ddd-demystified/exemples/indemnisation")

// installerTraces installe l'export des traces, si une adresse est donnée. Le
// propagateur W3C, lui, est toujours installé : même sans export, la
// réponse emporte le contexte reçu, et la trace continue chez Sinistres.
func installerTraces(ctx context.Context) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.TraceContext{})
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return func(context.Context) error { return nil }, nil
	}
	exp, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, err
	}
	res, err := resource.New(ctx, resource.WithFromEnv(), resource.WithTelemetrySDK())
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp), sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.AlwaysSample())))
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}

// entetes : les en-têtes d'un message NATS, vus par le propagateur. Les
// clés sont gardées telles quelles : Sinistres (Watermill) écrit
// « traceparent » en minuscules, et les en-têtes NATS distinguent la casse.
type entetes nats.Header

func (h entetes) Get(k string) string {
	if v := h[k]; len(v) > 0 {
		return v[0]
	}
	return ""
}

func (h entetes) Set(k, v string) { h[k] = []string{v} }

func (h entetes) Keys() []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	return keys
}

// journalTrace ajoute à chaque ligne de journal écrite avec un contexte
// (InfoContext…) les identifiants trace_id et span_id : on passe d'une
// ligne de journal à sa trace, et inversement.
type journalTrace struct{ slog.Handler }

func (h journalTrace) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r.AddAttrs(slog.String("trace_id", sc.TraceID().String()), slog.String("span_id", sc.SpanID().String()))
	}
	return h.Handler.Handle(ctx, r)
}

func (h journalTrace) WithAttrs(a []slog.Attr) slog.Handler {
	return journalTrace{h.Handler.WithAttrs(a)}
}
func (h journalTrace) WithGroup(n string) slog.Handler { return journalTrace{h.Handler.WithGroup(n)} }
