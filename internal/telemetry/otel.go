package telemetry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/detectors/azure/azurevm"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
)

// Settings is what Setup needs from the service's configuration.
//
// OTEL_EXPORTER_OTLP_HEADERS, which holds the Grafana Cloud token, is absent
// on purpose. The exporters read it from the environment themselves, so it
// never passes through a value this service could log.
type Settings struct {
	// Endpoint is OTEL_EXPORTER_OTLP_ENDPOINT. Empty disables telemetry.
	Endpoint string
	// Environment is APP_ENV, recorded as deployment.environment.
	Environment string
	// AzureVM asks Azure's instance metadata service for the VM's id, which
	// Grafana's Application Observability counts billed hosts by.
	AzureVM bool
}

// Setup installs the global meter and tracer providers and the W3C
// propagator, and returns the function that flushes and stops them, and a
// slog handler that exports each record over OTLP as a log.
//
// Records carry the trace and span ids of the context they were logged with.
// Export is batched and drops rather than blocks when the queue is full.
//
// With no endpoint nothing is installed and the handler is nil: the global
// providers stay the library's no-ops, so instrumentation written against
// otel.Meter costs nothing and needs no setup in tests.
//
// Exporter protocol, sampler and headers come from the standard OTEL_*
// variables, which is what lets a deployment move from the local stack to
// Grafana Cloud without a code change.
func Setup(ctx context.Context, s Settings) (shutdown func(context.Context) error, logs slog.Handler, err error) {
	if s.Endpoint == "" {
		return func(context.Context) error { return nil }, nil, nil
	}

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "llm-gateway"
	}
	res, err := resource.Merge(resource.Default(), resource.NewSchemaless(identity(ctx, serviceName, s)...))
	if err != nil {
		return nil, nil, fmt.Errorf("telemetry: build resource: %w", err)
	}

	metricExp, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("telemetry: metric exporter: %w", err)
	}
	traceExp, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("telemetry: trace exporter: %w", err)
	}
	logExp, err := otlploghttp.New(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("telemetry: log exporter: %w", err)
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExp)),
	)
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithBatcher(traceExp),
	)
	lp := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(logExp)),
	)

	otel.SetMeterProvider(mp)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	shutdown = func(ctx context.Context) error {
		return errors.Join(mp.Shutdown(ctx), tp.Shutdown(ctx), lp.Shutdown(ctx))
	}
	return shutdown, otelslog.NewHandler(serviceName, otelslog.WithLoggerProvider(lp)), nil
}

// Application Observability counts a host by host.id, else grafana.host.id;
// with neither it warns that the service is missing required attributes and
// leaves it out of billing.
func identity(ctx context.Context, serviceName string, s Settings) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		semconv.ServiceName(serviceName),
		attribute.String("deployment.environment", s.Environment),
	}
	if host, err := os.Hostname(); err == nil {
		attrs = append(attrs, semconv.ServiceInstanceID(host), attribute.String("grafana.host.id", host))
	}
	if s.AzureVM {
		attrs = append(attrs, azureVM(ctx)...)
	}
	return attrs
}

// The attributes are taken without the detector's schema URL: it and the
// SDK's move with their own releases, and once they differ resource.Merge
// fails.
func azureVM(ctx context.Context) []attribute.KeyValue {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	res, err := azurevm.New().Detect(ctx)
	if err != nil || res == nil {
		return nil
	}
	return res.Attributes()
}
