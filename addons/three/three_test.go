package three

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/js"
	"golang.org/x/net/html"
)

func render(t *testing.T, node *html.Node) string {
	t.Helper()
	var markup strings.Builder
	if err := html.Render(&markup, node); err != nil {
		t.Fatal(err)
	}
	return markup.String()
}

func described(t *testing.T, scene *SceneComponent) sceneDescription {
	t.Helper()
	markup := render(t, scene.Element().GetNode())
	marker := `data-three-description="">`
	start := strings.Index(markup, marker) + len(marker)
	end := strings.Index(markup[start:], "</script>")
	var read sceneDescription
	if err := json.Unmarshal([]byte(markup[start:start+end]), &read); err != nil {
		t.Fatalf("description is not JSON: %v\n%s", err, markup)
	}
	return read
}

func TestSceneDescription(t *testing.T) {
	scene := Scene(
		AmbientLight().Intensity(0.4),
		DirectionalLight().Position(4, 6, 3).CastShadow(),
		Group(
			Mesh(TorusKnot(1, 0.3), StandardMaterial().HueCyan().Metalness(0.6).Roughness(0.2)).
				Spin(0, 30, 0).Float(0.2, 0.5).CastShadow(),
		).Position(0, 1, 0),
		Mesh(Plane(10, 10), LambertMaterial().Color("#888888")).Rotation(-90, 0, 0).ReceiveShadow(),
		Particles(500, 8).HueViolet(),
		Model("/robot.glb").Size(2),
	).Camera(3, 3, 6).LookAt(0, 1, 0).FieldOfView(40).Background("#000000").Fog("#000000", 5, 20).AutoRotate(2).Shadows()

	got := described(t, scene)
	if got.Camera.Position != [3]float64{3, 3, 6} || got.Camera.Target != [3]float64{0, 1, 0} || got.Camera.FieldOfView != 40 {
		t.Errorf("camera lost: %+v", got.Camera)
	}
	if got.Controls == nil || got.Controls.AutoRotate != 2 || !got.Controls.Zoom || !got.Shadows || got.Fog.Far != 20 {
		t.Errorf("scene settings lost: %+v", got)
	}
	if len(got.Children) != 6 {
		t.Fatalf("want 6 objects, got %d", len(got.Children))
	}
	knot := got.Children[2].Children[0]
	if knot.Geometry.Kind != "torusKnot" || knot.Material.Color.Hue != HueCyan || *knot.Material.Metalness != 0.6 ||
		*knot.Spin != [3]float64{0, 30, 0} || knot.Float.Speed != 0.5 || !knot.CastShadow {
		t.Errorf("mesh lost settings: %+v", knot)
	}
	if *got.Children[3].Rotation != [3]float64{-90, 0, 0} || got.Children[3].Material.Color.Hex != "#888888" {
		t.Errorf("floor lost settings: %+v", got.Children[3])
	}
	if got.Children[4].Count != 500 || got.Children[4].Color.Hue != HueViolet {
		t.Errorf("particles lost settings: %+v", got.Children[4])
	}
	if got.Children[5].Address != "/robot.glb" || *got.Children[5].Scale != [3]float64{2, 2, 2} {
		t.Errorf("model lost settings: %+v", got.Children[5])
	}
}

func TestPageLoadsThreeOnlyWhenUsed(t *testing.T) {
	loaded = Version
	plain := element.Div(element.P(element.Text("flat"))).Element().GetNode()
	if threePage(theme.Default, plain) != "" || strings.Contains(render(t, plain), "three@") {
		t.Error("a page without a scene loads three.js")
	}
	page := element.Div(element.P(element.Text("first")), Scene(Mesh(Box(1, 1, 1), NormalMaterial()))).Element().GetNode()
	if threePage(theme.Default, page) == "" {
		t.Error("a scene gets no stylesheet")
	}
	markup := render(t, page)
	importMap := strings.Index(markup, `type="importmap"`)
	firstContent := strings.Index(markup, "first")
	module := strings.Index(markup, `type="module"`)
	if importMap < 0 || module < 0 || !(importMap < firstContent && firstContent < module) {
		t.Errorf("import map must come first and the module last:\n%s", markup)
	}
	if !strings.Contains(markup, "three@"+Version+"/build/three.module.min.js") {
		t.Error("import map does not name the release")
	}
}

func TestAssetsParse(t *testing.T) {
	if _, err := js.Parse(parse.NewInputString(sceneScript), js.Options{}); err != nil {
		t.Fatalf("scene.js: %v", err)
	}
	minifier := minify.New()
	minifier.AddFunc("text/css", css.Minify)
	if _, err := minifier.String("text/css", stylesheet); err != nil {
		t.Fatalf("three.css: %v", err)
	}
}
