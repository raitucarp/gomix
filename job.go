package gomix

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Job is work the app runs in the background, away from the request that
// asks for it, given a Payload of its own type: an email to send, an
// image to resize. A job that fails runs again, after a wait that
// doubles, until its retries are spent.
//
//	var sendWelcome = NewJob("send welcome", func(ctx context.Context, mail Welcome) error {
//		return mailer.Send(ctx, mail.Address, mail.Name)
//	}).Retries(5)
//
//	App(Jobs(sendWelcome), Web(...))
//
//	// in a handler:
//	err := sendWelcome.Enqueue(page.Request().Context(), Welcome{Address: address, Name: name})
type Job[Payload any] struct {
	name    string
	run     func(ctx context.Context, payload Payload) error
	retries int
	backoff time.Duration
	timeout time.Duration
}

// BackgroundJob is a Job of any payload, as Jobs takes them.
type BackgroundJob interface {
	// Name is the job's name, unique in the app.
	Name() string
	policy() jobPolicy
	perform(ctx context.Context, payload json.RawMessage) error
}

// jobPolicy is how a job retries and how long a run may take.
type jobPolicy struct {
	retries int
	backoff time.Duration
	timeout time.Duration
}

const (
	// defaultJobRetries is how many times a failed job runs again unless
	// Retries says otherwise.
	defaultJobRetries = 3
	// defaultJobBackoff is the wait before a job's first retry unless
	// Backoff says otherwise.
	defaultJobBackoff = time.Second
	// longestJobBackoff caps the doubling wait between retries.
	longestJobBackoff = time.Hour
)

// NewJob is a job called name, unique in the app, that does run.
func NewJob[Payload any](name string, run func(ctx context.Context, payload Payload) error) *Job[Payload] {
	return &Job[Payload]{name: name, run: run, retries: defaultJobRetries, backoff: defaultJobBackoff}
}

// Name is the job's name.
func (job *Job[Payload]) Name() string { return job.name }

// Retries is how many times the job runs again after it fails: 3 unless
// given, and 0 for a job that runs once whatever happens.
func (job *Job[Payload]) Retries(retries int) *Job[Payload] {
	job.retries = max(retries, 0)
	return job
}

// Backoff is the wait before the job's first retry, doubled before each
// retry after, up to an hour: a second unless given.
func (job *Job[Payload]) Backoff(first time.Duration) *Job[Payload] {
	job.backoff = first
	return job
}

// Timeout is how long one run may take before its context ends: no limit
// unless given.
func (job *Job[Payload]) Timeout(timeout time.Duration) *Job[Payload] {
	job.timeout = timeout
	return job
}

// Enqueue asks the app ctx belongs to, through a request's, a job's or a
// lifecycle hook's context, to run the job with payload as soon as a
// worker is free.
func (job *Job[Payload]) Enqueue(ctx context.Context, payload Payload) error {
	return job.EnqueueAfter(ctx, 0, payload)
}

// EnqueueAfter asks the app ctx belongs to to run the job with payload
// once delay has passed.
func (job *Job[Payload]) EnqueueAfter(ctx context.Context, delay time.Duration, payload Payload) error {
	runner, found := ctx.Value(jobRunnerKey{}).(*jobRunner)
	if !found {
		return fmt.Errorf("gomix: job %q: the context belongs to no app that runs jobs: add Jobs to the app", job.name)
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gomix: job %q: %w", job.name, err)
	}
	return runner.push(ctx, job.name, encoded, delay)
}

func (job *Job[Payload]) policy() jobPolicy {
	return jobPolicy{retries: job.retries, backoff: job.backoff, timeout: job.timeout}
}

func (job *Job[Payload]) perform(ctx context.Context, encoded json.RawMessage) error {
	var payload Payload
	if err := json.Unmarshal(encoded, &payload); err != nil {
		return StopRetrying(fmt.Errorf("the payload does not fit: %w", err))
	}
	return job.run(ctx, payload)
}

// retryDelay is how long a job waits before the retry after attempt.
func (policy jobPolicy) retryDelay(attempt int) time.Duration {
	delay := policy.backoff
	for range attempt {
		delay *= 2
		if delay >= longestJobBackoff {
			return longestJobBackoff
		}
	}
	return min(delay, longestJobBackoff)
}

// StopRetrying marks err as a failure no retry would mend, such as a
// payload naming a user deleted since: the job fails for good at once.
func StopRetrying(err error) error {
	if err == nil {
		return nil
	}
	return finalJobError{err}
}

// finalJobError is a job's failure that no retry would mend.
type finalJobError struct{ error }

func (failure finalJobError) Unwrap() error { return failure.error }
