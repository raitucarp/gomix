package gomix

import (
	"context"
	"fmt"
)

// Jobs lets the app run jobs in the background: each job's Enqueue adds a
// run to the app's JobQueue, and workers run them while the server runs,
// starting after the OnServerStart hooks and stopping, with the work
// under way allowed to finish, before the OnServerShutdown hooks.
//
//	App(Jobs(sendWelcome, resizeImage), JobWorkers(8), Web(...))
func Jobs(jobs ...BackgroundJob) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			runner := app.jobRunner()
			for _, job := range jobs {
				if _, taken := runner.jobs[job.Name()]; taken {
					panic(fmt.Sprintf("gomix: Jobs: two jobs are called %q", job.Name()))
				}
				runner.jobs[job.Name()] = job
			}
		}
	}
}

// JobWorkers is how many jobs run at once: 4 unless given.
func JobWorkers(workers int) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.jobRunner().workers = max(workers, 1)
		}
	}
}

// JobsStoredIn keeps the app's waiting jobs in queue, such as one in a
// database that outlives the process: in memory unless given.
func JobsStoredIn(queue JobQueue) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.jobRunner().queue = queue
		}
	}
}

// Scheduled runs task, called name, each time schedule comes while the
// server runs; a run still going when the next time comes skips it. A
// task that needs retries enqueues a job.
//
//	Scheduled("clean sessions", Daily().At(3, 30), cleanSessions)
//	Scheduled("send digest", Weekly(time.Monday).At(8, 0), func(ctx context.Context) error {
//		return sendDigest.Enqueue(ctx, Digest{Week: thisWeek()})
//	})
func Scheduled(name string, schedule Schedule, task func(ctx context.Context) error) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			runner := app.jobRunner()
			runner.tasks = append(runner.tasks, scheduledTask{name: name, schedule: schedule, task: task})
		}
	}
}
