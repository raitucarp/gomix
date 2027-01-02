package gomix

import (
	"slices"
	"strings"
)

// UploadPolicy is what ReceiveUploads takes: how many files, how large,
// of which media types, and where they wait while the request lasts.
//
//	var avatars = NewUploadPolicy().MaximumFiles(1).MaximumFileSize(2 << 20).
//		Accept(MediaTypePNG, MediaTypeJPEG, MediaTypeWebP)
type UploadPolicy struct {
	maximumFiles     int
	maximumFileSize  int64
	maximumTotalSize int64
	accepted         []MediaType
	temporaryFolder  string
}

const (
	// defaultUploadFiles is how many files an upload takes unless
	// MaximumFiles says otherwise.
	defaultUploadFiles = 10
	// defaultUploadFileSize is how large a file may be unless
	// MaximumFileSize says otherwise: 10 MiB.
	defaultUploadFileSize = 10 << 20
	// uploadFieldsAllowance is what the form's other fields and the
	// multipart framing may add to the files' size.
	uploadFieldsAllowance = 1 << 20
)

// NewUploadPolicy takes up to 10 files of up to 10 MiB each, of any media
// type, into the system's temporary folder.
func NewUploadPolicy() *UploadPolicy {
	return &UploadPolicy{maximumFiles: defaultUploadFiles, maximumFileSize: defaultUploadFileSize}
}

// MaximumFiles is how many files the upload takes, at least one.
func (policy *UploadPolicy) MaximumFiles(count int) *UploadPolicy {
	policy.maximumFiles = max(count, 1)
	return policy
}

// MaximumFileSize is how many bytes one file may hold.
func (policy *UploadPolicy) MaximumFileSize(bytes int64) *UploadPolicy {
	policy.maximumFileSize = bytes
	return policy
}

// MaximumTotalSize is how many bytes the whole request may hold: unless
// given, as many as the most files at their largest, and a mebibyte for
// the other fields.
func (policy *UploadPolicy) MaximumTotalSize(bytes int64) *UploadPolicy {
	policy.maximumTotalSize = bytes
	return policy
}

// Accept takes only files of these media types, read from the files' own
// first bytes rather than from the name or the type the browser claims;
// any type unless given.
func (policy *UploadPolicy) Accept(types ...MediaType) *UploadPolicy {
	policy.accepted = append(policy.accepted, types...)
	return policy
}

// TemporaryFolder keeps the files in folder while the request lasts: the
// system's temporary folder unless given.
func (policy *UploadPolicy) TemporaryFolder(folder string) *UploadPolicy {
	policy.temporaryFolder = folder
	return policy
}

// totalSize is the most bytes the request may hold.
func (policy *UploadPolicy) totalSize() int64 {
	if policy.maximumTotalSize > 0 {
		return policy.maximumTotalSize
	}
	return int64(policy.maximumFiles)*policy.maximumFileSize + uploadFieldsAllowance
}

// accepts is whether the policy takes a file of mediaType.
func (policy *UploadPolicy) accepts(mediaType MediaType) bool {
	return len(policy.accepted) == 0 || slices.Contains(policy.accepted, mediaType)
}

// acceptedList names the media types the policy takes.
func (policy *UploadPolicy) acceptedList() string {
	names := make([]string, len(policy.accepted))
	for index, mediaType := range policy.accepted {
		names[index] = string(mediaType)
	}
	return strings.Join(names, ", ")
}
