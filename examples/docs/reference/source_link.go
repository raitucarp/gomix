package reference

import "strconv"

// repository is where the source of every package can be read.
const repository = "https://github.com/raitucarp/gomix"

// packageSource is the address of a package's directory in the repository.
func packageSource(documented ReferencePackage) string {
	if documented.Path == "" {
		return repository
	}
	return repository + "/tree/main/" + documented.Path
}

// itemSource is the address of the line a declaration starts on.
func itemSource(documented ReferencePackage, item ReferenceItem) string {
	file := item.File
	if documented.Path != "" {
		file = documented.Path + "/" + file
	}
	return repository + "/blob/main/" + file + "#L" + strconv.Itoa(item.Line)
}
