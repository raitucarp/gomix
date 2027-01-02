package gomix

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type greeting struct {
	Name string `json:"name"`
}

// runJobs starts the job runner of an app declared by params, stopping it
// when the test ends, and gives a context to enqueue jobs in.
func runJobs(t *testing.T, params ...AppParam) (*Application, context.Context) {
	t.Helper()
	app := newApplication(params...)
	if err := app.runStarting(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.runStopping() })
	return app, app.jobs.within(context.Background())
}

// eventually waits for done to say yes, failing the test after a while.
func eventually(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		if done() {
			return
		}
	}
	t.Fatalf("%s did not happen", what)
}

func TestAJobRunsWithItsPayload(t *testing.T) {
	greeted := make(chan string, 1)
	greet := NewJob("greet", func(ctx context.Context, payload greeting) error {
		greeted <- payload.Name
		return nil
	})
	_, ctx := runJobs(t, Jobs(greet))
	if err := greet.Enqueue(ctx, greeting{Name: "Ada"}); err != nil {
		t.Fatal(err)
	}
	select {
	case name := <-greeted:
		if name != "Ada" {
			t.Errorf("the job got %q", name)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the job did not run")
	}
}

func TestAHandlerEnqueuesThroughItsRequest(t *testing.T) {
	var runs atomic.Int32
	greet := NewJob("greet", func(ctx context.Context, payload greeting) error {
		runs.Add(1)
		return nil
	})
	served := start(t,
		Jobs(greet),
		ServerMiddleware(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				if err := greet.Enqueue(request.Context(), greeting{Name: "Grace"}); err != nil {
					t.Error(err)
				}
				next.ServeHTTP(writer, request)
			})
		}),
	)
	response, err := http.Get(served.address + "/anything")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	eventually(t, "the job run", func() bool { return runs.Load() == 1 })
	if err := served.stopped(t); err != nil {
		t.Fatal(err)
	}
}

func TestAFailingJobRetriesUntilItSucceedsOrGivesUp(t *testing.T) {
	var flaky, broken, final, panicking atomic.Int32
	jobs := []BackgroundJob{
		NewJob("flaky", func(ctx context.Context, payload greeting) error {
			if flaky.Add(1) < 3 {
				return errors.New("not yet")
			}
			return nil
		}).Backoff(time.Millisecond),
		NewJob("broken", func(ctx context.Context, payload greeting) error {
			broken.Add(1)
			return errors.New("never")
		}).Retries(2).Backoff(time.Millisecond),
		NewJob("final", func(ctx context.Context, payload greeting) error {
			final.Add(1)
			return StopRetrying(errors.New("the user is gone"))
		}).Backoff(time.Millisecond),
		NewJob("panicking", func(ctx context.Context, payload greeting) error {
			if panicking.Add(1) == 1 {
				panic("surprise")
			}
			return nil
		}).Backoff(time.Millisecond),
	}
	app, ctx := runJobs(t, Jobs(jobs...))
	for _, job := range jobs {
		if err := app.jobs.push(ctx, job.Name(), []byte(`{}`), 0); err != nil {
			t.Fatal(err)
		}
	}
	eventually(t, "the flaky job succeeding", func() bool { return flaky.Load() == 3 })
	eventually(t, "the broken job giving up", func() bool { return broken.Load() == 3 })
	eventually(t, "the panicking job running again", func() bool { return panicking.Load() == 2 })
	time.Sleep(20 * time.Millisecond)
	if broken.Load() != 3 || final.Load() != 1 {
		t.Errorf("broken ran %d times and final %d", broken.Load(), final.Load())
	}
}

func TestBackoffDoublesUpToAnHour(t *testing.T) {
	policy := jobPolicy{backoff: time.Second}
	for attempt, want := range []time.Duration{time.Second, 2 * time.Second, 4 * time.Second} {
		if got := policy.retryDelay(attempt); got != want {
			t.Errorf("retry %d waits %s, want %s", attempt, got, want)
		}
	}
	if got := policy.retryDelay(40); got != time.Hour {
		t.Errorf("a late retry waits %s", got)
	}
}

func TestEnqueueNeedsAnAppThatRunsTheJob(t *testing.T) {
	greet := NewJob("greet", func(ctx context.Context, payload greeting) error { return nil })
	if err := greet.Enqueue(context.Background(), greeting{}); err == nil || !strings.Contains(err.Error(), "add Jobs") {
		t.Errorf("enqueued without an app: %v", err)
	}
	other := NewJob("other", func(ctx context.Context, payload greeting) error { return nil })
	_, ctx := runJobs(t, Jobs(other))
	if err := greet.Enqueue(ctx, greeting{}); err == nil || !strings.Contains(err.Error(), "add it to Jobs") {
		t.Errorf("enqueued a job the app does not run: %v", err)
	}
}

