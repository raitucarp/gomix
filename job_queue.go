package gomix

import (
	"context"
	"encoding/json"
	"time"
)

// QueuedJob is one run of a job waiting in a JobQueue: which job, what it
// is given, which attempt it is, and when it may run.
type QueuedJob struct {
	// Identifier is the queue's own name for this run, set by Push when
	// empty.
	Identifier string `json:"identifier"`
	// Job is the job's name, as NewJob gave it.
	Job string `json:"job"`
	// Payload is the job's input, as JSON.
	Payload json.RawMessage `json:"payload"`
	// Attempt counts the runs before this one: 0 for the first.
	Attempt int `json:"attempt"`
	// RunAt is when the job may run, at the soonest.
	RunAt time.Time `json:"runAt"`
}

// JobQueue keeps the jobs waiting to run. The app's default,
// NewMemoryJobQueue, keeps them in memory, which loses what has not run
// when the process ends; a queue in a database or a broker keeps them,
// and lets several servers share the work.
type JobQueue interface {
	// Push adds job to the queue, to run at job.RunAt.
	Push(ctx context.Context, job QueuedJob) error
	// Pop takes the next job whose RunAt has come, waiting for one until
	// ctx ends, when it returns ctx's error.
	Pop(ctx context.Context) (QueuedJob, error)
	// Finish says a popped job is done with: it succeeded, failed for
	// good, or was pushed again to retry. A queue that keeps jobs
	// durably gives a popped job that is never finished to a worker again.
	Finish(ctx context.Context, job QueuedJob) error
}
