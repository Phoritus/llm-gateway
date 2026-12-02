package telemetry

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
)

func TestSetupWithoutAnEndpointChangesNothing(t *testing.T) {
	meterBefore, tracerBefore := otel.GetMeterProvider(), otel.GetTracerProvider()

	shutdown, logs, err := Setup(context.Background(), Settings{Environment: "development"})
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}
	if logs != nil {
		t.Error("Setup with no endpoint returned a log handler")
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("shutdown() = %v, want nil", err)
	}

	if otel.GetMeterProvider() != meterBefore || otel.GetTracerProvider() != tracerBefore {
		t.Error("Setup with no endpoint replaced a global provider")
	}
	_, span := otel.Tracer("t").Start(context.Background(), "x")
	if span.SpanContext().IsValid() {
		t.Error("a span recorded with telemetry disabled")
	}
	span.End()
}

func TestSetupExportsLogsCarryingTheTraceID(t *testing.T) {
	var mu sync.Mutex
	got := map[string][]byte{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		got[r.URL.Path] = append(got[r.URL.Path], body...)
		mu.Unlock()
	}))
	defer srv.Close()
	shutdown, logs := exportTo(t, srv.URL)

	ctx, span := otel.Tracer("t").Start(context.Background(), "request")
	slog.New(logs).InfoContext(ctx, "the line to find")
	span.End()
	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown() = %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	body := got["/v1/logs"]
	if !bytes.Contains(body, []byte("the line to find")) {
		t.Fatalf("no log reached /v1/logs; got %d paths", len(got))
	}
	traceID := span.SpanContext().TraceID()
	if !bytes.Contains(body, traceID[:]) {
		t.Error("the exported log does not carry its span's trace id")
	}
}

func exportTo(t *testing.T, url string) (shutdown func(context.Context) error, logs slog.Handler) {
	t.Helper()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", url)
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "http/protobuf")

	meter, tracer, prop := otel.GetMeterProvider(), otel.GetTracerProvider(), otel.GetTextMapPropagator()
	t.Cleanup(func() {
		otel.SetMeterProvider(meter)
		otel.SetTracerProvider(tracer)
		otel.SetTextMapPropagator(prop)
	})

	shutdown, logs, err := Setup(context.Background(), Settings{Endpoint: url, Environment: "test"})
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}
	if logs == nil {
		t.Fatal("Setup with an endpoint returned no log handler")
	}
	return shutdown, logs
}

func TestLoggingNeverWaitsForAHungCollector(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer srv.Close()
	defer close(release)
	shutdown, logs := exportTo(t, srv.URL)
	logger := slog.New(logs)

	const records = 20000 // ten times the batch queue, so it overflows
	start := time.Now()
	for i := range records {
		logger.Info("request", slog.Int("i", i), slog.String("path", "/v1/chat/completions"))
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("%d records took %v against a hung collector; logging is waiting on it", records, elapsed)
	} else {
		t.Logf("%d records in %v (%v each)", records, elapsed, elapsed/records)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_ = shutdown(ctx)
}

func TestEveryInstanceNamesItsHost(t *testing.T) {
	host, err := os.Hostname()
	if err != nil {
		t.Skip("no hostname here")
	}
	start := time.Now()
	attrs := identity(context.Background(), "llm-gateway", Settings{Environment: "test", AzureVM: true})
	if elapsed := time.Since(start); elapsed > 1500*time.Millisecond {
		t.Errorf("identity took %v off Azure; startup waits on it", elapsed)
	}

	got := map[string]string{}
	for _, kv := range attrs {
		got[string(kv.Key)] = kv.Value.Emit()
	}
	for key, want := range map[string]string{
		"service.name":           "llm-gateway",
		"deployment.environment": "test",
		"service.instance.id":    host,
		"grafana.host.id":        host,
	} {
		if got[key] != want {
			t.Errorf("%s = %q, want %q", key, got[key], want)
		}
	}
}
