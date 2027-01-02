package gomix_test

import (
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components/file_upload"
)

// The file upload cannot import gomix, which its packages import, so it
// names the progress field and address itself: they must agree.
func TestTheFileUploadFollowsTheProgressTheAppReports(t *testing.T) {
	if file_upload.ProgressField != gomix.UploadProgressField {
		t.Errorf("the component names its upload in %q, the app reads %q", file_upload.ProgressField, gomix.UploadProgressField)
	}
	if file_upload.ProgressAddress != string(gomix.UploadProgressPath) {
		t.Errorf("the component follows %q, the app reports at %q", file_upload.ProgressAddress, gomix.UploadProgressPath)
	}
}
