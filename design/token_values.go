package design

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// colorToken writes a CSS colour as a design-token colour value.
func colorToken(css string) (any, bool) {
	color, err := parseColor(css)
	if err != nil {
		return nil, false
	}
	round := func(number float64) float64 { return math.Round(number*10000) / 10000 }
	token := map[string]any{
		"colorSpace": "srgb",
		"components": []float64{round(color.red), round(color.green), round(color.blue)},
		"hex":        rgb{color.red, color.green, color.blue, 1}.hex(),
	}
	if color.alpha < 1 {
		token["alpha"] = round(color.alpha)
	}
	return token, true
}

// colorCSS writes a design-token colour value as CSS.
func colorCSS(token any) (string, bool) {
	if variable, isVariable := variableText(token); isVariable {
		return variable, true
	}
	switch written := token.(type) {
	case string:
		if _, err := parseColor(written); err == nil {
			return written, true
		}
	case map[string]any:
		alpha := 1.0
		if number, isNumber := written["alpha"].(float64); isNumber {
			alpha = number
		}
		if hex, isHex := written["hex"].(string); isHex {
			if color, err := parseColor(hex); err == nil {
				color.alpha = alpha
				return color.hex(), true
			}
		}
		components, isList := written["components"].([]any)
		if space, _ := written["colorSpace"].(string); space == "srgb" && isList && len(components) == 3 {
			var channels [3]float64
			for index, component := range components {
				number, isNumber := component.(float64)
				if !isNumber {
					return "", false
				}
				channels[index] = number
			}
			return rgb{channels[0], channels[1], channels[2], alpha}.hex(), true
		}
	}
	return "", false
}

// dimensionUnits are the units a design-token dimension may have.
var dimensionUnits = []string{"px", "rem"}

// dimensionToken writes a CSS length in px or rem, or 0, as a design-token
// dimension.
func dimensionToken(css string) (any, bool) {
	css = strings.TrimSpace(css)
	if css == "0" {
		return map[string]any{"value": 0.0, "unit": "px"}, true
	}
	for _, unit := range dimensionUnits {
		if number, found := strings.CutSuffix(css, unit); found {
			if parsed, err := strconv.ParseFloat(number, 64); err == nil {
				return map[string]any{"value": parsed, "unit": unit}, true
			}
		}
	}
	return nil, false
}

// dimensionCSS writes a design-token dimension as CSS.
func dimensionCSS(token any) (string, bool) {
	if variable, isVariable := variableText(token); isVariable {
		return variable, true
	}
	written, isObject := token.(map[string]any)
	if !isObject {
		return "", false
	}
	number, isNumber := written["value"].(float64)
	unit, isUnit := written["unit"].(string)
	if !isNumber || !isUnit {
		return "", false
	}
	return formatNumber(number) + unit, true
}

// durationCSS writes a design-token duration as CSS.
func durationCSS(token any) (string, bool) {
	if variable, isVariable := variableText(token); isVariable {
		return variable, true
	}
	written, isObject := token.(map[string]any)
	if !isObject {
		return "", false
	}
	number, isNumber := written["value"].(float64)
	unit, _ := written["unit"].(string)
	if !isNumber || (unit != "ms" && unit != "s") {
		return "", false
	}
	return formatNumber(number) + unit, true
}

// numberToken writes a plain CSS number as a design-token number.
func numberToken(css string) (any, bool) {
	number, err := strconv.ParseFloat(strings.TrimSpace(css), 64)
	return number, err == nil
}

// numberCSS writes a design-token number as CSS.
func numberCSS(token any) (string, bool) {
	if variable, isVariable := variableText(token); isVariable {
		return variable, true
	}
	number, isNumber := token.(float64)
	return formatNumber(number), isNumber
}

// fontWeightNames are the names a design-token font weight may have.
var fontWeightNames = map[string]int{
	"thin": 100, "hairline": 100, "extra-light": 200, "ultra-light": 200,
	"light": 300, "normal": 400, "regular": 400, "book": 400, "medium": 500,
	"semi-bold": 600, "demi-bold": 600, "bold": 700, "extra-bold": 800,
	"ultra-bold": 800, "black": 900, "heavy": 900, "extra-black": 950,
	"ultra-black": 950,
}

