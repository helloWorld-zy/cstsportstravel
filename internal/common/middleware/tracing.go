// Package middleware provides OpenTelemetry distributed tracing integration
// for HTTP requests across all Travel Booking services.
//
// Trace ID is generated at the API gateway and propagated to all downstream
// services via W3C Trace Context headers. Each service creates spans for
// incoming requests and injects trace context into outgoing calls.
//
// Sampling strategy: 1% probabilistic in production (constitution requirement),
// configurable per-service for debugging.
package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

const (
	// DefaultServiceName is the fallback service name if not configured.
	DefaultServiceName = "travel-booking"

	// DefaultSampleRate is the default sampling rate (1% = 0.01).
	DefaultSampleRate = 0.01

	// DefaultOTLPEndpoint is the default Jaeger OTLP gRPC endpoint.
	DefaultOTLPEndpoint = "localhost:4317"

	// DefaultExportTimeout is the timeout for exporting spans.
	DefaultExportTimeout = 30 * time.Second

	// DefaultBatchTimeout is the timeout for batching spans.
	DefaultBatchTimeout = 5 * time.Second

	// DefaultMaxExportBatchSize is the max number of spans per batch.
	DefaultMaxExportBatchSize = 512

	// DefaultMaxQueueSize is the max number of spans in the export queue.
	DefaultMaxQueueSize = 2048
)

// TracingConfig holds the configuration for OpenTelemetry tracing.
type TracingConfig struct {
	// ServiceName is the name of this service (e.g., "cruise-service").
	ServiceName string

	// ServiceVersion is the version of this service.
	ServiceVersion string

	// Environment is the deployment environment (e.g., "production", "staging").
	Environment string

	// OTLPEndpoint is the Jaeger OTLP gRPC endpoint (e.g., "localhost:4317").
	OTLPEndpoint string

	// SampleRate is the sampling rate for traces (0.0 to 1.0).
	// 0.01 = 1% sampling in production.
	SampleRate float64

	// Propagators defines the context propagation format.
	// Default: W3C TraceContext + Baggage.
	Propagators []string
}

// DefaultTracingConfig returns a TracingConfig with sensible defaults.
func DefaultTracingConfig(serviceName string) TracingConfig {
	return TracingConfig{
		ServiceName:    serviceName,
		ServiceVersion: "1.0.0",
		Environment:    "production",
		OTLPEndpoint:   DefaultOTLPEndpoint,
		SampleRate:     DefaultSampleRate,
		Propagators:    []string{"tracecontext", "baggage"},
	}
}

// InitTracing initializes the OpenTelemetry tracing SDK and returns a shutdown
// function that must be called on service shutdown to flush pending spans.
//
// Usage:
//
//	func main() {
//	    shutdown, err := middleware.InitTracing(middleware.DefaultTracingConfig("cruise-service"))
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    defer shutdown()
//	    // ... start server
//	}
func InitTracing(cfg TracingConfig) (func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultExportTimeout)
	defer cancel()

	// Create OTLP gRPC exporter (connects to Jaeger)
	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(cfg.OTLPEndpoint),
		otlptracegrpc.WithInsecure(), // No TLS for local Jaeger
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP exporter: %w", err)
	}

	// Create resource with service information
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			semconv.DeploymentEnvironmentName(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// Create trace provider with sampling
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter,
			sdktrace.WithBatchTimeout(DefaultBatchTimeout),
			sdktrace.WithMaxExportBatchSize(DefaultMaxExportBatchSize),
			sdktrace.WithMaxQueueSize(DefaultMaxQueueSize),
		),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(
			sdktrace.ParentBased(
				sdktrace.TraceIDRatioBased(cfg.SampleRate),
			),
		),
	)

	// Set global trace provider and propagators
	otel.SetTracerProvider(tp)

	// Set W3C TraceContext + Baggage propagators
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)

	// Return shutdown function
	shutdown := func() {
		ctx, cancel := context.WithTimeout(context.Background(), DefaultExportTimeout)
		defer cancel()
		if err := tp.Shutdown(ctx); err != nil {
			// Use fmt since logger may not be available during shutdown
			fmt.Printf("ERROR: failed to shutdown trace provider: %v\n", err)
		}
	}

	return shutdown, nil
}

