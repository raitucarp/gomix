package gomix

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Telemetry is where an app's traces and metrics go: an adapter over
// OpenTelemetry, or over any other system, which gomix calls without
// knowing it. gomix starts a span for every request, every background
// job and every span a handler starts with StartSpan, and records a
// measurement of each request and job once done.
//
// An adapter over OpenTelemetry reads the trace context a request
// carries, such as its traceparent header, in StartRequest, and turns
// the attributes, slog's, into its own.
type Telemetry interface {
	// StartRequest starts the span of request, answered under the context
	// it returns.
	StartRequest(request *http.Request) (context.Context, TelemetrySpan)
	// StartSpan starts a span called name under ctx.
	StartSpan(ctx context.Context, name string, attributes ...slog.Attr) (context.Context, TelemetrySpan)
	// Record takes a measurement, such as a request's duration.
	Record(ctx context.Context, measurement Measurement)
}

// TelemetrySpan is a span of work Telemetry started.
type TelemetrySpan interface {
	// SetAttributes describes the span further.
	SetAttributes(attributes ...slog.Attr)
	// RecordError notes that the work failed, and why.
	RecordError(err error)
	// End ends the span.
	End()
}

// MeasurementName names what a Measurement measures.
type MeasurementName string

// The measurements gomix records.
const (
	// MeasurementRequest is a request answered: its duration, with its
	// method, status and size as attributes.
	MeasurementRequest MeasurementName = "gomix.request"
	// MeasurementJob is a background job run: its duration, with its
	// queue, kind and outcome as attributes.
	MeasurementJob MeasurementName = "gomix.job"
)

// Measurement is one measurement: what it measures, how long it took,
// and what describes it.
type Measurement struct {
	Name       MeasurementName
	Duration   time.Duration
	Attributes []slog.Attr
}

// telemetryKey keeps the app's Telemetry in a request's context.
type telemetryKey struct{}

// WithTelemetry sends the app's traces and metrics to telemetry: a span
// and a measurement for every request, and for every background job.
//
//	App(WithTelemetry(otelAdapter), Web(...))
func WithTelemetry(telemetry Telemetry) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.telemetry = telemetry
			app.addLayer(layerTelemetry, telemetryLayer(telemetry))
		}
	}
}

// telemetryLayer starts each request's span and measures it once
// answered.
func telemetryLayer(telemetry Telemetry) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			started := time.Now()
			ctx, span := telemetry.StartRequest(request)
			request = request.WithContext(context.WithValue(ctx, telemetryKey{}, telemetry))
			response := &recordedResponse{ResponseWriter: writer}
			defer func() {
				status := response.finalStatus()
				attributes := []slog.Attr{
					slog.String("http.request.method", request.Method),
					slog.Int("http.response.status_code", status),
					slog.Int64("http.response.body.size", response.written),
				}
				span.SetAttributes(attributes...)
				span.End()
				telemetry.Record(ctx, Measurement{Name: MeasurementRequest, Duration: time.Since(started), Attributes: attributes})
			}()
			next.ServeHTTP(response, request)
		})
	}
}

// StartSpan starts a span called name under ctx, in the Telemetry of the
// app ctx's request belongs to; end it when the work is done. Without
// Telemetry it does nothing, so handlers call it freely.
//
//	ctx, span := StartSpan(page.Request().Context(), "load basket")
//	defer span.End()
func StartSpan(ctx context.Context, name string, attributes ...slog.Attr) (context.Context, TelemetrySpan) {
	telemetry, found := ctx.Value(telemetryKey{}).(Telemetry)
	if !found {
		return ctx, quietSpan{}
	}
	return telemetry.StartSpan(ctx, name, attributes...)
}

// quietSpan is the span of an app without Telemetry: it does nothing.
type quietSpan struct{}

func (quietSpan) SetAttributes(...slog.Attr) {}
func (quietSpan) RecordError(error)          {}
func (quietSpan) End()                       {}