// fontWeightCSS writes a design-token font weight, a number or a name, as
// CSS.
func fontWeightCSS(token any) (string, bool) {
	if variable, isVariable := variableText(token); isVariable {
		return variable, true
	}
	switch written := token.(type) {
	case float64:
		return formatNumber(written), true
	case string:
		weight, found := fontWeightNames[strings.ToLower(written)]
		return strconv.Itoa(weight), found
	}
	return "", false
}

// fontFamilyToken writes a CSS font list as a design-token font family.
func fontFamilyToken(css string) (any, bool) {
	var fonts []string
	for _, font := range splitTopLevel(css, ',') {
		fonts = append(fonts, strings.Trim(strings.TrimSpace(font), `"'`))
	}
	if len(fonts) == 1 {
		return fonts[0], true
	}
	return fonts, len(fonts) > 0
}

// fontFamilyCSS writes a design-token font family as CSS.
func fontFamilyCSS(token any) (string, bool) {
	if variable, isVariable := variableText(token); isVariable {
		return variable, true
	}
	switch written := token.(type) {
	case string:
		return FontFamily(written).value, true
	case []any:
		fonts := make([]string, len(written))
		for index, font := range written {
			name, isName := font.(string)
			if !isName {
				return "", false
			}
			fonts[index] = name
		}
		return FontFamily(fonts...).value, true
	}
	return "", false
}

// cubicBezierToken writes a CSS cubic-bezier() as a design-token curve.
func cubicBezierToken(css string) (any, bool) {
	inside, found := strings.CutPrefix(strings.TrimSpace(css), "cubic-bezier(")
	if !found || !strings.HasSuffix(inside, ")") {
		return nil, false
	}
	parts := colorArguments(strings.TrimSuffix(inside, ")"))
	if len(parts) != 4 {
		return nil, false
	}
	points := make([]float64, 4)
	for index, part := range parts {
		number, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return nil, false
		}
		points[index] = number
	}
	return points, true
}

// cubicBezierCSS writes a design-token curve as CSS.
func cubicBezierCSS(token any) (string, bool) {
	if variable, isVariable := variableText(token); isVariable {
		return variable, true
	}
	points, isList := token.([]any)
	if !isList || len(points) != 4 {
		return "", false
	}
	written := make([]string, 4)
	for index, point := range points {
		number, isNumber := point.(float64)
		if !isNumber {
			return "", false
		}
		written[index] = formatNumber(number)
	}
	return "cubic-bezier(" + strings.Join(written, ", ") + ")", true
}

// shadowToken writes a CSS shadow list as design-token shadow layers.
func shadowToken(css string) (any, bool) {
	if strings.TrimSpace(css) == "none" {
		return nil, false
	}
	var layers []any
	for _, layer := range splitTopLevel(css, ',') {
		written, readable := shadowLayerToken(layer)
		if !readable {
			return nil, false
		}
		layers = append(layers, written)
	}
	if len(layers) == 1 {
		return layers[0], true
	}
	return layers, len(layers) > 0
}

// shadowLayerToken writes one CSS shadow as a design-token shadow.
func shadowLayerToken(css string) (any, bool) {
	layer := map[string]any{}
	var lengths []any
	for _, part := range splitTopLevel(strings.TrimSpace(css), ' ') {
		if part == "" {
			continue
		}
		if part == "inset" {
			layer["inset"] = true
			continue
		}
		if length, isLength := dimensionToken(part); isLength {
			lengths = append(lengths, length)
			continue
		}
		color, isColor := colorToken(part)
		if !isColor || layer["color"] != nil {
			return nil, false
		}
		layer["color"] = color
	}
	if len(lengths) < 2 || len(lengths) > 4 || layer["color"] == nil {
		return nil, false
	}
	zero := map[string]any{"value": 0.0, "unit": "px"}
	lengths = append(lengths, zero, zero)
	for index, name := range []string{"offsetX", "offsetY", "blur", "spread"} {
		layer[name] = lengths[index]
	}
	return layer, true
}

