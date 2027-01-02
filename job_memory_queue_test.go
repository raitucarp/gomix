package gomix

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTheMemoryQueueGivesTheSoonestJobFirst(t *testing.T) {
	queue := NewMemoryJobQueue()
	now := time.Now()
	ctx := context.Background()
	queue.Push(ctx, QueuedJob{Job: "later", RunAt: now.Add(-time.Second)})
	queue.Push(ctx, QueuedJob{Job: "first", RunAt: now.Add(-time.Minute)})
	queue.Push(ctx, QueuedJob{Job: "second", RunAt: now.Add(-time.Minute)})
	for _, want := range []string{"first", "second", "later"} {
		job, err := queue.Pop(ctx)
		if err != nil || job.Job != want || job.Identifier == "" {
			t.Fatalf("popped %+v, %v; want %s", job, err, want)
		}
	}
	if queue.Count() != 0 {
		t.Errorf("%d jobs left", queue.Count())
	}
}

func TestTheMemoryQueueWaitsForAJobsTime(t *testing.T) {
	queue := NewMemoryJobQueue()
	ctx := context.Background()
	queue.Push(ctx, QueuedJob{Job: "soon", RunAt: time.Now().Add(30 * time.Millisecond)})
	popped := make(chan QueuedJob, 1)
	go func() {
		job, _ := queue.Pop(ctx)
		popped <- job
	}()
	select {
	case job := <-popped:
		t.Fatalf("%s came before its time", job.Job)
	case <-time.After(10 * time.Millisecond):
	}
	queue.Push(ctx, QueuedJob{Job: "now", RunAt: time.Now()})
	if job := <-popped; job.Job != "now" {
		t.Errorf("a job pushed while waiting gave way to %s", job.Job)
	}
	if job, _ := queue.Pop(ctx); job.Job != "soon" {
		t.Errorf("popped %s", job.Job)
	}
}

func TestTheMemoryQueueStopsWaitingWithItsContext(t *testing.T) {
	queue := NewMemoryJobQueue()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := queue.Pop(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("an empty queue gave %v", err)
	}
}
