package htmx

// Version is the htmx release Addon loads when it is given none: the
// latest release of htmx 4 gomix was checked against.
const Version = "4.0.2"

// release is the version asked for, or Version when none was.
func release(versions []string) string {
	if len(versions) > 0 && versions[0] != "" {
		return versions[0]
	}
	return Version
}