// shadowCSS writes design-token shadow layers as CSS.
func shadowCSS(token any) (string, bool) {
	layers, isList := token.([]any)
	if !isList {
		layers = []any{token}
	}
	var written []string
	for _, layer := range layers {
		fields, isObject := layer.(map[string]any)
		if !isObject {
			return "", false
		}
		var parts []string
		if inset, _ := fields["inset"].(bool); inset {
			parts = append(parts, "inset")
		}
		for _, name := range []string{"offsetX", "offsetY", "blur", "spread"} {
			length, readable := dimensionCSS(fields[name])
			if !readable {
				return "", false
			}
			parts = append(parts, length)
		}
		color, readable := colorCSS(fields["color"])
		if !readable {
			return "", false
		}
		written = append(written, strings.Join(append(parts, color), " "))
	}
	return strings.Join(written, ", "), len(written) > 0
}

// variableText reads a value that refers to a CSS variable, as the
// importer writes references to other tokens.
func variableText(token any) (string, bool) {
	text, isText := token.(string)
	return text, isText && strings.HasPrefix(text, "var(--")
}

// splitTopLevel splits text at separator outside parentheses and quotes.
func splitTopLevel(text string, separator rune) []string {
	var parts []string
	depth, quote, start := 0, rune(0), 0
	for index, letter := range text {
		switch {
		case quote != 0:
			if letter == quote {
				quote = 0
			}
		case letter == '"' || letter == '\'':
			quote = letter
		case letter == '(':
			depth++
		case letter == ')':
			depth--
		case letter == separator && depth == 0:
			parts = append(parts, text[start:index])
			start = index + 1
		}
	}
	return append(parts, text[start:])
}

// formatNumber writes a number without trailing zeros.
func formatNumber(number float64) string {
	return strconv.FormatFloat(number, 'f', -1, 64)
}

// describe writes a value for an error message.
func describe(token any) string {
	return fmt.Sprintf("%v", token)
}

// textCSS reads a value written as plain text, or a number, which kinds
// that tools add beyond the format's own (opacity, rotation) use.
func textCSS(token any) (string, bool) {
	switch written := token.(type) {
	case string:
		return written, true
	case float64:
		return formatNumber(written), true
	}
	return "", false
}

// pixelCSS reads a length as tools such as Penpot write it: a number in
// pixels, or text with its unit.
func pixelCSS(token any) (string, bool) {
	if length, readable := dimensionCSS(token); readable {
		return length, true
	}
	switch written := token.(type) {
	case float64:
		return formatNumber(written) + "px", true
	case string:
		if _, err := strconv.ParseFloat(written, 64); err == nil {
			return written + "px", true
		}
		return written, written != ""
	}
	return "", false
}

// borderCSS writes a design-token border as CSS.
func borderCSS(token any) (string, bool) {
	fields, isObject := token.(map[string]any)
	if !isObject {
		return "", false
	}
	width, readableWidth := dimensionCSS(fields["width"])
	style, readableStyle := textCSS(fields["style"])
	color, readableColor := colorCSS(fields["color"])
	return width + " " + style + " " + color, readableWidth && readableStyle && readableColor
}

// transitionCSS writes a design-token transition as CSS.
func transitionCSS(token any) (string, bool) {
	fields, isObject := token.(map[string]any)
	if !isObject {
		return "", false
	}
	duration, readableDuration := durationCSS(fields["duration"])
	curve, readableCurve := cubicBezierCSS(fields["timingFunction"])
	delay, readableDelay := durationCSS(fields["delay"])
	if !readableDelay {
		delay, readableDelay = "0ms", fields["delay"] == nil
	}
	return duration + " " + curve + " " + delay, readableDuration && readableCurve && readableDelay
}

// gradientCSS writes design-token gradient stops as a linear gradient.
func gradientCSS(token any) (string, bool) {
	stops, isList := token.([]any)
	if !isList || len(stops) == 0 {
		return "", false
	}
	var written []string
	for _, stop := range stops {
		fields, isObject := stop.(map[string]any)
		if !isObject {
			return "", false
		}
		color, readable := colorCSS(fields["color"])
		position, isNumber := fields["position"].(float64)
		if !readable || !isNumber {
			return "", false
		}
		written = append(written, color+" "+formatNumber(position*100)+"%")
	}
	return "linear-gradient(" + strings.Join(written, ", ") + ")", true
}
