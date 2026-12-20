package monitoring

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
	if strings.HasPrefix(endpoint, "http://") {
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
	return func(c *echo.Context) error {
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
