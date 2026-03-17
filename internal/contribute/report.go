package contribute

import (
	"context"
	"os"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type telemetry struct {
	tracer trace.Tracer
	gaps   atomic.Int64
}

// Count export errors locally. Collector responses and endpoints can contain
// private data and must never reach the default error logger.
type privateExporter struct {
	sdk.SpanExporter
	gaps *atomic.Int64
}

func (e privateExporter) ExportSpans(ctx context.Context, spans []sdk.ReadOnlySpan) error {
	if e.SpanExporter.ExportSpans(ctx, spans) != nil {
		e.gaps.Add(1)
	}
	return nil
}

func (r *runner) tracing(ctx context.Context) func() {
	opts := []sdk.TracerProviderOption{sdk.WithResource(resource.Empty())}
	if os.Getenv("MAINTAINER_CONTRIBUTE_OTLP") == "1" {
		exporter, e := otlptracehttp.New(ctx, otlptracehttp.WithTimeout(time.Second))
		if e == nil {
			opts = append(opts, sdk.WithBatcher(privateExporter{exporter, &r.gaps}))
		} else {
			r.gaps.Add(1)
		}
	}
	provider := sdk.NewTracerProvider(opts...)
	r.tracer = provider.Tracer("maintainer.contribute")
	return func() {
		stop, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if provider.Shutdown(stop) != nil {
			r.gaps.Add(1)
		}
	}
}

func (r *runner) span(ctx context.Context, name string) (context.Context, func()) {
	var s trace.Span
	if r.tracer != nil {
		ctx, s = r.tracer.Start(ctx, name)
	}
	return ctx, func() {
		if s != nil {
			s.End()
		}
	}
}

func (r *runner) lag(ctx context.Context, name string, start time.Time) {
	if r.tracer != nil {
		_, s := r.tracer.Start(ctx, name, trace.WithTimestamp(start))
		s.End()
	}
}
