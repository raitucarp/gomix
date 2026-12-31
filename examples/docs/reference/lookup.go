package reference

// Lookup returns the reference of the package at path, relative to the
// repository root, such as "element", for other pages to draw on.
func Lookup(path string) (ReferencePackage, bool) {
	for _, documented := range packages {
		if documented.Path == path {
			return documented, true
		}
	}
	return ReferencePackage{}, false
}
