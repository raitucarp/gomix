package htmx

import (
	"strconv"
	"time"
)

// formatDuration writes a duration as htmx reads it: whole seconds as
// "2s", anything else in milliseconds, such as "500ms".
func formatDuration(duration time.Duration) string {
	if duration%time.Second == 0 {
		return strconv.FormatInt(int64(duration/time.Second), 10) + "s"
	}
	return strconv.FormatInt(duration.Milliseconds(), 10) + "ms"
}
