package gomix

import (
	"context"
	"net/http"
	"sync"
	"time"
)

const (
	// UploadProgressField is the form field a FileUpload with Progress
	// names its upload in, before its files, for ReceiveUploads to report
	// on.
	UploadProgressField = "gomix-upload-progress"
	// UploadProgressPath is where a FileUpload with Progress follows its
	// upload, as an event stream.
	UploadProgressPath LocationPath = "/gomix/upload-progress"
)

// UploadProgressReport is how far an upload has come, as the progress
// stream sends it.
type UploadProgressReport struct {
	// Received and Total count the request's bytes; Total is 0 when the
	// browser did not say.
	Received int64 `json:"received"`
	Total    int64 `json:"total"`
	// Done is whether the upload ended, and Succeeded whether every file
	// was taken.
	Done      bool `json:"done"`
	Succeeded bool `json:"succeeded"`
}

// uploadProgressAddress names the upload a progress stream follows.
type uploadProgressAddress struct {
	Upload string `query:"upload"`
}

// uploadProgressRoute is where progress streams open.
var uploadProgressRoute = NewRoute[uploadProgressAddress](UploadProgressPath)

// uploadProgressKey keeps the app's upload progress in a request's
// context, for ReceiveUploads.
type uploadProgressKey struct{}

// UploadProgress reports the progress of uploads to the FileUpload
// components with Progress that sent them: ReceiveUploads counts each
// request's bytes as they arrive, and the component follows them at
// UploadProgressPath as an event stream, drawing a progress bar.
//
//	App(UploadProgress(), Web(PageAt("/photos", photosPage)))
func UploadProgress() AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			progress := &uploadProgress{trackers: map[string]*uploadTracker{}}
			app.addLayer(layerUploadProgress, func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
					next.ServeHTTP(writer, request.WithContext(context.WithValue(request.Context(), uploadProgressKey{}, progress)))
				})
			})
			app.addRoute(MethodGet, UploadProgressPath, streamHandler(app, uploadProgressRoute, progress.follow, defaultStreamSettings()))
		}
	}
}

// uploadProgressOf is the upload progress of the app ctx belongs to, or
// nil without UploadProgress.
func uploadProgressOf(ctx context.Context) *uploadProgress {
	progress, _ := ctx.Value(uploadProgressKey{}).(*uploadProgress)
	return progress
}

// uploadProgress keeps the uploads under way, by the names their
// FileUpload gave them.
type uploadProgress struct {
	mutex    sync.Mutex
	trackers map[string]*uploadTracker
}

const (
	// mostUploadsFollowed caps the uploads followed at once.
	mostUploadsFollowed = 10000
	// uploadStartWait is how long a stream waits for its upload to begin.
	uploadStartWait = 30 * time.Second
	// uploadReportInterval is how often a stream reports at most.
	uploadReportInterval = 100 * time.Millisecond
	// uploadForgetDelay is how long an ended upload is remembered, for a
	// stream that opens late.
	uploadForgetDelay = time.Minute
)

// tracker is the upload named name, made if new; nil for a name that is
// not one or when too many uploads are followed.
func (progress *uploadProgress) tracker(name string) *uploadTracker {
	if !validUploadName(name) {
		return nil
	}
	progress.mutex.Lock()
	defer progress.mutex.Unlock()
	if tracker, found := progress.trackers[name]; found {
		return tracker
	}
	if len(progress.trackers) >= mostUploadsFollowed {
		return nil
	}
	tracker := &uploadTracker{changed: make(chan struct{})}
	progress.trackers[name] = tracker
	time.AfterFunc(uploadStartWait, func() {
		if !tracker.hasStarted() {
			progress.forget(name, tracker)
		}
	})
	return tracker
}

// start marks the upload named name as begun.
func (progress *uploadProgress) start(name string) *uploadTracker {
	tracker := progress.tracker(name)
	if tracker != nil {
		tracker.begin(func() { progress.forget(name, tracker) })
	}
	return tracker
}

// forget stops following the upload named name.
func (progress *uploadProgress) forget(name string, tracker *uploadTracker) {
	progress.mutex.Lock()
	defer progress.mutex.Unlock()
	if progress.trackers[name] == tracker {
		delete(progress.trackers, name)
	}
}

// follow sends the progress of the upload the stream names until it
// ends.
func (progress *uploadProgress) follow(stream *EventStream[uploadProgressAddress, UploadProgressReport]) error {
	tracker := progress.tracker(stream.Address.Upload)
	if tracker == nil {
		return nil
	}
	waiting := time.NewTimer(uploadStartWait)
	defer waiting.Stop()
	var sent UploadProgressReport
	first := true
	for {
		report, started, changed := tracker.snapshot()
		if first || report != sent {
			if err := stream.Send(report); err != nil {
				return nil
			}
			sent, first = report, false
		}
		if report.Done {
			return nil
		}
		select {
		case <-stream.Context().Done():
			return nil
		case <-waiting.C:
			if !started {
				return nil
			}
		case <-changed:
		}
		select {
		case <-stream.Context().Done():
			return nil
		case <-time.After(uploadReportInterval):
		}
	}
}

// validUploadName is whether name could be one a FileUpload gave: up to
// 64 letters, digits, hyphens and underscores.
func validUploadName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for _, character := range name {
		switch {
		case character >= 'a' && character <= 'z', character >= 'A' && character <= 'Z',
			character >= '0' && character <= '9', character == '-', character == '_':
		default:
			return false
		}
	}
	return true
}

// uploadTracker is one upload's progress, and a channel closed whenever it
// changes.
type uploadTracker struct {
	mutex   sync.Mutex
	report  UploadProgressReport
	started bool
	changed chan struct{}
	forget  func()
}

// begin marks the upload as begun, and how to forget it once it ends.
func (tracker *uploadTracker) begin(forget func()) {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	tracker.started = true
	tracker.forget = forget
}

// hasStarted is whether the upload has begun.
func (tracker *uploadTracker) hasStarted() bool {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	return tracker.started
}

// update records that received of total bytes have arrived.
func (tracker *uploadTracker) update(received, total int64) {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	tracker.report.Received, tracker.report.Total = received, max(total, 0)
	tracker.notify()
}

// finish records that the upload ended, and forgets it after a while.
func (tracker *uploadTracker) finish(succeeded bool) {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	tracker.report.Done, tracker.report.Succeeded = true, succeeded
	tracker.notify()
	if tracker.forget != nil {
		time.AfterFunc(uploadForgetDelay, tracker.forget)
	}
}

// notify wakes the streams waiting for a change. The lock is held.
func (tracker *uploadTracker) notify() {
	close(tracker.changed)
	tracker.changed = make(chan struct{})
}

// snapshot is the upload's progress now, whether it has begun, and a
// channel closed at its next change.
func (tracker *uploadTracker) snapshot() (UploadProgressReport, bool, <-chan struct{}) {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	return tracker.report, tracker.started, tracker.changed
}
