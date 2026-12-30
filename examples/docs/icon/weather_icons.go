package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "weather-icons",
		Title:     "Weather Icons",
		Package:   "wi",
		Prefix:    "Wi",
		Summary:   "Over two hundred weather, sky and maritime icons by Erik Flowers.",
		Upstream:  "Weather Icons",
		Address:   "https://erikflowers.github.io/weather-icons",
		Version:   "2.0.12",
		Licence:   "OFL-1.1",
		Attribution: []string{
			"SIL Open Font License 1.1: keep the licence text with the files, and do not sell the icons on their own.",
			"Upstream ships no licence file; icons/weather-icons/LICENSE reproduces its README statement with the OFL text.",
		},
		Example: weatherIconsExample,
	})
}

func weatherIconsExample() IsComponent {
	return Div(
		WiDaySunny().Element().Style(W(6), H(6)),
		WiCloudy().Element().Style(W(6), H(6)),
		WiRain().Element().Style(W(6), H(6)),
		WiSunrise().Element().Style(W(8), H(8), TextColor(TokenInkWarning)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
