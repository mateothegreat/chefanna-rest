package monitoring

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestInitTracer(t *testing.T) {
	os.Unsetenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	shutdown, err := InitTracer()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("shutdown failed: %v", err)
	}

	os.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318/my/prefix/")
	os.Setenv("OTEL_EXPORTER_OTLP_HEADERS", "a=1, b=2, c")

	shutdown, err = InitTracer()
	if err != nil {
		t.Errorf("expected no error for valid endpoint, got %v", err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("shutdown failed: %v", err)
	}
}

func TestOtelMiddleware(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr))
	otel.SetTracerProvider(provider)
	Tracer = provider.Tracer("rest.http")
	otel.SetTextMapPropagator(propagation.TraceContext{})

	e := echo.New()
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/test")

	handler := OtelMiddleware(func(c *echo.Context) error {
		_, span := Tracer.Start(c.Request().Context(), "child")
		span.End()
		return nil
	})

	_ = handler(c)

	spans := sr.Ended()
	if len(spans) != 2 {
		t.Fatalf("expected 2 spans, got %d", len(spans))
	}

	child := spans[0]
	parent := spans[1]

	if parent.Name() != "/test" {
		t.Errorf("expected parent name /test, got %s", parent.Name())
	}
	if child.Name() != "child" {
		t.Errorf("expected child name child, got %s", child.Name())
	}

	if parent.SpanContext().TraceID().String() != "0af7651916cd43dd8448eb211c80319c" {
		t.Errorf("trace ID not extracted: %s", parent.SpanContext().TraceID().String())
	}
	if child.Parent().SpanID() != parent.SpanContext().SpanID() {
		t.Errorf("child span not linked to parent")
	}
}
