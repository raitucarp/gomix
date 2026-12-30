package htmx

// Version is the htmx release Addon loads when it is given none: the
// latest release gomix was checked against.
const Version = "2.0.11"

// release is the version asked for, or Version when none was.
func release(versions []string) string {
	if len(versions) > 0 && versions[0] != "" {
		return versions[0]
	}
	return Version
}
