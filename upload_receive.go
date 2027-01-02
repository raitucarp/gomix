package gomix

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// ReceiveUploads reads the files a form posted as multipart/form-data, as
// policy allows, into temporary files, streaming them rather than holding
// them in memory, and gives them with the form's other fields. A request
// policy turns down fails with a Problem: StatusContentTooLarge for a
// file or a request too large, StatusUnsupportedMediaType for a file of a
// type not accepted, StatusUnprocessableContent for too many files.
// What a FileUpload with Progress sends is reported to it as it arrives.
//
//	received, err := ReceiveUploads(page, avatars)
//	if err != nil {
//		return errorPage(err)
//	}
//	avatar, _ := received.File("avatar")
//	err = avatar.MoveTo(filepath.Join(avatarFolder, userID+".png"))
func ReceiveUploads(from requested, policy *UploadPolicy) (*ReceivedUploads, error) {
	request := from.Request()
	if requestMediaType(request) != MediaTypeMultipartForm {
		return nil, NewProblem(StatusUnsupportedMediaType, fmt.Sprintf("Send the files as %s.", MediaTypeMultipartForm))
	}
	receiving := &uploadReceiving{
		policy:   policy,
		received: &ReceivedUploads{Values: url.Values{}},
		progress: uploadProgressOf(request.Context()),
		total:    request.ContentLength,
	}
	context.AfterFunc(request.Context(), receiving.received.removeAll)
	var err error
	if request.MultipartForm != nil {
		// The body was read already, such as by the forgery check.
		err = receiving.readParsed(request.MultipartForm)
	} else {
		request.Body = http.MaxBytesReader(nil, &countedBody{ReadCloser: request.Body, receiving: receiving}, policy.totalSize())
		var reader *multipart.Reader
		if reader, err = request.MultipartReader(); err == nil {
			err = receiving.read(reader)
		}
	}
	receiving.finish(err == nil)
	if err != nil {
		receiving.received.removeAll()
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			return nil, NewProblem(StatusContentTooLarge, "The files are larger than the upload takes.").Because(err)
		}
		if problem, isProblem := errors.AsType[*Problem](err); isProblem {
			return nil, problem
		}
		return nil, BadRequest("The files could not be read.").Because(err)
	}
	return receiving.received, nil
}

// uploadReceiving is one request's upload as it is read.
type uploadReceiving struct {
	policy   *UploadPolicy
	received *ReceivedUploads
	progress *uploadProgress
	tracker  *uploadTracker
	total    int64
	arrived  int64
}

// countedBody counts what is read of a request's body, for its progress.
type countedBody struct {
	io.ReadCloser
	receiving *uploadReceiving
}

func (body *countedBody) Read(buffer []byte) (int, error) {
	count, err := body.ReadCloser.Read(buffer)
	body.receiving.arrived += int64(count)
	if body.receiving.tracker != nil {
		body.receiving.tracker.update(body.receiving.arrived, body.receiving.total)
	}
	return count, err
}

// uploadFieldLimit is how many bytes a field that is not a file may hold.
const uploadFieldLimit = 64 << 10

// read reads each part of the form in turn.
func (receiving *uploadReceiving) read(reader *multipart.Reader) error {
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if part.FileName() == "" {
			err = receiving.readField(part.FormName(), part)
		} else {
			err = receiving.keep(part.FormName(), part.FileName(), MediaType(part.Header.Get(string(HeaderContentType))), part)
		}
		part.Close()
		if err != nil {
			return err
		}
	}
}

