package file_upload

// Capture asks a phone to take the file with its camera.
type Capture string

const (
	// CaptureUser uses the camera facing the user.
	CaptureUser Capture = "user"
	// CaptureEnvironment uses the camera facing away from the user.
	CaptureEnvironment Capture = "environment"
)
