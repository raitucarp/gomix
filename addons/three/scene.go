package three

import (
	"encoding/json"
	"strconv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// SceneComponent is a 3D scene: an element holding the canvas three.js
// draws on and the description it builds the scene from.
type SceneComponent struct {
	description sceneDescription
	label       string
	height      int
}

// Scene holds objects to draw in 3D. Its camera looks at the centre from
// in front and a little above, until told otherwise.
func Scene(nodes ...Node) *SceneComponent {
	return &SceneComponent{
		description: sceneDescription{
			Camera:   cameraDescription{FieldOfView: 50, Position: [3]float64{0, 1.5, 6}},
			Children: describeAll(nodes),
		},
		height: 420,
	}
}

// Camera places the camera at x, y and z.
func (scene *SceneComponent) Camera(x, y, z float64) *SceneComponent {
	scene.description.Camera.Position = [3]float64{x, y, z}
	return scene
}

// LookAt turns the camera, and the point orbit controls circle, towards x,
// y and z; the centre unless set.
func (scene *SceneComponent) LookAt(x, y, z float64) *SceneComponent {
	scene.description.Camera.Target = [3]float64{x, y, z}
	return scene
}

// FieldOfView sets how wide the camera sees, in degrees, from top to
// bottom; 50 unless set.
func (scene *SceneComponent) FieldOfView(degrees float64) *SceneComponent {
	scene.description.Camera.FieldOfView = degrees
	return scene
}

// Background fills the scene with a CSS hex colour; it is transparent
// unless set, showing the page behind it.
func (scene *SceneComponent) Background(hex string) *SceneComponent {
	scene.description.Background = hex
	return scene
}

// Fog fades objects into a CSS hex colour from near to far, in scene
// units from the camera.
func (scene *SceneComponent) Fog(hex string, near, far float64) *SceneComponent {
	scene.description.Fog = &fogDescription{Color: hex, Near: near, Far: far}
	return scene
}

// OrbitControls lets the reader turn the camera round the scene by
// dragging, and zoom with the wheel or a pinch.
func (scene *SceneComponent) OrbitControls() *SceneComponent {
	if scene.description.Controls == nil {
		scene.description.Controls = &controls{Zoom: true}
	}
	return scene
}

// AutoRotate turns the camera round the scene by itself, at speed turns a
// minute; dragging still works. It implies OrbitControls.
func (scene *SceneComponent) AutoRotate(speed float64) *SceneComponent {
	scene.OrbitControls()
	scene.description.Controls.AutoRotate = speed
	return scene
}

// FixedZoom keeps the reader from zooming with orbit controls, so the page
// scrolls past the scene.
func (scene *SceneComponent) FixedZoom() *SceneComponent {
	scene.OrbitControls()
	scene.description.Controls.Zoom = false
	return scene
}

// Shadows draws the shadows of objects that CastShadow onto those that
// ReceiveShadow, from lights that CastShadow.
func (scene *SceneComponent) Shadows() *SceneComponent {
	scene.description.Shadows = true
	return scene
}

// Height sets the scene's height in CSS pixels; 420 unless set. The scene
// is as wide as its container.
func (scene *SceneComponent) Height(pixels int) *SceneComponent {
	scene.height = pixels
	return scene
}

// Label describes the scene for screen readers, such as "A spinning
// cyan knot".
func (scene *SceneComponent) Label(text string) *SceneComponent {
	scene.label = text
	return scene
}

// Element builds the scene's element.
func (scene *SceneComponent) Element() *element.HtmlElement {
	data, err := json.Marshal(scene.description)
	if err != nil {
		panic("gomix three: " + err.Error())
	}
	canvas := element.Canvas(scene.label).Element()
	canvas.AddAttribute("role", "img")
	if scene.label != "" {
		canvas.Aria("label", scene.label)
	}
	source := element.Script().Type("application/json").Content(string(data)).Element()
	source.AddAttributeBool(descriptionAttribute)
	holder := element.Div(canvas, source).Element()
	holder.AddAttributeBool(sceneAttribute)
	holder.AddAttribute("style", heightProperty+":"+strconv.Itoa(scene.height)+"px")
	return holder
}

// Component returns the scene as a component, to style it.
func (scene *SceneComponent) Component() *components.Comp {
	return &components.Comp{El: scene.Element()}
}
