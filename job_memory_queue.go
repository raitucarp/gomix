package gomix

import (
	"container/heap"
	"context"
	"sync"
	"time"
)

// MemoryJobQueue keeps jobs in memory, soonest first. It is the app's
// default JobQueue: right for one server, and for work that may be lost
// when the process ends.
type MemoryJobQueue struct {
	mutex   sync.Mutex
	waiting jobHeap
	// pushes counts the jobs pushed, to keep jobs due at once in order.
	pushes uint64
	// pushed is closed and replaced whenever a job is pushed, waking the
	// workers waiting in Pop.
	pushed chan struct{}
	now    func() time.Time
}

// NewMemoryJobQueue is an empty queue in memory.
func NewMemoryJobQueue() *MemoryJobQueue {
	return &MemoryJobQueue{pushed: make(chan struct{}), now: time.Now}
}

// Push adds job, to run at job.RunAt.
func (queue *MemoryJobQueue) Push(ctx context.Context, job QueuedJob) error {
	if job.Identifier == "" {
		job.Identifier = randomToken()
	}
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	queue.pushes++
	heap.Push(&queue.waiting, waitingJob{job: job, order: queue.pushes})
	close(queue.pushed)
	queue.pushed = make(chan struct{})
	return nil
}

// Pop takes the soonest job once its time has come, waiting until ctx
// ends.
func (queue *MemoryJobQueue) Pop(ctx context.Context) (QueuedJob, error) {
	for {
		queue.mutex.Lock()
		pushed := queue.pushed
		var timer *time.Timer
		var wait <-chan time.Time
		if len(queue.waiting) > 0 {
			soonest := queue.waiting[0].job
			delay := soonest.RunAt.Sub(queue.now())
			if delay <= 0 {
				heap.Pop(&queue.waiting)
				queue.mutex.Unlock()
				return soonest, nil
			}
			timer = time.NewTimer(delay)
			wait = timer.C
		}
		queue.mutex.Unlock()
		select {
		case <-ctx.Done():
		case <-pushed:
		case <-wait:
		}
		if timer != nil {
			timer.Stop()
		}
		if err := ctx.Err(); err != nil {
			return QueuedJob{}, err
		}
	}
}

// Finish does nothing: a popped job has already left the queue.
func (queue *MemoryJobQueue) Finish(context.Context, QueuedJob) error { return nil }

// Count is how many jobs wait in the queue.
func (queue *MemoryJobQueue) Count() int {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	return len(queue.waiting)
}

// waitingJob is a job in the queue, and its place in the order pushed.
type waitingJob struct {
	job   QueuedJob
	order uint64
}

// jobHeap orders jobs soonest first, and in the order pushed among jobs
// due at once.
type jobHeap []waitingJob

func (jobs jobHeap) Len() int { return len(jobs) }
func (jobs jobHeap) Less(first, second int) bool {
	if jobs[first].job.RunAt.Equal(jobs[second].job.RunAt) {
		return jobs[first].order < jobs[second].order
	}
	return jobs[first].job.RunAt.Before(jobs[second].job.RunAt)
}
func (jobs jobHeap) Swap(first, second int) {
	jobs[first], jobs[second] = jobs[second], jobs[first]
}
func (jobs *jobHeap) Push(job any) { *jobs = append(*jobs, job.(waitingJob)) }
func (jobs *jobHeap) Pop() any {
	old := *jobs
	last := old[len(old)-1]
	*jobs = old[:len(old)-1]
	return last
}
