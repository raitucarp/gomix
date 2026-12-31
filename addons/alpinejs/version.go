package alpinejs

// Version is the Alpine.js release Core and the plugins load when it is given none: the
// latest release gomix was checked against.
const Version = "3.17.6"

// release is the version asked for, or Version when none was.
func release(versions []string) string {
	if len(versions) > 0 && versions[0] != "" {
		return versions[0]
	}
	return Version
}
