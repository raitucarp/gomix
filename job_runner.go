package gomix

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// jobRunnerKey keeps the app's job runner in a context, for Enqueue.
type jobRunnerKey struct{}

// jobRunner works an app's job queue and runs its scheduled tasks while
// the server runs.
type jobRunner struct {
	app     *Application
	queue   JobQueue
	workers int
	jobs    map[string]BackgroundJob
	tasks   []scheduledTask

	mutex sync.Mutex
	// popping ends when the runner stops taking work; working ends only
	// when the shutdown's time is up, cutting off the work under way.
	popping     context.Context
	stopPopping context.CancelFunc
	working     context.Context
	stopWorking context.CancelFunc
	running     sync.WaitGroup
	started     bool
}

// scheduledTask is work run on a schedule.
type scheduledTask struct {
	name     string
	schedule Schedule
	task     func(ctx context.Context) error
}

// defaultJobWorkers is how many jobs run at once unless JobWorkers says
// otherwise.
const defaultJobWorkers = 4

// jobRunner is the app's job runner, made the first time it is asked for:
// it joins the app's lifecycle and puts itself in every request's context.
func (app *Application) jobRunner() *jobRunner {
	if app.jobs != nil {
		return app.jobs
	}
	runner := &jobRunner{app: app, queue: NewMemoryJobQueue(), workers: defaultJobWorkers, jobs: map[string]BackgroundJob{}}
	app.jobs = runner
	app.lifecycle.services = append(app.lifecycle.services, runner)
	app.addLayer(layerJobs, runner.layer)
	return runner
}

// layer puts the runner in each request's context, for Enqueue.
func (runner *jobRunner) layer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		next.ServeHTTP(writer, request.WithContext(runner.within(request.Context())))
	})
}

// within is ctx carrying the runner, and the app's telemetry.
func (runner *jobRunner) within(ctx context.Context) context.Context {
	ctx = context.WithValue(ctx, jobRunnerKey{}, runner)
	if runner.app.telemetry != nil {
		ctx = context.WithValue(ctx, telemetryKey{}, runner.app.telemetry)
	}
	return ctx
}

// push queues a run of the job called name, after delay.
func (runner *jobRunner) push(ctx context.Context, name string, payload json.RawMessage, delay time.Duration) error {
	if _, known := runner.jobs[name]; !known {
		return fmt.Errorf("gomix: job %q: the app does not run it: add it to Jobs", name)
	}
	return runner.queue.Push(ctx, QueuedJob{Job: name, Payload: payload, RunAt: time.Now().Add(delay)})
}

// start sets the workers and the scheduled tasks going.
func (runner *jobRunner) start(ctx context.Context) error {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	if runner.started {
		return nil
	}
	runner.started = true
	runner.popping, runner.stopPopping = context.WithCancel(context.Background())
	runner.working, runner.stopWorking = context.WithCancel(runner.within(context.Background()))
	if len(runner.jobs) > 0 {
		for range runner.workers {
			runner.running.Go(runner.work)
		}
	}
	for _, task := range runner.tasks {
		runner.running.Go(func() { runner.keep(task) })
	}
	return nil
}

// stop takes no more work and waits for the work under way until
// deadline, then cuts it off.
func (runner *jobRunner) stop(deadline context.Context) error {
	runner.mutex.Lock()
	started := runner.started
	runner.started = false
	runner.mutex.Unlock()
	if !started {
		return nil
	}
	runner.stopPopping()
	finished := make(chan struct{})
	go func() {
		runner.running.Wait()
		close(finished)
	}()
	defer runner.stopWorking()
	select {
	case <-finished:
	case <-deadline.Done():
		runner.stopWorking()
		return fmt.Errorf("gomix: jobs still running: %w", deadline.Err())
	}
	if memory, inMemory := runner.queue.(*MemoryJobQueue); inMemory && memory.Count() > 0 {
		runner.app.logOf().Warn("jobs left unrun", slog.Int("count", memory.Count()))
	}
	return nil
}

// work runs queued jobs, one at a time, until the runner stops.
func (runner *jobRunner) work() {
	for {
		queued, err := runner.queue.Pop(runner.popping)
		if runner.popping.Err() != nil {
			return
		}
		if err != nil {
			runner.app.logOf().Error("job queue", slog.Any("error", err))
			select {
			case <-time.After(time.Second):
			case <-runner.popping.Done():
				return
			}
			continue
		}
		runner.perform(queued)
	}
}

// perform runs one queued job, and queues its retry when it fails.
func (runner *jobRunner) perform(queued QueuedJob) {
	logger := runner.app.logOf().With(slog.String("job", queued.Job), slog.Int("attempt", queued.Attempt+1))
	defer func() {
		if err := runner.queue.Finish(runner.working, queued); err != nil {
			logger.Error("job queue", slog.Any("error", err))
		}
	}()
	job, known := runner.jobs[queued.Job]
	if !known {
		logger.Error("job failed", slog.Any("error", errors.New("the app does not run it")))
		return
	}
	policy := job.policy()
	err := runner.measure(queued.Job, policy.timeout, func(ctx context.Context) error {
		return job.perform(ctx, queued.Payload)
	})
	if err == nil {
		return
	}
	if _, final := errors.AsType[finalJobError](err); final || queued.Attempt >= policy.retries || runner.working.Err() != nil {
		logger.Error("job failed", slog.Any("error", err))
		return
	}
	retry := queued
	retry.Attempt++
	retry.RunAt = time.Now().Add(policy.retryDelay(queued.Attempt))
	logger.Warn("job will retry", slog.Any("error", err), slog.Time("at", retry.RunAt))
	if err := runner.queue.Push(runner.working, retry); err != nil {
		logger.Error("job queue", slog.Any("error", err))
	}
}

// keep runs task each time its schedule comes, until the runner stops; a
// run that lasts past the next time skips it.
func (runner *jobRunner) keep(task scheduledTask) {
	logger := runner.app.logOf().With(slog.String("task", task.name))
	for {
		next := task.schedule.Next(time.Now())
		if next.IsZero() {
			return
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-runner.popping.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if err := runner.measure(task.name, 0, task.task); err != nil {
			logger.Error("scheduled task failed", slog.Any("error", err))
		}
	}
}

// measure runs work as name, within timeout when there is one, in a span
// of the app's telemetry, and turns a panic into an error.
func (runner *jobRunner) measure(name string, timeout time.Duration, work func(ctx context.Context) error) (err error) {
	ctx := runner.working
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	started := time.Now()
	telemetry := runner.app.telemetry
	var span TelemetrySpan = quietSpan{}
	if telemetry != nil {
		ctx, span = telemetry.StartSpan(ctx, name, slog.String("gomix.job.name", name))
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic: %v", recovered)
		}
		if err != nil {
			span.RecordError(err)
		}
		span.End()
		if telemetry != nil {
			telemetry.Record(ctx, Measurement{
				Name:     MeasurementJob,
				Duration: time.Since(started),
				Attributes: []slog.Attr{
					slog.String("gomix.job.name", name),
					slog.Bool("gomix.job.failed", err != nil),
				},
			})
		}
	}()
	return work(ctx)
}