// TracingMiddleware creates a Gin middleware that traces HTTP requests.
//
// For each request, it:
//   - Extracts trace context from incoming headers (W3C TraceContext)
//   - Creates a new span with HTTP attributes (method, path, status, duration)
//   - Injects Trace ID and Span ID into the request context
//   - Adds Trace ID to response headers for debugging
//
// The span name follows the pattern: "HTTP {METHOD} {path}"
// Example: "HTTP GET /api/v1/cruise/ships"
type TracingMiddleware struct {
	tracer trace.Tracer
	logger *zap.Logger
}

// NewTracingMiddleware creates a new TracingMiddleware for the given service.
func NewTracingMiddleware(serviceName string, logger *zap.Logger) *TracingMiddleware {
	return &TracingMiddleware{
		tracer: otel.Tracer(serviceName),
		logger: logger,
	}
}

// Handler returns a Gin middleware that creates spans for HTTP requests.
func (tm *TracingMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract trace context from incoming headers
		ctx := otel.GetTextMapPropagator().Extract(
			c.Request.Context(),
			propagation.HeaderCarrier(c.Request.Header),
		)

		// Get route pattern for span name (avoid high cardinality)
		path := c.FullPath()
		if path == "" {
			path = "unknown"
		}

		// Create span
		spanName := fmt.Sprintf("HTTP %s %s", c.Request.Method, path)
		ctx, span := tm.tracer.Start(ctx, spanName,
			trace.WithAttributes(
				semconv.HTTPRequestMethodKey.String(c.Request.Method),
				semconv.URLPath(c.Request.URL.Path),
				semconv.HTTPRoute(path),
				semconv.HTTPResponseStatusCode(c.Writer.Status()),
				semconv.UserAgentOriginal(c.Request.UserAgent()),
			),
			trace.WithSpanKind(trace.SpanKindServer),
		)
		defer span.End()

		// Store trace context in request
		c.Request = c.Request.WithContext(ctx)

		// Add Trace ID to response headers for debugging
		traceID := span.SpanContext().TraceID().String()
		spanID := span.SpanContext().SpanID().String()
		c.Header("X-Trace-ID", traceID)
		c.Header("X-Span-ID", spanID)

		// Store in Gin context for downstream use
		c.Set("trace_id", traceID)
		c.Set("span_id", spanID)

		// Process request
		start := time.Now()
		c.Next()
		duration := time.Since(start)

		// Update span with response attributes
		status := c.Writer.Status()
		span.SetAttributes(
			semconv.HTTPResponseStatusCode(status),
			attribute.Float64("http.duration_ms", float64(duration.Milliseconds())),
		)

		// Mark span as error if 5xx
		if status >= 500 {
			span.SetAttributes(attribute.Bool("error", true))
			span.SetStatus(2, fmt.Sprintf("HTTP %d", status))
		}

		// Log trace info for structured logging integration
		if tm.logger != nil {
			tm.logger.Debug("request traced",
				zap.String("trace_id", traceID),
				zap.String("span_id", spanID),
				zap.String("method", c.Request.Method),
				zap.String("path", path),
				zap.Int("status", status),
				zap.Duration("duration", duration),
			)
		}
	}
}

// GetTraceID extracts the Trace ID from the Gin context.
// Returns empty string if no trace is available.
func GetTraceID(c *gin.Context) string {
	if traceID, exists := c.Get("trace_id"); exists {
		if id, ok := traceID.(string); ok {
			return id
		}
	}
	return ""
}

// GetSpanID extracts the Span ID from the Gin context.
// Returns empty string if no span is available.
func GetSpanID(c *gin.Context) string {
	if spanID, exists := c.Get("span_id"); exists {
		if id, ok := spanID.(string); ok {
			return id
		}
	}
	return ""
}

// GetSpanFromContext returns the current span from a context.
// Useful for creating child spans in service/repository layers.
func GetSpanFromContext(ctx context.Context) trace.Span {
	return trace.SpanFromContext(ctx)
}

// StartSpan creates a new child span from the context.
// Use this in service/repository layers to create sub-spans.
//
// Example:
//
//	func (s *CruiseService) GetShip(ctx context.Context, id uint) (*CruiseShip, error) {
//	    ctx, span := middleware.StartSpan(ctx, "CruiseService.GetShip")
//	    defer span.End()
//	    // ... business logic
//	}
func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	return otel.Tracer("").Start(ctx, name, opts...)
}
