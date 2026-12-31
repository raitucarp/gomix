package hyperscript

// StyleProperty is the name of a CSS property, read and written with Style
// and changed over time with Transition.
type StyleProperty string

// CSS properties scripts most often read, write and animate.
const (
	StyleBackgroundColor StyleProperty = "background-color"
	StyleBorderColor     StyleProperty = "border-color"
	StyleBottom          StyleProperty = "bottom"
	StyleColor           StyleProperty = "color"
	StyleDisplay         StyleProperty = "display"
	StyleFilter          StyleProperty = "filter"
	StyleFontSize        StyleProperty = "font-size"
	StyleGap             StyleProperty = "gap"
	StyleHeight          StyleProperty = "height"
	StyleLeft            StyleProperty = "left"
	StyleMargin          StyleProperty = "margin"
	StyleMaximumHeight   StyleProperty = "max-height"
	StyleMaximumWidth    StyleProperty = "max-width"
	StyleOpacity         StyleProperty = "opacity"
	StyleOutlineColor    StyleProperty = "outline-color"
	StyleOverflow        StyleProperty = "overflow"
	StylePadding         StyleProperty = "padding"
	StylePointerEvents   StyleProperty = "pointer-events"
	StylePosition        StyleProperty = "position"
	StyleRight           StyleProperty = "right"
	StyleRotate          StyleProperty = "rotate"
	StyleScale           StyleProperty = "scale"
	StyleTop             StyleProperty = "top"
	StyleTransform       StyleProperty = "transform"
	StyleTranslate       StyleProperty = "translate"
	StyleVisibility      StyleProperty = "visibility"
	StyleWidth           StyleProperty = "width"
	StyleZIndex          StyleProperty = "z-index"
)
