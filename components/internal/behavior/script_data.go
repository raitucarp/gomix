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
// own script file (scripts/<name>.js) and adds to the bundle with
// RegisterScripts, such as "gomixTabs". It is the one way a component puts
// its own behaviour on its elements: the component declares the object and
// its bind objects as typed constants, attaches the object to the part that
// holds the state and binds the other parts inside it, so Go never writes
// behaviour code. Its tests call CheckScript, so a renamed function or
// binding fails the build rather than the browser.
type ScriptData string

// ScriptBinding names a bind object of a ScriptData: a set of directives
// the data object defines for one part, such as "trigger".
type ScriptBinding string

// Attach makes target the scope of the data object, created with options
// rendered as a JavaScript literal: x-data="name(options)". The parts
// inside target share the object's state.
func (data ScriptData) Attach(target *element.HtmlElement, options any) {
	alpinejs.Alpine(target).Data(dataName(data).with(options))
}

// Name returns the data object's name.
func (data ScriptData) Name() string { return string(data) }

// Bind puts the bind object's directives on target: x-bind="name". target
// must be inside the element the data object is attached to.
func (binding ScriptBinding) Bind(target *element.HtmlElement) {
	alpinejs.Alpine(target).BindObject(string(binding))
}

// Name returns the bind object's name.
func (binding ScriptBinding) Name() string { return string(binding) }

// CheckScript reports whether files holds the script of data: a file named
// after it that defines and registers the data object and every binding.
// Component tests call it so a renamed function or binding fails the build
// rather than the browser.
func CheckScript(files fs.FS, data ScriptData, bindings ...ScriptBinding) error {
	source, err := scriptOf(files, data)
	if err != nil {
		return err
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

// scriptOf is the source of data's script file in files.
func scriptOf(files fs.FS, data ScriptData) (string, error) {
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
		return "", err
	}
	if source == "" {
		return "", fmt.Errorf("no script %s.js", data)
	}
	return source, nil
}
