package http

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"go-finance-htmx/internal/auth"
	"go-finance-htmx/internal/observability"
)

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = uuid.New().String()
		}
		ctx := r.Context()
		ctx = context.WithValue(ctx, observability.RequestIDKey, id)
		r = r.WithContext(ctx)
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r)
	})
}

func Tracing(serviceName string) func(next http.Handler) http.Handler {
	tracer := otel.Tracer(serviceName)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, span := tracer.Start(r.Context(), r.Method+" "+r.URL.Path,
				trace.WithAttributes(
					attribute.String("http.method", r.Method),
					attribute.String("http.url", r.URL.String()),
				))
			defer span.End()
			if span.SpanContext().HasTraceID() {
				ctx = context.WithValue(ctx, observability.TraceIDKey, span.SpanContext().TraceID().String())
			}
			r = r.WithContext(ctx)
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			span.SetAttributes(attribute.Int("http.status_code", ww.Status()))
			if ww.Status() >= 400 {
				span.SetStatus(codes.Error, "")
			}
		})
	}
}

func Logger(log *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			dur := time.Since(start)
			l := observability.LoggerFromRequest(r.Context(), log)
			l.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"duration_ms", dur.Milliseconds(),
			)
		})
	}
}

type httpMetrics struct {
	once          sync.Once
	requestCount  metric.Int64Counter
	requestDur    metric.Float64Histogram
	serviceName   string
}

func (m *httpMetrics) init() {
	meter := otel.Meter(m.serviceName)
	m.requestCount, _ = meter.Int64Counter("http.server.request.count", metric.WithDescription("Total HTTP requests"))
	m.requestDur, _ = meter.Float64Histogram("http.server.request.duration", metric.WithDescription("HTTP request duration in seconds"), metric.WithUnit("s"))
}

// Metrics records request count and duration for Prometheus via OpenTelemetry.
func Metrics(serviceName string) func(next http.Handler) http.Handler {
	m := &httpMetrics{serviceName: serviceName}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m.once.Do(m.init)
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			dur := time.Since(start).Seconds()
			ctx := r.Context()
			attrs := attribute.NewSet(
				attribute.String("http.method", r.Method),
				attribute.Int("http.status_code", ww.Status()),
			)
			m.requestCount.Add(ctx, 1, metric.WithAttributeSet(attrs))
			m.requestDur.Record(ctx, dur, metric.WithAttributeSet(attrs))
		})
	}
}

func RequireAuth(store *auth.Store) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := store.Get(r)
			if !ok {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
			ctx := context.WithValue(r.Context(), observability.UserIDKey, userID.String())
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}