func TestManyJobsRunOnceEachWithinTheWorkers(t *testing.T) {
	const senders, each, workers = 20, 25, 8
	var mutex sync.Mutex
	seen := map[string]int{}
	var running, most atomic.Int32
	count := NewJob("count", func(ctx context.Context, payload greeting) error {
		now := running.Add(1)
		defer running.Add(-1)
		for {
			highest := most.Load()
			if now <= highest || most.CompareAndSwap(highest, now) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		mutex.Lock()
		defer mutex.Unlock()
		seen[payload.Name]++
		return nil
	})
	_, ctx := runJobs(t, Jobs(count), JobWorkers(workers))
	var sending sync.WaitGroup
	for sender := range senders {
		sending.Go(func() {
			for number := range each {
				name := string(rune('a'+sender)) + "-" + string(rune('a'+number))
				if err := count.Enqueue(ctx, greeting{Name: name}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	sending.Wait()
	eventually(t, "every job running", func() bool {
		mutex.Lock()
		defer mutex.Unlock()
		return len(seen) == senders*each
	})
	for name, times := range seen {
		if times != 1 {
			t.Errorf("%s ran %d times", name, times)
		}
	}
	if most.Load() > workers {
		t.Errorf("%d jobs ran at once with %d workers", most.Load(), workers)
	}
}

func TestStoppingWaitsForTheJobUnderWayAndThenCutsItOff(t *testing.T) {
	started := make(chan struct{}, 2)
	var finished atomic.Bool
	slow := NewJob("slow", func(ctx context.Context, payload greeting) error {
		started <- struct{}{}
		select {
		case <-time.After(50 * time.Millisecond):
			finished.Store(true)
		case <-ctx.Done():
		}
		return nil
	})
	app, ctx := runJobs(t, Jobs(slow))
	slow.Enqueue(ctx, greeting{})
	<-started
	if err := app.runStopping(); err != nil || !finished.Load() {
		t.Errorf("stopping gave %v before the job finished", err)
	}

	stuck := NewJob("stuck", func(ctx context.Context, payload greeting) error {
		started <- struct{}{}
		<-ctx.Done()
		return ctx.Err()
	})
	app, ctx = runJobs(t, Jobs(stuck), ShutdownTimeout(30*time.Millisecond))
	stuck.Enqueue(ctx, greeting{})
	<-started
	if err := app.runStopping(); err == nil || !strings.Contains(err.Error(), "jobs still running") {
		t.Errorf("a stuck job stopped with %v", err)
	}
}

func TestAScheduledTaskRunsUntilTheServerStops(t *testing.T) {
	var runs atomic.Int32
	telemetry := &recordingTelemetry{}
	app, _ := runJobs(t,
		WithTelemetry(telemetry),
		Scheduled("tick", ScheduleEvery(5*time.Millisecond), func(ctx context.Context) error {
			runs.Add(1)
			return nil
		}),
	)
	eventually(t, "a few runs", func() bool { return runs.Load() >= 3 })
	if err := app.runStopping(); err != nil {
		t.Fatal(err)
	}
	stopped := runs.Load()
	time.Sleep(20 * time.Millisecond)
	if runs.Load() != stopped {
		t.Error("the task ran after the server stopped")
	}
	telemetry.mutex.Lock()
	defer telemetry.mutex.Unlock()
	if len(telemetry.measurements) == 0 || telemetry.measurements[0].Name != MeasurementJob || telemetry.spans[0] != "tick" {
		t.Errorf("telemetry saw %v and %v", telemetry.spans, telemetry.measurements)
	}
}

func TestStartHooksMayEnqueueJobs(t *testing.T) {
	ran := make(chan struct{})
	warm := NewJob("warm", func(ctx context.Context, payload greeting) error {
		close(ran)
		return nil
	})
	runJobs(t, Jobs(warm), OnServerStart(func(ctx context.Context) error {
		return warm.Enqueue(ctx, greeting{})
	}))
	select {
	case <-ran:
	case <-time.After(5 * time.Second):
		t.Fatal("the job a start hook enqueued did not run")
	}
}

func TestTwoJobsMayNotShareAName(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("two jobs called greet were taken")
		}
	}()
	run := func(ctx context.Context, payload greeting) error { return nil }
	newApplication(Jobs(NewJob("greet", run), NewJob("greet", run)))
}
