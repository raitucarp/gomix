package gomix

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestRequestLogWritesAnEntryPerRequest(t *testing.T) {
	var written bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&written, nil))
	handler := AppHandler(RequestLog(logger, RequestLogSkips("/health")), Web(
		PageAt("/", PageComponent(func(page *Page) components.IsComponent {
			LoggerOf(page).Info("rendering")
			return element.Text("home")
		})),
		PageAt("/health", textPage("ok")),
	))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("X-Request-Id", "trace-7")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/missing", nil))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Header().Get("X-Request-Id") != "trace-7" {
		t.Errorf("the response's identifier is %q", recorder.Header().Get("X-Request-Id"))
	}
	var entries []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(written.String()), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		entries = append(entries, entry)
	}
	if len(entries) != 3 {
		t.Fatalf("%d entries, want the handler's and two requests': %s", len(entries), written.String())
	}
	if entries[0]["msg"] != "rendering" || entries[0]["request_id"] != "trace-7" {
		t.Errorf("the handler's entry is %v", entries[0])
	}
	if entries[1]["path"] != "/" || entries[1]["status"] != float64(200) || entries[1]["level"] != "INFO" {
		t.Errorf("the page's entry is %v", entries[1])
	}
	if entries[2]["status"] != float64(404) || entries[2]["level"] != "WARN" || entries[2]["request_id"] == "" {
		t.Errorf("the missing page's entry is %v", entries[2])
	}
}

// recordingTelemetry keeps what gomix tells it.
type recordingTelemetry struct {
	mutex        sync.Mutex
	spans        []string
	ended        int
	measurements []Measurement
}

type recordingSpan struct {
	telemetry *recordingTelemetry
}

func (telemetry *recordingTelemetry) StartRequest(request *http.Request) (context.Context, TelemetrySpan) {
	return telemetry.StartSpan(request.Context(), "request "+request.Method)
}

func (telemetry *recordingTelemetry) StartSpan(ctx context.Context, name string, attributes ...slog.Attr) (context.Context, TelemetrySpan) {
	telemetry.mutex.Lock()
	defer telemetry.mutex.Unlock()
	telemetry.spans = append(telemetry.spans, name)
	return ctx, recordingSpan{telemetry}
}

func (telemetry *recordingTelemetry) Record(ctx context.Context, measurement Measurement) {
	telemetry.mutex.Lock()
	defer telemetry.mutex.Unlock()
	telemetry.measurements = append(telemetry.measurements, measurement)
}

func (span recordingSpan) SetAttributes(...slog.Attr) {}
func (span recordingSpan) RecordError(error)          {}
func (span recordingSpan) End() {
	span.telemetry.mutex.Lock()
	defer span.telemetry.mutex.Unlock()
	span.telemetry.ended++
}

func TestTelemetrySeesEveryRequestAndTheSpansHandlersStart(t *testing.T) {
	telemetry := &recordingTelemetry{}
	handler := AppHandler(WithTelemetry(telemetry), Web(PageAt("/", PageComponent(func(page *Page) components.IsComponent {
		_, span := StartSpan(page.Request().Context(), "load basket")
		span.End()
		return element.Text("home")
	}))))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if strings.Join(telemetry.spans, ",") != "request GET,load basket" || telemetry.ended != 2 {
		t.Errorf("spans %v, %d ended", telemetry.spans, telemetry.ended)
	}
	if len(telemetry.measurements) != 1 || telemetry.measurements[0].Name != MeasurementRequest {
		t.Fatalf("measurements %+v", telemetry.measurements)
	}
	attributes := slog.GroupValue(telemetry.measurements[0].Attributes...).String()
	if !strings.Contains(attributes, "http.response.status_code=200") {
		t.Errorf("the measurement says %s", attributes)
	}
}

func TestStartSpanWithoutTelemetryDoesNothing(t *testing.T) {
	ctx, span := StartSpan(context.Background(), "nothing")
	span.SetAttributes(slog.Int("a", 1))
	span.RecordError(nil)
	span.End()
	if ctx != context.Background() {
		t.Error("a span without telemetry changed the context")
	}
}
