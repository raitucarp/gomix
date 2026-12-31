package design

// The steps of a colour scale, as the theme names them: 25 and 50 for
// backgrounds, 100 to 300 for component backgrounds, 400 to 600 for
// borders, 700 and 800 for solid fills, 900 and 950 for text.
var scaleKeys = [12]int{25, 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

// solidStep is the index of step 700, the solid fill a scale is made from.
const solidStep = 8

// The Radix blue scale, light and dark, whose lightness and chroma at each
// step a generated scale follows, around its own colour at the solid step.
var (
	templateLight = [12]string{"#fbfdff", "#f4faff", "#e6f4fe", "#d5efff", "#c2e5ff", "#acd8fc", "#8ec8f6", "#5eb1ef", "#0090ff", "#0588f0", "#0d74ce", "#113264"}
	templateDark  = [12]string{"#0d1520", "#111927", "#0d2847", "#003362", "#004074", "#104d87", "#205d9e", "#2870bd", "#0090ff", "#3b9eff", "#70b8ff", "#c2e6ff"}
)

// The backgrounds alpha steps are measured against: white in light mode,
// the darkest gray in dark mode.
var (
	lightBackground = rgb{1, 1, 1, 1}
	darkBackground  = rgb{17.0 / 255, 17.0 / 255, 17.0 / 255, 1}
)
