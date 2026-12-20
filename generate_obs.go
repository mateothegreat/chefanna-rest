package main

import (
	"fmt"
	"os"
)

func main() {
	files := map[string]string{
		"otel.go": `package monitoring

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/multilog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

var Tracer = otel.Tracer("rest.http")

func InitTracer() (func(context.Context) error, error) {
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		multilog.Debug("monitoring", "tracing is disabled", nil)
		return func(context.Context) error { return nil }, nil
	}

	opts := []otlptracehttp.Option{}
	
	// parse endpoint
	scheme := "https"
	if strings.HasPrefix(endpoint, "http://") {
		scheme = "http"
		endpoint = strings.TrimPrefix(endpoint, "http://")
		opts = append(opts, otlptracehttp.WithInsecure())
	} else if strings.HasPrefix(endpoint, "https://") {
		endpoint = strings.TrimPrefix(endpoint, "https://")
	}

	parts := strings.SplitN(endpoint, "/", 2)
	host := parts[0]
	opts = append(opts, otlptracehttp.WithEndpoint(host))
	
	if len(parts) > 1 && parts[1] != "" {
		path := parts[1]
		path = strings.TrimSuffix(path, "/")
		opts = append(opts, otlptracehttp.WithURLPath(path+"/v1/traces"))
	}

	headers := os.Getenv("OTEL_EXPORTER_OTLP_HEADERS")
	if headers != "" {
		hmap := make(map[string]string)
		pairs := strings.Split(headers, ",")
		for _, pair := range pairs {
			pair = strings.TrimSpace(pair)
			if idx := strings.Index(pair, "="); idx != -1 {
				hmap[strings.TrimSpace(pair[:idx])] = strings.TrimSpace(pair[idx+1:])
			}
		}
		if len(hmap) > 0 {
			opts = append(opts, otlptracehttp.WithHeaders(hmap))
		}
	}

	exporter, err := otlptracehttp.New(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("create exporter: %w", err)
	}

	svcName := os.Getenv("OTEL_SERVICE_NAME")
	if svcName == "" {
		svcName = "chefanna-rest"
	}
	
	res, err := resource.New(context.Background(),
		resource.WithAttributes(semconv.ServiceName(svcName)),
		resource.WithFromEnv(),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	return provider.Shutdown, nil
}

func OtelMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := otel.GetTextMapPropagator().Extract(c.Request().Context(), propagation.HeaderCarrier(c.Request().Header))
		
		spanName := c.Path()
		if spanName == "" {
			spanName = "unmatched route"
		}
		
		ctx, span := Tracer.Start(ctx, spanName, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()

		c.SetRequest(c.Request().WithContext(ctx))

		err := next(c)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		return err
	}
}
`,
		"health.go": `package monitoring

import (
	"context"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/multilog"
)

const ProbeTimeout = 2 * time.Second

func HealthRouter(e *echo.Echo) {
	e.GET("/livez", livezHandler)
	e.GET("/readyz", readyzHandler)
	e.GET("/startupz", readyzHandler)
}

func livezHandler(c echo.Context) error {
	return c.JSON(200, map[string]string{"status": "ok"})
}

func readyzHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), ProbeTimeout)
	defer cancel()

	err := database.Ping(ctx)
	if err != nil {
		multilog.Warn("monitoring", "health check failed", map[string]interface{}{"error": err.Error()})
		return c.JSON(503, map[string]interface{}{
			"status": "unavailable",
			"checks": map[string]string{"database": "unavailable"},
		})
	}

	return c.JSON(200, map[string]interface{}{
		"status": "ok",
		"checks": map[string]string{"database": "ok"},
	})
}
`,
		"otel_test.go": `package monitoring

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
	otel.SetTextMapPropagator(propagation.TraceContext{})
	
	e := echo.New()
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/test")

	handler := OtelMiddleware(func(c echo.Context) error {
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
`,
		"health_test.go": `package monitoring

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
)

func TestHealth(t *testing.T) {
	e := echo.New()
	HealthRouter(e)

	database.DB = nil

	// Test livez
	req := httptest.NewRequest("GET", "/livez", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("livez expected 200, got %d", rec.Code)
	}

	// Test readyz without DB
	req = httptest.NewRequest("GET", "/readyz", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != 503 {
		t.Errorf("readyz expected 503, got %d", rec.Code)
	}
	var res map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res["status"] != "unavailable" {
		t.Errorf("readyz expected unavailable, got %s", res["status"])
	}

	// Test readyz with DB
	uri := os.Getenv("TEST_DATABASE_URI")
	if uri == "" {
		t.Skip("TEST_DATABASE_URI is empty")
	}
	err := database.Open(uri)
	if err != nil {
		t.Fatalf("database.Open failed: %v", err)
	}
	defer database.Disconnect()

	req = httptest.NewRequest("GET", "/readyz", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("readyz expected 200, got %d", rec.Code)
	}
}
`,
	}

	for name, content := range files {
		os.MkdirAll("/Users/mateo/workspace/chefanna.co/restskill/rest/monitoring", 0755)
		err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/monitoring/"+name, []byte(content), 0644)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote observability files")
}
