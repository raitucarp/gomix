package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// utilityFamilyEntry is one CSS property of the Styles section, as
// utility/styling_reference.go lists it.
type utilityFamilyEntry struct {
	category  string // the name of its category's page group, such as LayoutGroup
	property  string
	utilities []string
	colours   bool // the family also comes in one utility per colour scale
}

// utilityCall is one call of a utility, as source.
type utilityCall struct {
	source string
}

// stylesSource is what the Styles pages need from the styles package and
// the utility package's alias file.
type stylesSource struct {
	parameters map[string]*ast.FieldList // by the styles package's name
	typeParams map[string]map[string]bool
	original   map[string]string // alias name to the styles package's name
	alias      map[string]string // the styles package's name to alias name
}

// loadPropertyFamilies reads the families of utility/styling_reference.go.
func loadPropertyFamilies(site string) ([]utilityFamilyEntry, error) {
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, filepath.Join(site, "utility", "styling_reference.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	var families []utilityFamilyEntry
	ast.Inspect(file, func(node ast.Node) bool {
		literal, isLiteral := node.(*ast.CompositeLit)
		if !isLiteral {
			return true
		}
		title := ""
		var calls []*ast.CallExpr
		for _, element := range literal.Elts {
			pair, isPair := element.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}
			key, _ := pair.Key.(*ast.Ident)
			switch {
			case key != nil && key.Name == "Group":
				if group, isGroup := pair.Value.(*ast.Ident); isGroup {
					title = group.Name
				}
			case key != nil && key.Name == "Families":
				if list, isList := pair.Value.(*ast.CompositeLit); isList {
					for _, item := range list.Elts {
						if call, isCall := item.(*ast.CallExpr); isCall {
							calls = append(calls, call)
						}
					}
				}
			}
		}
		if title == "" || calls == nil {
			return true
		}
		for _, call := range calls {
			function, _ := call.Fun.(*ast.Ident)
			if function == nil || len(call.Args) == 0 {
				continue
			}
			entry := utilityFamilyEntry{category: title, property: stringLiteral(call.Args[0])}
			first := 1
			if function.Name == "familyWithForms" {
				first = 2
				if identifier, isIdentifier := call.Args[1].(*ast.Ident); isIdentifier && identifier.Name == "colourForms" {
					entry.colours = true
				}
				if binary, isBinary := call.Args[1].(*ast.BinaryExpr); isBinary {
					if identifier, isIdentifier := binary.X.(*ast.Ident); isIdentifier && identifier.Name == "colourForms" {
						entry.colours = true
					}
				}
			}
			for _, argument := range call.Args[first:] {
				entry.utilities = append(entry.utilities, stringLiteral(argument))
			}
			families = append(families, entry)
		}
		return false
	})
	return families, nil
}

// stringLiteral is the text of a string literal, or "" for anything else.
func stringLiteral(expression ast.Expr) string {
	literal, isLiteral := expression.(*ast.BasicLit)
	if !isLiteral || literal.Kind != token.STRING {
		return ""
	}
	text, err := strconv.Unquote(literal.Value)
	if err != nil {
		return ""
	}
	return text
}

