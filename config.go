package oteldisgo

import (
	"github.com/disgoorg/disgo/handler"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	otelmetric "go.opentelemetry.io/otel/metric"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type (
	FilterFunc        func(e *handler.InteractionEvent) bool
	SpanNameFormatter func(e *handler.InteractionEvent) string
)

func defaultConfig() config {
	return config{
		TracerProvider:    otel.GetTracerProvider(),
		MeterProvider:     otel.GetMeterProvider(),
		Filter:            nil,
		SpanNameFormatter: defaultSpanNameFormatter,
	}
}

type config struct {
	TracerProvider    oteltrace.TracerProvider
	MeterProvider     otelmetric.MeterProvider
	Filter            FilterFunc
	SpanNameFormatter SpanNameFormatter
	Attributes        []attribute.KeyValue
	SpanStartOptions  []oteltrace.SpanStartOption
}

type ConfigOpt func(config *config)

func (c *config) apply(opts []ConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
}

func WithTracerProvider(provider oteltrace.TracerProvider) ConfigOpt {
	return func(cfg *config) {
		if provider == nil {
			provider = otel.GetTracerProvider()
		}
		cfg.TracerProvider = provider
	}
}

func WithMeterProvider(provider otelmetric.MeterProvider) ConfigOpt {
	return func(cfg *config) {
		if provider == nil {
			provider = otel.GetMeterProvider()
		}
		cfg.MeterProvider = provider
	}
}

func WithFilter(filter FilterFunc) ConfigOpt {
	return func(cfg *config) {
		cfg.Filter = filter
	}
}

// WithSpanNameFormatter overrides the default span name formatter.
// It is called before routing (when e.Pattern is empty) and again after routing
// if e.Pattern is set. The result is also used for the interaction.name metric
// attribute, so avoid dynamic values like user or custom IDs to keep span and
// metric cardinality low.
func WithSpanNameFormatter(formatter SpanNameFormatter) ConfigOpt {
	return func(cfg *config) {
		if formatter == nil {
			formatter = defaultSpanNameFormatter
		}
		cfg.SpanNameFormatter = formatter
	}
}

// WithAttributes adds static attributes to every interaction span (not metrics).
// Built-in interaction attributes override conflicting keys.
func WithAttributes(attrs ...attribute.KeyValue) ConfigOpt {
	return func(cfg *config) {
		cfg.Attributes = append(cfg.Attributes, attrs...)
	}
}

// WithSpanStartOptions appends options passed to [oteltrace.Tracer.Start].
// Applied after the default [oteltrace.SpanKindServer] and [WithAttributes].
func WithSpanStartOptions(opts ...oteltrace.SpanStartOption) ConfigOpt {
	return func(cfg *config) {
		cfg.SpanStartOptions = append(cfg.SpanStartOptions, opts...)
	}
}
