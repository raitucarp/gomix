package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   8,
		Slug:    "three",
		Title:   "3D scenes",
		Summary: "Describe three.js scenes as a tree of Go values: meshes, lights, particles and models.",
		Icon:    AddonIcon("three"),
		Content: threePage,
	})
}

func threePage() IsComponent {
	return Content(
		Headline("3D scenes"),
		Lead("The three addon renders 3D scenes with three.js. You describe the scene as a tree of Go values, the way React Three Fiber describes one in JSX, and the browser builds it."),
		Subheading("Install"),
		CodeListing(threeInstallSnippet),
		Paragraph("Only pages that hold a scene load three.js, as a module with an import map. A scene draws only while it is on screen, keeps still for readers who ask for reduced motion, and recolours palette hues when the reader switches between light and dark."),

		Subheading("A first scene"),
		Paragraph("ThreeScene holds objects. ThreeMesh draws a geometry in a material; lights make standard materials visible. Spin turns an object without end, in degrees a second; Float bobs it up and down. Drag to orbit: OrbitControls lets the reader turn the camera."),
		Example("A spinning knot", threeKnot),

		Subheading("Geometries and materials"),
		Paragraph("Geometries: ThreeBox, ThreeSphere, ThreePlane, ThreeCircle, ThreeRing, ThreeCylinder, ThreeCone, ThreeCapsule, ThreeTorus, ThreeTorusKnot and the regular solids from ThreeTetrahedron to ThreeIcosahedron. Materials: standard and physical surfaces with Metalness and Roughness, basic, Lambert, Phong, toon and normal. Wireframe and FlatShading change how any of them is drawn."),
		Example("A shelf of shapes", threeShapes),

		Subheading("Groups, shadows and fog"),
		Paragraph("ThreeGroup moves objects as one. With Shadows on the scene, lights and objects that CastShadow throw shadows onto objects that ReceiveShadow. Fog fades objects into a colour with distance."),
		Example("An orbiting system", threeSystem),

		Subheading("Particles"),
		Paragraph("ThreeParticles scatters points through a sphere, for stars, dust or snow. AutoRotate turns the camera round the scene by itself; FixedZoom keeps the wheel scrolling the page."),
		Example("A starfield", threeStarfield),

		Subheading("Models"),
		Paragraph("ThreeModel loads a glTF or GLB file from an address and adds it to the scene when it arrives; place, turn and scale it like any other object."),
		CodeListing(SourceExcerpt(addonQuotedSources, "three_examples.go", "threeModel")),

		Subheading("Every function"),
		DataTable(
			[]string{"Function", "What it does"},
			[]string{"ThreeScene(nodes...)", "A scene; Camera, LookAt, FieldOfView, Background, Fog, OrbitControls, AutoRotate, FixedZoom, Shadows, Height and Label set it up."},
			[]string{"ThreeMesh(geometry, material)", "A geometry drawn in a material."},
			[]string{"ThreeGroup(nodes...)", "Objects that move together."},
			[]string{"ThreeParticles(count, radius)", "A cloud of points; Color, Hue and PointSize style it."},
			[]string{"ThreeModel(address)", "A glTF or GLB model."},
			[]string{"ThreeAmbientLight(), ThreeDirectionalLight(), ThreePointLight(), ThreeSpotLight(), ThreeHemisphereLight()", "Lights; Color, Hue, GroundColor and Intensity set them."},
			[]string{"Position, Rotation, Scale, Size", "Place, turn (in degrees) and scale any object."},
			[]string{"Spin, Float", "Turn without end, or bob up and down."},
			[]string{"CastShadow, ReceiveShadow", "Take part in shadows."},
		),
		ExternalLink("three.js manual", "https://threejs.org/manual/"),
	)
}
