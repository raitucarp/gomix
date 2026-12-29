package behavior

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// ScriptData names an Alpine data object that a component defines in its
// own script file and adds to the bundle with RegisterScripts. A component
// declares one as a typed constant and attaches it to its root, so Go never
// writes behaviour code.
type ScriptData string

// ScriptBinding names a bind object of a ScriptData: a set of directives
// the data object defines for one part, applied as x-bind="name".
type ScriptBinding string

// Attach makes element the root of the data object, created with options
// (rendered as a JavaScript literal): x-data="name(options)".
func (data ScriptData) Attach(element *element.HtmlElement, options any) {
	alpinejs.Alpine(element).Data(dataName(data).with(options))
}

// Bind applies the bind object to element.
func (binding ScriptBinding) Bind(element *element.HtmlElement) {
	alpinejs.Alpine(element).BindObject(string(binding))
}

// CheckScript reports whether files holds the script of data: a file named
// after it that defines and registers the data object and every binding.
// Component tests call it so a renamed function or binding fails the build
// rather than the browser.
func CheckScript(files fs.FS, data ScriptData, bindings ...ScriptBinding) error {
	var source string
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, "/"+string(data)+".js") {
			content, readError := fs.ReadFile(files, path)
			source = string(content)
			return readError
		}
		return err
	})
	if err != nil {
		return err
	}
	if source == "" {
		return fmt.Errorf("no script %s.js", data)
	}
	if !regexp.MustCompile(`\bfunction ` + string(data) + `\(`).MatchString(source) {
		return fmt.Errorf("%s.js does not define function %s", data, data)
	}
	if !strings.Contains(source, `Alpine.data("`+string(data)+`", `+string(data)+`)`) {
		return fmt.Errorf("%s.js does not register %s with Alpine.data", data, data)
	}
	for _, binding := range bindings {
		if !regexp.MustCompile(`(?m)^\s+` + string(binding) + `: \{`).MatchString(source) {
			return fmt.Errorf("%s.js does not define the %s binding", data, binding)
		}
	}
	if _, err := bundle(files); err != nil {
		return fmt.Errorf("%s.js is not valid JavaScript: %w", data, err)
	}
	return nil
}