// readParsed reads a form the request parsed already.
func (receiving *uploadReceiving) readParsed(form *multipart.Form) error {
	for name, values := range form.Value {
		for _, value := range values {
			receiving.field(name, value)
		}
	}
	for name, headers := range form.File {
		for _, header := range headers {
			file, err := header.Open()
			if err != nil {
				return err
			}
			err = receiving.keep(name, header.Filename, MediaType(header.Header.Get(string(HeaderContentType))), file)
			file.Close()
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// readField reads a field that is not a file.
func (receiving *uploadReceiving) readField(name string, from io.Reader) error {
	value, err := io.ReadAll(io.LimitReader(from, uploadFieldLimit+1))
	if err != nil {
		return err
	}
	if len(value) > uploadFieldLimit {
		return NewProblem(StatusContentTooLarge, fmt.Sprintf("The field %s is larger than a field may be.", name)).Field(name, "is too large")
	}
	receiving.field(name, string(value))
	return nil
}

// field keeps a field's value, and starts reporting progress once the
// FileUpload's progress field names the upload.
func (receiving *uploadReceiving) field(name, value string) {
	receiving.received.Values.Add(name, value)
	if name == UploadProgressField && receiving.progress != nil && receiving.tracker == nil {
		receiving.tracker = receiving.progress.start(value)
		if receiving.tracker != nil {
			receiving.tracker.update(receiving.arrived, receiving.total)
		}
	}
}

// finish tells the progress the upload ended.
func (receiving *uploadReceiving) finish(succeeded bool) {
	if receiving.tracker != nil {
		receiving.tracker.finish(succeeded)
	}
}

// keep writes one file to a temporary file, checking it against the
// policy as it goes.
func (receiving *uploadReceiving) keep(field, name string, claimed MediaType, from io.Reader) error {
	policy := receiving.policy
	if len(receiving.received.Files) >= policy.maximumFiles {
		return Unprocessable(fmt.Sprintf("Send at most %d files.", policy.maximumFiles)).Field(field, "has too many files")
	}
	start := make([]byte, 512)
	count, err := io.ReadFull(from, start)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return err
	}
	start = start[:count]
	mediaType := sniffMediaType(start, claimed)
	if !policy.accepts(mediaType) {
		return NewProblem(StatusUnsupportedMediaType,
			fmt.Sprintf("%s is %s, which the upload does not take: send %s.", name, mediaType, policy.acceptedList())).
			Field(field, "is not a type the upload takes")
	}
	temporary, err := os.CreateTemp(policy.temporaryFolder, "gomix-upload-*")
	if err != nil {
		return err
	}
	file := &UploadedFile{Field: field, Name: name, MediaType: mediaType, path: temporary.Name()}
	receiving.received.Files = append(receiving.received.Files, file)
	written, err := io.Copy(temporary, io.LimitReader(io.MultiReader(bytes.NewReader(start), from), policy.maximumFileSize+1))
	if closeError := temporary.Close(); err == nil {
		err = closeError
	}
	if err != nil {
		return err
	}
	if written > policy.maximumFileSize {
		return NewProblem(StatusContentTooLarge,
			fmt.Sprintf("%s is larger than the %d bytes a file may hold.", name, policy.maximumFileSize)).
			Field(field, "is too large")
	}
	file.Size = written
	return nil
}

// sniffMediaType is the media type a file's first bytes show. Text shows
// only that it is text, so a file that reads as text takes the type the
// browser claimed for it when that is a kind of text too, such as an SVG
// picture, JSON or CSV; a claim of anything else, such as a picture that
// reads as text, is not believed.
func sniffMediaType(start []byte, claimed MediaType) MediaType {
	sniffed, _, _ := mime.ParseMediaType(http.DetectContentType(start))
	if sniffed != string(MediaTypePlainText) && sniffed != "text/xml" {
		return MediaType(sniffed)
	}
	parsed, _, err := mime.ParseMediaType(string(claimed))
	if err != nil || !isTextual(parsed) {
		return MediaType(sniffed)
	}
	return MediaType(parsed)
}

// isTextual is whether a media type is a kind of text.
func isTextual(mediaType string) bool {
	return strings.HasPrefix(mediaType, "text/") || strings.HasSuffix(mediaType, "+xml") ||
		strings.HasSuffix(mediaType, "+json") || mediaType == string(MediaTypeJSON) || mediaType == string(MediaTypeXML)
}