// loadStylesSource reads the utilities of the styles package and the names
// the utility package's alias file gives them.
func loadStylesSource(root string, aliasFile string) (stylesSource, error) {
	source := stylesSource{parameters: map[string]*ast.FieldList{}, typeParams: map[string]map[string]bool{}, original: map[string]string{}, alias: map[string]string{}}
	fileSet := token.NewFileSet()
	packages, err := parser.ParseDir(fileSet, filepath.Join(root, "styles"), func(info fs.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, 0)
	if err != nil {
		return source, err
	}
	for _, styles := range packages {
		for _, file := range styles.Files {
			for _, declaration := range file.Decls {
				function, isFunction := declaration.(*ast.FuncDecl)
				if !isFunction || function.Recv != nil || !function.Name.IsExported() || function.Type.Results.NumFields() != 1 {
					continue
				}
				if result, isIdentifier := function.Type.Results.List[0].Type.(*ast.Ident); !isIdentifier || result.Name != "ApplyProp" {
					continue
				}
				source.parameters[function.Name.Name] = function.Type.Params
				names := map[string]bool{}
				if function.Type.TypeParams != nil {
					for _, field := range function.Type.TypeParams.List {
						for _, name := range field.Names {
							names[name.Name] = true
						}
					}
				}
				source.typeParams[function.Name.Name] = names
			}
		}
	}
	aliases, err := parser.ParseFile(fileSet, aliasFile, nil, 0)
	if err != nil {
		return source, err
	}
	for _, declaration := range aliases.Decls {
		switch typed := declaration.(type) {
		case *ast.GenDecl:
			for _, spec := range typed.Specs {
				value, isValue := spec.(*ast.ValueSpec)
				if !isValue || len(value.Values) != 1 {
					continue
				}
				if selector, isSelector := value.Values[0].(*ast.SelectorExpr); isSelector {
					if qualifier, isIdentifier := selector.X.(*ast.Ident); isIdentifier && qualifier.Name == "styles" {
						source.original[value.Names[0].Name] = selector.Sel.Name
						source.alias[selector.Sel.Name] = value.Names[0].Name
					}
				}
			}
		case *ast.FuncDecl:
			if typed.Body == nil || len(typed.Body.List) != 1 {
				continue
			}
			returned, isReturn := typed.Body.List[0].(*ast.ReturnStmt)
			if !isReturn || len(returned.Results) != 1 {
				continue
			}
			call, isCall := returned.Results[0].(*ast.CallExpr)
			if !isCall {
				continue
			}
			function := call.Fun
			if index, isIndex := function.(*ast.IndexExpr); isIndex {
				function = index.X
			}
			if index, isIndex := function.(*ast.IndexListExpr); isIndex {
				function = index.X
			}
			if selector, isSelector := function.(*ast.SelectorExpr); isSelector {
				if qualifier, isIdentifier := selector.X.(*ast.Ident); isIdentifier && qualifier.Name == "styles" {
					source.original[typed.Name.Name] = selector.Sel.Name
					source.alias[selector.Sel.Name] = typed.Name.Name
				}
			}
		}
	}
	return source, nil
}

// calls writes the calls of one utility a page shows: one with no
// arguments when it takes none or only optional ones, and one with sample
// arguments when it takes any.
func (source stylesSource) calls(name string) []utilityCall {
	original, found := source.original[name]
	if !found {
		return nil
	}
	parameters := source.parameters[original]
	if parameters == nil {
		return nil
	}
	if parameters.NumFields() == 0 {
		return []utilityCall{{source: name + "()"}}
	}
	var calls []utilityCall
	optional := true
	for _, field := range parameters.List {
		ellipsis, isEllipsis := field.Type.(*ast.Ellipsis)
		if !isEllipsis {
			optional = false
			continue
		}
		// A utility that wraps other utilities, as a variant does, writes
		// nothing on its own.
		if element, isIdentifier := ellipsis.Elt.(*ast.Ident); isIdentifier && element.Name == "ApplyProp" {
			optional = false
		}
	}
	if optional {
		calls = append(calls, utilityCall{source: name + "()"})
	}
	if arguments, ok := source.sampleArguments(name, original, parameters); ok {
		calls = append(calls, utilityCall{source: name + "(" + arguments + ")"})
	}
	return calls
}

// sampleArguments writes arguments for a utility: those utilitySamples
// gives it, or a sample of each parameter's type.
func (source stylesSource) sampleArguments(name string, original string, parameters *ast.FieldList) (string, bool) {
	if sample, found := utilitySamples[name]; found {
		return sample, sample != ""
	}
	var arguments []string
	for _, field := range parameters.List {
		parameter := field.Type
		if ellipsis, isEllipsis := parameter.(*ast.Ellipsis); isEllipsis {
			parameter = ellipsis.Elt
		}
		argument := ""
		switch typed := parameter.(type) {
		case *ast.Ident:
			switch {
			case source.typeParams[original][typed.Name]:
				argument = "4"
			case typed.Name == "int":
				argument = "2"
			case typed.Name == "float32" || typed.Name == "float64":
				argument = "0.5"
			case typed.Name == "any":
				argument = "4"
			case typed.Name == "string":
				argument = `"value"`
			case typed.Name == "ApplyProp":
				return "", false
			}
		case *ast.SelectorExpr:
			if typed.Sel.Name == "Value" {
				argument = "Rem(2)"
			}
		}
		if argument == "" {
			return "", false
		}
		count := len(field.Names)
		if count == 0 {
			count = 1
		}
		for range count {
			arguments = append(arguments, argument)
		}
	}
	return strings.Join(arguments, ", "), true
}

// utilitySamples are the arguments a page shows a utility with, where a
// sample of the parameter's type would not read well. "" leaves the
// utility out.
var utilitySamples = map[string]string{
	"Aspect": `Literal("4 / 3")`, "Columns": "Number(3)", "ObjectBy": `Literal("center top")`,
	"Z": "10", "ZBy": "Number(100)", "Basis": "Rem(16)", "BasisFraction": "0.5", "FlexFraction": "0.5", "FlexBy": `Literal("2 1 0%")`,
	"GrowNumber": "2", "GrowValue": "Number(3)", "ShrinkBy": "Number(2)", "Order": "2", "NegOrder": "1", "OrderBy": "Number(5)",
	"GridCols": "3", "GridColsAutoFit": "Rem(12)", "GridColsBy": "RepeatTracks(2, FreeSpace(1))", "GridColumnTracks": "Rem(12), FreeSpace(1)", "GridRowTracks": "Auto(), FreeSpace(1), Auto()", "GridRows": "3", "GridRowsBy": "RepeatTracks(2, Auto())",
	"ColSpan": "2", "ColSpanBy": "Number(3)", "ColStart": "2", "NegColStart": "1", "ColStartBy": "Number(2)", "ColEnd": "3", "NegColEnd": "1",
	"ColEndBy": "Number(3)", "CssCol": "2", "NegCol": "1", "ColBy": `Literal("1 / -1")`,
	"RowSpan": "2", "RowSpanBy": "Number(3)", "RowStart": "2", "NegRowStart": "1", "RowStartBy": "Number(2)", "RowEnd": "3", "NegRowEnd": "1",
	"RowEndBy": "Number(3)", "Row": "2", "NegRow": "1", "RowBy": `Literal("1 / -1")`,
	"AutoColsBy": "Between(Rem(4), FreeSpace(1))", "AutoRowsBy": "Between(Rem(4), Auto())", "AutoCols": "16", "AutoRows": "8",
	"GapBy": "Rem(1.5)", "SpaceXBy": "Rem(1.5)", "SpaceYBy": "Rem(1.5)", "TabSize": "4", "TabSizeBy": "ValuePx(24)", "Zoom": "125", "ZoomBy": "Number(1.1)", "BackdropOpacityBy": "Number(0.6)", "BackdropOpacity": "60", "FontFeatureSettingsBy": `Literal("\"smcp\"")`, "GapXBy": "Rem(1.5)", "GapYBy": "Rem(1.5)",
	"WFraction": "0.5", "MinWFraction": "0.5", "MaxWFraction": "0.5", "HFraction": "0.5", "MinHFraction": "0.5", "MaxHFraction": "0.5", "SizeFraction": "0.5", "InlineSizeFraction": "0.5", "MinInlineSizeFraction": "0.5", "MaxInlineSizeFraction": "0.5", "BlockSizeFraction": "0.5", "MinBlockSizeFraction": "0.5", "MaxBlockSizeFraction": "0.5",
	"WBy": "Rem(20)", "MinWBy": "Rem(12)", "MaxWBy": "Rem(40)", "HValueBy": "Rem(6)", "MinHBy": "Rem(4)", "MaxHBy": "Rem(12)", "SizeBy": "Rem(4)", "InlineSizeBy": "Rem(20)", "MinInlineSizeBy": "Rem(12)", "MaxInlineSizeBy": "Rem(40)", "BlockSizeBy": "Rem(6)", "MinBlockSizeBy": "Rem(4)", "MaxBlockSizeBy": "Rem(12)",
	"FontFamilyBy": `Literal("Georgia, serif")`, "TextSizeBy": "Rem(1.375)", "FontWeightBy": "Number(650)", "FontStretchPercentage": "125",
	"FontStretchBy": "Percent(110)", "TrackingBy": "ValueEm(0.05)", "LineClamp": "2", "LineClampBy": "Number(4)", "LeadingBy": "Number(1.8)",
	"ListImage": `Url("/images/marker.svg")`, "CssList": `Literal("square")`, "Decoration": "2", "DecorationBy": "ValuePx(3)",
	"UnderlineOffset": "4", "NegUnderlineOffset": "2", "UnderlineOffsetBy": "ValuePx(6)", "Indent": "8", "NegIndent": "4", "IndentBy": "Rem(2)",
	"AlignBy": `Literal("text-top")`, "CssContent": `Literal("\"→ \"")`,
	"Bg": `Url("/images/waves.svg")`, "BgLinear": "Number(90)", "BgRadial": `Literal("circle at center")`, "BgConic": "Number(180)",
	"From": `Literal("#0ea5e9")`, "Via": `Literal("#14b8a6")`, "To": `Literal("#ec4899")`, "BgPosition": `Literal("center top")`, "BgSize": `Literal("50% auto")`,
	"Rounded": "Rem(1.25)", "Opacity": "Percent(40)",
	"Mask": `Literal("linear-gradient(black, transparent)")`, "MaskLinear": "45", "MaskConic": "90", "MaskPosition": `Literal("center")`, "MaskSize": `Literal("50%")`,
	"Filter": `Literal("grayscale(1) blur(2px)")`, "Blur": "ValuePx(3)", "Brightness": "125", "Contrast": "125", "HueRotate": "90", "Saturate": "150",
	"BackdropFilter": `Literal("blur(4px)")`, "BackdropBlur": "ValuePx(4)", "BackdropBrightness": "125", "BackdropContrast": "125",
	"BackdropHueRotate": "90", "BackdropSaturate": "150", "BorderSpacing": "2", "BorderSpacingX": "2", "BorderSpacingY": "2",
	"Duration": "300", "Ease": `Literal("cubic-bezier(0.2, 0.8, 0.2, 1)")`, "Delay": "150", "Animate": `Literal("spin 2s linear infinite")`,
	"Perspective": "ValuePx(600)", "PerspectiveOrigin": `Literal("top left")`,
	"Rotate": "45", "RotateX": "45", "RotateY": "45", "RotateZ": "45", "Scale": "110", "ScaleX": "125", "ScaleY": "75", "ScaleZ": "110",
	"Skew": "12", "SkewX": "12", "SkewY": "6", "Transform": `Literal("rotate(10deg) scale(1.1)")`, "Origin": `Literal("top left")`,
	"Translate": "4", "TranslateX": "4", "TranslateY": "2", "TranslateZ": "4", "TranslateXY": "Rem(1), Rem(0.5)",
	"Cursor": `Literal("crosshair")`, "ScrollbarColor": `Literal("#0ea5e9"), Literal("transparent")`, "ScrollbarThumbColor": `Literal("#0ea5e9")`, "ScrollbarTrackColor": `Literal("#e0f2fe")`,
	"WillChange": `Literal("transform")`, "AnchorName": `"--menu"`, "PositionAnchor": `"--menu"`, "PositionArea": `"bottom"`,
	"PositionTryFallbacks": `"flip-block"`, "Stroke": "2", "CSSProperty": `"clip-path", "circle(50%)"`,
	"TextColor": "TokenPaletteInk", "BgColor": "TokenPaletteFill", "BorderColor": "TokenPaletteFill", "Accent": "TokenPaletteFill",
	"Fill": "TokenPaletteFill", "OutlineColor": "TokenPaletteFill", "RingColor": "TokenPaletteFill", "InsetRingColor": "TokenPaletteFill",
	"DecorationColor": "TokenPaletteFill", "Caret": "TokenPaletteFill", "DivideColor": "TokenPaletteFill", "StrokeColor": "TokenPaletteFill",
	"Border": "ValuePx(4)", "Outline": "ValuePx(2)", "Ring": "ValuePx(4)", "InsetRing": "ValuePx(4)",
	"SelectPicker": "BgColor(TokenSurfaceCard), RoundedLg()", "SelectPickerIcon": "Rotate(180)", "OptionCheckmark": "TextColor(TokenPaletteInk)",
}

// propertyKinds say what each property's examples are shown on. A family
// missing from the map takes its category's kind from categoryKinds.
var propertyKinds = map[string]string{
	"aspect-ratio": "aspect", "columns": "columns", "display": "flex", "float": "float", "object-fit": "image", "object-position": "image",
	"overflow": "overflow", "box-sizing": "padding", "visibility": "box", "isolation": "none", "z-index": "none", "position": "none",
	"flex-basis": "flexItem", "flex": "flexItem", "flex-grow": "flexItem", "flex-shrink": "flexItem", "order": "flexItem",
	"grid-column": "gridItem", "grid-row": "gridItem", "justify-self": "gridItem", "align-self": "flexItem", "place-self": "gridItem",
	"grid-template-columns": "grid", "grid-template-rows": "grid", "grid-auto-flow": "grid", "grid-auto-columns": "grid", "grid-auto-rows": "grid",
	"justify-items": "grid", "place-items": "grid", "place-content": "grid", "align-content": "flexWrap",
	"padding": "padding", "margin": "margin",
	"width": "width", "min-width": "width", "max-width": "width", "height": "height", "min-height": "height", "max-height": "height", "width and height": "size", "inline-size": "width", "min-inline-size": "width", "max-inline-size": "width", "block-size": "height", "min-block-size": "height", "max-block-size": "height", "space between children": "space",
	"line-clamp": "paragraph", "line-height": "paragraph", "text-align": "paragraph", "text-overflow": "paragraph", "text-wrap": "paragraph",
	"text-indent": "paragraph", "white-space": "paragraph", "word-break": "paragraph", "overflow-wrap": "paragraph", "hyphens": "paragraph",
	"list-style-image": "list", "list-style-position": "list", "list-style-type": "list",
	"text-decoration-color": "decoration", "text-decoration-style": "decoration", "text-decoration-thickness": "decoration", "text-underline-offset": "decoration",
	"content": "none", "vertical-align": "none", "tab-size": "none", "font-feature-settings": "text", "font-smoothing": "text",
	"background-attachment": "none", "background-clip": "backgroundBox", "background-origin": "backgroundBox", "background-position": "backgroundBox",
	"background-repeat": "backgroundBox", "background-size": "backgroundBox", "gradient colour stops": "gradient", "background-image": "gradient",
	"border-color": "borderBox", "border-style": "borderBox", "divide width (borders between children)": "divide", "divide colour": "divide",
	"divide style": "divide", "outline-color": "outlineBox", "outline-style": "outlineBox", "outline-offset": "outlineBox", "outline-width": "outlineBox",
	"background-blend-mode": "none", "mask-clip": "none", "mask-composite": "none", "mask-mode": "none", "mask-origin": "none",
	"mask-repeat": "none", "mask-type": "none", "backdrop-filter": "backdrop",
	"transition-property": "transition", "transition-behavior": "transition", "transition-duration": "transition",
	"transition-timing-function": "transition", "transition-delay": "transition", "animation": "box",
	"backface-visibility": "none", "perspective": "none", "perspective-origin": "none", "transform-style": "none", "zoom": "box", "transform-origin": "box",
	"accent-color": "checkbox", "caret-color": "textInput", "appearance": "select", "customizable select": "none", "color-scheme": "none",
	"field-sizing": "textArea", "forced-color-adjust": "none", "cursor": "interactive", "pointer-events": "interactive", "resize": "resize", "user-select": "interactive",
	"touch-action": "interactive", "scroll-behavior": "none", "will-change": "none", "anchor positioning": "none", "scrollbar": "overflow",
	"any declaration, written as it is": "box",
}

// categoryKinds are the kinds of the families propertyKinds leaves out,
// by the page group of their category.
var categoryKinds = map[string]string{
	"LayoutGroup": "none", "FlexboxAndGridGroup": "flex", "TypographyGroup": "text", "BackgroundsGroup": "box", "BordersGroup": "box", "EffectsGroup": "box",
	"FiltersGroup": "box", "TablesGroup": "none", "TransitionsAndAnimationGroup": "box", "TransformsGroup": "box", "InteractivityGroup": "none", "VectorGraphicsGroup": "svg",
}

// kindTemplates write an example of each kind around %s, the utilities it
// shows; the base utilities give the sample a size and colour.
var kindTemplates = map[string]string{
	"none":          `Div(Text("Harbour times")).Element().Style(%s)`,
	"box":           `Div().Element().Style(W(16), H(16), RoundedMd(), BgColor(TokenPaletteFill), %s)`,
	"aspect":        `Div().Element().Style(W(32), BgColor(TokenPaletteFill), %s)`,
	"borderBox":     `Div().Element().Style(W(16), H(16), BgColor(TokenSurfaceSoft), Border(ValuePx(4)), BorderColor(TokenPaletteFill), %s)`,
	"outlineBox":    `Div().Element().Style(W(16), H(16), RoundedMd(), BgColor(TokenSurfaceSoft), Outline(ValuePx(2)), OutlineColor(TokenPaletteFill), %s)`,
	"backgroundBox": `Div().Element().Style(W(32), H(16), Border(), BorderColor(TokenEdge), BgLinear(Number(135)), From(Literal("#0ea5e9")), To(Literal("#14b8a6")), BgNoRepeat(), %s)`,
	"gradient":      `Div().Element().Style(W(32), H(16), RoundedMd(), BgLinear(Number(90)), From(Literal("#0ea5e9")), To(Literal("#ec4899")), %s)`,
	"backdrop":      `Div(Div(Text("Glass")).Element().Style(Px(4), Py(2), RoundedMd(), BgWhiteAlpha(4), %s)).Element().Style(CssP(4), BgLinear(Number(90)), From(Literal("#0ea5e9")), To(Literal("#ec4899")))`,
	"text":          `P(Text("Ferries cross the harbour at dawn.")).Element().Style(%s)`,
	"decoration":    `P(Text("Ferries cross the harbour at dawn.")).Element().Style(Underline(), %s)`,
	"paragraph":     `P(Text("The first ferry of the day leaves Portsmouth at twenty past six and reaches Ryde forty minutes later, weather allowing, with a café on the upper deck.")).Element().Style(MaxW(64), %s)`,
	"list":          `Ul(Li(Text("Life jackets")), Li(Text("Flares")), Li(Text("A radio"))).Element().Style(Pl(6), %s)`,
	"flex":          `Div(Span(Text("1")), Span(Text("2")), Span(Text("3"))).Element().Style(CssFlex(), Gap(2), DirectChildren(Px(4), Py(2), RoundedMd(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)), %s)`,
	"space":         `Div(Span(Text("1")), Span(Text("2")), Span(Text("3"))).Element().Style(CssFlex(), DirectChildren(Px(4), Py(2), RoundedMd(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)), %s)`,
	"flexWrap":      `Div(Span(Text("1")), Span(Text("2")), Span(Text("3")), Span(Text("4")), Span(Text("5"))).Element().Style(CssFlex(), FlexWrap(), Gap(2), W(48), H(40), DirectChildren(W(16), Py(2), RoundedMd(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)), %s)`,
	"grid":          `Div(Span(Text("1")), Span(Text("2")), Span(Text("3")), Span(Text("4")), Span(Text("5"))).Element().Style(CssGrid(), GridCols(3), Gap(2), DirectChildren(Px(4), Py(2), RoundedMd(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)), %s)`,
	"flexItem":      `Div(Span(Text("1")), Span(Text("2")).Element().Style(%s), Span(Text("3"))).Element().Style(CssFlex(), Gap(2), H(24), DirectChildren(Px(4), Py(2), RoundedMd(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)))`,
	"gridItem":      `Div(Span(Text("1")), Span(Text("2")).Element().Style(%s), Span(Text("3")), Span(Text("4"))).Element().Style(CssGrid(), GridCols(4), Gap(2), DirectChildren(Px(4), Py(2), RoundedMd(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)))`,
	"columns":       `P(Text("The first ferry of the day leaves Portsmouth at twenty past six and reaches Ryde forty minutes later, weather allowing. Bicycles travel free, and dogs on a lead are welcome on the open deck.")).Element().Style(%s)`,
	"float":         `Div(Span(Text("Float")).Element().Style(Px(4), Py(2), Mr(3), RoundedMd(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), %s), Text("Text flows around a floated box when there is room beside it, and below it when there is not.")).Element().Style(FlowRoot(), MaxW(80))`,
	"image":         `Img().Src(HarbourDayImage).Alt("The harbour").Element().Style(W(48), H(24), BgColor(TokenSurfaceSoft), %s)`,
	"overflow":      `Div(P(Text("The first ferry of the day leaves Portsmouth at twenty past six and reaches Ryde forty minutes later, weather allowing, with a café on the upper deck."))).Element().Style(W(48), H(16), CssP(2), Border(), BorderColor(TokenEdge), %s)`,
	"padding":       `Div(Div(Text("Content")).Element().Style(BgColor(TokenSurfaceSoft))).Element().Style(BgColor(TokenPaletteFill), %s)`,
	"margin":        `Div(Div(Text("Content")).Element().Style(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), %s)).Element().Style(FlowRoot(), Border(), BorderDashed(), BorderColor(TokenEdge))`,
	"width":         `Div(Text("Width")).Element().Style(Py(2), Px(2), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), %s)`,
	"height":        `Div(Div(Text("Height")).Element().Style(W(24), Px(2), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), %s)).Element().Style(H(32))`,
	"size":          `Div().Element().Style(RoundedMd(), BgColor(TokenPaletteFill), %s)`,
	"divide":        `Div(P(Text("06:20 Portsmouth")), P(Text("07:00 Ryde")), P(Text("07:40 Portsmouth"))).Element().Style(DivideY(), DirectChildren(Py(2)), %s)`,
	"transition":    `Div(Text("Hover me")).Element().Style(Px(4), Py(2), RoundedMd(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), Hover(Scale(110)), %s)`,
	"checkbox":      `HtmlInput().TypeCheckbox().Checked().Element().Style(W(6), H(6), %s)`,
	"textInput":     `HtmlInput().TypeText().Value("Click and type").Element().Style(Px(3), Py(2), Border(), BorderColor(TokenEdge), RoundedMd(), %s)`,
	"textArea":      `TextArea().Placeholder("Type a few lines").Element().Style(Px(3), Py(2), Border(), BorderColor(TokenEdge), RoundedMd(), %s)`,
	"select":        `HtmlSelect(Option(Text("Portsmouth")), Option(Text("Ryde"))).Element().Style(Px(3), Py(2), Border(), BorderColor(TokenEdge), RoundedMd(), %s)`,
	"interactive":   `Div(Text("Try it here")).Element().Style(Px(4), Py(2), Border(), BorderColor(TokenEdge), RoundedMd(), %s)`,
	"resize":        `Div(Text("Drag the corner")).Element().Style(W(48), H(16), CssP(2), OverflowAuto(), Border(), BorderColor(TokenEdge), RoundedMd(), %s)`,
	"svg":           `Sailboat().Style(W(12), H(12), %s)`,
}

// propertyExample is one example of a page, as source.
type propertyExample struct {
	name   string // basic, hover or responsive
	source string
	styles []string // the utilities the example writes, as source
}

// propertyPage is everything generated for one property's page.
type propertyPage struct {
	family   utilityFamilyEntry
	kind     string
	calls    []utilityCall
	examples []propertyExample
	colours  []string // the colour scale utilities, by scale: BgBlue
}

// loadPropertyPages generates the calls and examples of every property.
func loadPropertyPages(root string, site string) ([]propertyPage, error) {
	families, err := loadPropertyFamilies(site)
	if err != nil {
		return nil, err
	}
	source, err := loadStylesSource(root, filepath.Join(site, "utility", "alias.go"))
	if err != nil {
		return nil, err
	}
	var pages []propertyPage
	for _, family := range families {
		page := propertyPage{family: family, kind: propertyKinds[family.property]}
		if page.kind == "" {
			page.kind = categoryKinds[family.category]
		}
		for _, name := range family.utilities {
			page.calls = append(page.calls, source.calls(name)...)
		}
		if family.colours && len(family.utilities) > 0 {
			prefix := strings.TrimSuffix(family.utilities[0], "Color")
			for _, scale := range colourScales {
				if _, found := source.original[prefix+scale]; found {
					page.colours = append(page.colours, prefix+scale)
				}
			}
		}
		page.examples = examplesOf(page)
		pages = append(pages, page)
	}
	return pages, nil
}

// colourScales are the colour scales of the theme, in the order the pages
// show them: the Radix scales, then the Tailwind CSS palettes.
var colourScales = []string{
	"Gray", "Mauve", "Slate", "Sage", "Olive", "Sand", "Tomato", "Red", "Ruby", "Crimson", "Pink", "Plum", "Purple", "Violet", "Iris", "Indigo",
	"Blue", "Cyan", "Teal", "Jade", "Green", "Grass", "Bronze", "Gold", "Brown", "Orange", "Amber", "Yellow", "Lime", "Mint", "Sky",
	"Emerald", "Fuchsia", "Rose", "Zinc", "Neutral", "Stone", "Mist", "Taupe",
}

// examplesOf writes a page's examples: the first utility on its own, and,
// when there are two, the second on hover and from the medium breakpoint.
func examplesOf(page propertyPage) []propertyExample {
	if len(page.calls) == 0 {
		return nil
	}
	template := kindTemplates[page.kind]
	if template == "" {
		template = kindTemplates["none"]
	}
	first := page.calls[0].source
	if len(page.colours) > 0 {
		first = page.colours[16%len(page.colours)] + "(700)"
	}
	examples := []propertyExample{{name: "basic", source: fmt.Sprintf(template, first), styles: stylesOf(template, first)}}
	second := ""
	for _, call := range page.calls[1:] {
		if call.source != first {
			second = call.source
			break
		}
	}
	if len(page.colours) > 1 {
		second = page.colours[(16+7)%len(page.colours)] + "(700)"
	}
	if second == "" {
		return examples
	}
	hover := first + ", Hover(" + second + ")"
	responsive := first + ", Md(" + second + ")"
	examples = append(examples,
		propertyExample{name: "hover", source: fmt.Sprintf(template, hover), styles: stylesOf(template, hover)},
		propertyExample{name: "responsive", source: fmt.Sprintf(template, responsive), styles: stylesOf(template, responsive)},
	)
	return examples
}

// stylesOf finds the utilities of the Style call that holds the shown
// utilities, so a page can show the CSS of the element they style.
func stylesOf(template string, shown string) []string {
	before, _, _ := strings.Cut(template, "%s")
	start := strings.LastIndex(before, "Style(")
	if start < 0 {
		return []string{shown}
	}
	list := before[start+len("Style("):] + shown
	return []string{list}
}

// emitPropertyPages renders the calls and examples as a Go source file.
func emitPropertyPages(pages []propertyPage) string {
	var builder strings.Builder
	builder.WriteString(generatedHeader + "package utility\n\n")
	builder.WriteString("// propertyCalls call each utility of each property, by the property,\n// with sample arguments where it takes any.\n")
	builder.WriteString("var propertyCalls = map[string][]utilityCall{\n")
	for _, page := range pages {
		fmt.Fprintf(&builder, "%s: {\n", quote(page.family.property))
		for _, call := range page.calls {
			fmt.Fprintf(&builder, "{Source: %s, Make: func() ApplyProp { return %s }},\n", quote(call.source), call.source)
		}
		builder.WriteString("},\n")
	}
	builder.WriteString("}\n\n")
	builder.WriteString("// propertyColours are the utilities of a colour property for each\n// colour scale, by the property.\n")
	builder.WriteString("var propertyColours = map[string][]colourScale{\n")
	for _, page := range pages {
		if len(page.colours) == 0 {
			continue
		}
		fmt.Fprintf(&builder, "%s: {\n", quote(page.family.property))
		for _, name := range page.colours {
			fmt.Fprintf(&builder, "{Name: %s, Make: %s},\n", quote(name), name)
		}
		builder.WriteString("},\n")
	}
	builder.WriteString("}\n\n")
	builder.WriteString("// propertySamples apply a utility to the sample each property's examples\n// are shown on, for the properties whose effect can be seen.\n")
	builder.WriteString("var propertySamples = map[string]func(utility ApplyProp) *HtmlElement{\n")
	for _, page := range pages {
		template, found := kindTemplates[page.kind]
		if !found || page.kind == "none" {
			continue
		}
		fmt.Fprintf(&builder, "%s: func(utility ApplyProp) *HtmlElement { return %s },\n", quote(page.family.property), fmt.Sprintf(template, "utility"))
	}
	builder.WriteString("}\n\n")
	builder.WriteString("// propertyKinds say what each property's examples are shown on.\n")
	builder.WriteString("var propertyKinds = map[string]string{\n")
	sorted := append([]propertyPage{}, pages...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].family.property < sorted[j].family.property })
	for _, page := range sorted {
		fmt.Fprintf(&builder, "%s: %s,\n", quote(page.family.property), quote(page.kind))
	}
	builder.WriteString("}\n\n")
	builder.WriteString("// propertyExamples show each property in use, by the property: its first\n// utility, then its second on hover and from the medium breakpoint.\n")
	builder.WriteString("var propertyExamples = map[string][]propertyExample{\n")
	for _, page := range pages {
		if len(page.examples) == 0 {
			continue
		}
		fmt.Fprintf(&builder, "%s: {\n", quote(page.family.property))
		for _, example := range page.examples {
			fmt.Fprintf(&builder, "{Name: %s, Source: %s, Make: func() *HtmlElement { return %s }, Styles: func() []ApplyProp { return []ApplyProp{%s} }},\n",
				quote(example.name), quote(layOutCall(example.source, 0)), example.source, strings.Join(example.styles, ", "))
		}
		builder.WriteString("},\n")
	}
	builder.WriteString("}\n")
	return builder.String()
}
