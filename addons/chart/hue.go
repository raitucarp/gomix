package chart

// Hue is a colour of the theme's palette that a series is drawn in. In
// dark mode the series takes the hue's dark scale.
type Hue string

// The hues a series can take. Series without one take them in turn, from
// cyan on.
const (
	HueCyan    Hue = "cyan"
	HueViolet  Hue = "violet"
	HuePink    Hue = "pink"
	HueAmber   Hue = "amber"
	HueGrass   Hue = "grass"
	HueIris    Hue = "iris"
	HueOrange  Hue = "orange"
	HueTeal    Hue = "teal"
	HueCrimson Hue = "crimson"
	HueSky     Hue = "sky"
	HuePlum    Hue = "plum"
	HueRuby    Hue = "ruby"
	HueGray    Hue = "gray"
)
