// Package three renders 3D scenes with three.js, described as a tree of Go
// values, in the spirit of React Three Fiber.
//
// A Scene holds meshes, groups, lights, particles and models. A mesh is a
// geometry, such as a Box or a TorusKnot, in a material, such as a
// StandardMaterial. Every object can be placed, turned and scaled, and can
// Spin or Float on its own. The scene can orbit under the reader's
// pointer, rotate by itself, cast shadows and fade into fog.
//
//	Web(
//		ThreeAddon(),
//		PageAt("/", Page(
//			ThreeScene(
//				ThreeAmbientLight().Intensity(0.5),
//				ThreeDirectionalLight().Position(4, 6, 3),
//				ThreeMesh(ThreeTorusKnot(1, 0.32), ThreeStandardMaterial().HueCyan().Metalness(0.5)).
//					Spin(0, 30, 0),
//			).OrbitControls(),
//		)),
//	)
//
// Only pages that hold a scene load three.js. A scene draws only while it
// is on screen, keeps still for readers who ask for reduced motion, and
// recolours its palette hues when the reader switches between light and
// dark.
package three

//gomix:alias Three

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
