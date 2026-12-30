package gvi

import (
	"io/fs"
	"path"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/icons"
)

// stylesheetClass finds the classes a file's stylesheet defines.
var stylesheetClass = regexp.MustCompile(`\.([A-Za-z_][\w-]*)\s*\{`)

// Every icon carries its styles on its own shapes: a <style> inside an
// inline svg would restyle every element of the page with its classes.
func TestNoIconHoldsAStylesheet(t *testing.T) {
	styled := 0
	err := fs.WalkDir(svgFiles, svgPath, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(file) != ".svg" {
			return err
		}
		source, err := svgFiles.ReadFile(file)
		if err != nil {
			return err
		}
		parts := strings.Split(strings.TrimSuffix(file, ".svg"), "/")
		markup := icons.CreateSvgElementByFs(svgFiles, parts...).Render()
		if strings.Contains(string(source), "<style") {
			styled++
		}
		if strings.Contains(markup, "<style") {
			t.Errorf("%s still holds a stylesheet: %s", file, markup)
		}
		for _, match := range stylesheetClass.FindAllStringSubmatch(string(source), -1) {
			if strings.Contains(markup, `class="`+match[1]+`"`) {
				t.Errorf("%s still names the class %s: %s", file, match[1], markup)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if styled == 0 {
		t.Error("no icon of the set has a stylesheet: the test checks nothing")
	}
}
