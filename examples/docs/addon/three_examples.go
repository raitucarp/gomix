package addon

func threeKnot() IsComponent {
	return ThreeScene(
		ThreeAmbientLight().Intensity(0.6),
		ThreeDirectionalLight().Position(4, 6, 3).Intensity(2.4),
		ThreePointLight().Position(-4, -2, 2).HuePink().Intensity(30),
		ThreeMesh(ThreeTorusKnot(1, 0.32), ThreeStandardMaterial().HueCyan().Metalness(0.55).Roughness(0.2)).
			Spin(10, 40, 0).Float(0.15, 0.4),
	).OrbitControls().FixedZoom().Label("A cyan torus knot turning slowly")
}

func threeShapes() IsComponent {
	return ThreeScene(
		ThreeHemisphereLight().Intensity(1.2).GroundColor("#334155"),
		ThreeDirectionalLight().Position(3, 5, 4).Intensity(1.6),
		ThreeMesh(ThreeBox(1, 1, 1), ThreeStandardMaterial().HueAmber().Roughness(0.4)).Position(-3, 0, 0).Spin(0, 25, 0),
		ThreeMesh(ThreeSphere(0.65), ThreePhysicalMaterial().HueViolet().Metalness(0.8).Roughness(0.15)).Position(-1, 0, 0),
		ThreeMesh(ThreeIcosahedron(0.7), ThreeStandardMaterial().HueGrass().FlatShading()).Position(1, 0, 0).Spin(15, 20, 0),
		ThreeMesh(ThreeTorus(0.55, 0.2), ThreeNormalMaterial()).Position(3, 0, 0).Spin(30, 0, 20),
		ThreeMesh(ThreeOctahedron(0.6), ThreeBasicMaterial().HuePink().Wireframe()).Position(0, 1.6, 0).Spin(0, 45, 0),
	).Camera(0, 1.2, 7).OrbitControls().FixedZoom().Height(360).Label("Five shapes in different materials")
}

func threeSystem() IsComponent {
	return ThreeScene(
		ThreeAmbientLight().Intensity(0.25),
		ThreePointLight().Position(0, 0, 0).Color("#fff4d6").Intensity(60).CastShadow(),
		ThreeMesh(ThreeSphere(0.7), ThreeBasicMaterial().Color("#ffd27a")),
		ThreeGroup(
			ThreeMesh(ThreeSphere(0.25), ThreeStandardMaterial().HueSky()).Position(2, 0, 0).CastShadow(),
			ThreeGroup(
				ThreeMesh(ThreeSphere(0.4), ThreeStandardMaterial().HueCrimson().Roughness(0.6)).CastShadow().ReceiveShadow(),
				ThreeMesh(ThreeSphere(0.1), ThreeStandardMaterial().HueGray()).Position(0.8, 0, 0).ReceiveShadow(),
			).Position(-3.4, 0, 0).Spin(0, 90, 0),
		).Spin(0, 24, 0),
		ThreeMesh(ThreeRing(3.2, 3.6), ThreeBasicMaterial().HueIris().Opacity(0.25)).Rotation(-90, 0, 0),
	).Camera(0, 4, 8).Shadows().Fog("#0b1020", 6, 18).Background("#0b1020").OrbitControls().FixedZoom().
		Label("Planets orbiting a glowing star")
}

func threeStarfield() IsComponent {
	return ThreeScene(
		ThreeParticles(4000, 9).Color("#e0f2fe").PointSize(0.025).Spin(0, 4, 0),
		ThreeParticles(600, 6).HueViolet().PointSize(0.06).Spin(0, -6, 3),
		ThreeMesh(ThreeIcosahedron(1.1), ThreeNormalMaterial().Wireframe()).Spin(8, 12, 0).Float(0.2, 0.25),
	).Camera(0, 0, 7).Background("#050816").AutoRotate(0.6).FixedZoom().Height(380).Label("A slowly turning starfield")
}

func threeModel() IsComponent {
	return ThreeScene(
		ThreeHemisphereLight().Intensity(1.5),
		ThreeDirectionalLight().Position(5, 8, 5).CastShadow(),
		ThreeModel("/models/gopher.glb").Size(1.5).Rotation(0, -30, 0).CastShadow(),
		ThreeMesh(ThreePlane(12, 12), ThreeStandardMaterial().Color("#e2e8f0")).Rotation(-90, 0, 0).ReceiveShadow(),
	).Shadows().OrbitControls()
}
