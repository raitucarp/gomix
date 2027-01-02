package addon

func mapWorld() IsComponent {
	return MapView(MapAt(20, 0), MapZoomWorld).Label("The world").Height(320)
}

func mapContinent() IsComponent {
	return MapView(MapAt(-2.5, 118), MapZoomContinent).Label("Indonesia and its neighbours")
}

func mapMarkers() IsComponent {
	return MapView(MapAt(-6.2, 106.83), MapZoomRegion,
		MapMarker(MapAt(-6.1754, 106.8272), "National Monument").
			Popup(StyledText(Text("Open daily from 08:00."))),
		MapMarker(MapAt(-6.1377, 106.8135), "Fatahillah Square").
			Popup(StyledText(Text("The old town hall, now a museum."))),
	).
		Marker(MapMarker(MapAt(-6.3025, 106.8952), "Taman Mini Indonesia Indah")).
		Label("Places to visit in Jakarta").
		Height(420)
}
