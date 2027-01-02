package gomix

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// ReadinessCheck is one thing the app needs before it takes requests,
// such as its database answering: a name, for the report, and a check
// that fails with an error when it is not ready.
type ReadinessCheck struct {
	name  string
	check func(ctx context.Context) error
}

// NewReadinessCheck checks, as readiness is asked for, that check passes.
func NewReadinessCheck(name string, check func(ctx context.Context) error) ReadinessCheck {
	return ReadinessCheck{name: name, check: check}
}

// readinessCheckTimeout is how long a check may take before it counts
// as failed.
const readinessCheckTimeout = 5 * time.Second

// healthReport is what the health and readiness routes answer with.
type healthReport struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

// HealthAt answers at path whether the app is alive: StatusOK for as long
// as the server runs, for a platform that restarts what stops answering.
//
//	App(HealthAt("/health"), ReadinessAt("/ready", databaseCheck), Web(...))
func HealthAt(path LocationPath) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.addRoute(MethodGet, path, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writeHealth(writer, http.StatusOK, healthReport{Status: "alive"})
			}))
		}
	}
}

// ReadinessAt answers at path whether the app takes requests: StatusOK
// once every check passes, and StatusServiceUnavailable, with the checks
// that failed, while one does not or while the app is stopping, so a
// load balancer sends requests elsewhere. Checks run at once, each for
// five seconds at most.
func ReadinessAt(path LocationPath, checks ...ReadinessCheck) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.addRoute(MethodGet, path, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				if app.lifecycle.draining.Load() {
					writeHealth(writer, http.StatusServiceUnavailable, healthReport{Status: "stopping"})
					return
				}
				report, ready := runChecks(request.Context(), checks)
				status := http.StatusOK
				if !ready {
					status = http.StatusServiceUnavailable
				}
				writeHealth(writer, status, report)
			}))
		}
	}
}

// runChecks runs every check at once, and reports each.
func runChecks(ctx context.Context, checks []ReadinessCheck) (healthReport, bool) {
	report := healthReport{Status: "ready", Checks: map[string]string{}}
	var mutex sync.Mutex
	var running sync.WaitGroup
	ready := true
	for _, check := range checks {
		running.Go(func() {
			checking, cancel := context.WithTimeout(ctx, readinessCheckTimeout)
			defer cancel()
			outcome := "ok"
			if err := check.check(checking); err != nil {
				outcome = err.Error()
			}
			mutex.Lock()
			defer mutex.Unlock()
			report.Checks[check.name] = outcome
			if outcome != "ok" {
				ready = false
			}
		})
	}
	running.Wait()
	if !ready {
		report.Status = "not ready"
	}
	return report, ready
}

// writeHealth answers with report, which caches must not keep.
func writeHealth(writer http.ResponseWriter, status int, report healthReport) {
	body, _ := json.Marshal(report)
	writer.Header().Set(string(HeaderContentType), string(MediaTypeJSON))
	writer.Header().Set(string(HeaderCacheControl), "no-store")
	writer.WriteHeader(status)
	writer.Write(body)
}
