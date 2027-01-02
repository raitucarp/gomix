package guide

import _ "embed"

// The background jobs guide's code, shown but not run there: this site
// is static, and jobs run beside a server.
var (
	//go:embed snippets/jobs_define.txt
	jobsDefineSnippet string
	//go:embed snippets/jobs_app.txt
	jobsAppSnippet string
	//go:embed snippets/jobs_queue.txt
	jobsQueueSnippet string
	//go:embed snippets/jobs_schedule.txt
	jobsScheduleSnippet string
)
