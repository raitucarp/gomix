package ev

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/icons"
)

func TestEvArrowheadLeft(t *testing.T) {
	actual := EvArrowheadLeft()
	svgEl := icons.CreateSvgElementByFs(svgFiles, svgPath, fillIcon, "arrowhead-left")
	expected := svgEl

	if actual.Element().Render() != expected.Element().Render() {
		t.Errorf("%s %s", actual.Element().Render(), expected.Element().Render())
	}
}

func TestEvArrowheadRightOutline(t *testing.T) {
	actual := EvArrowheadRightOutline()
	svgEl := icons.CreateSvgElementByFs(svgFiles, svgPath, outlineIcon, "arrowhead-right-outline")
	expected := svgEl

	if actual.Element().Render() != expected.Element().Render() {
		t.Errorf("%s %s", actual.Element().Render(), expected.Element().Render())
	}
}

// Every icon carries its styles on its own shapes: a <style> inside an
// inline svg would restyle every element of the page with its classes.
func TestNoIconHoldsAStylesheet(t *testing.T) {
	for _, set := range []string{fillIcon, outlineIcon} {
		files, err := svgFiles.ReadDir(svgPath + "/" + set)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			iconName := strings.TrimSuffix(file.Name(), ".svg")
			markup := icons.CreateSvgElementByFs(svgFiles, svgPath, set, iconName).Render()
			if strings.Contains(markup, "<style") || strings.Contains(markup, `class="cls-`) {
				t.Errorf("%s/%s still holds a stylesheet: %s", set, iconName, markup)
			}
		}
	}
}
