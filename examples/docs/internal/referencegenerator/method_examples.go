package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// methodExample is one call of one builder method, as Go source: the
// element made by its constructor, then the method with sample arguments.
type methodExample struct {
	key    string // Function.Method, or HtmlElement.Method for the global ones
	source string
}

// elementSource is what the method examples need from the element
// package: methods by receiver type, constructors and named constants.
type elementSource struct {
	methods      map[string][]*ast.FuncDecl // by receiver type
	constructors map[string]*ast.FuncDecl   // by function name
	constants    map[string][]string        // constant names by type, in order
	underlying   map[string]string          // the basic type each named type is made of
	aliases      map[string]string
}

// inputTypeCheck finds the input type a method needs, from the first
// comparison of the builder's type in its body.
var inputTypeCheck = regexp.MustCompile(`i\.inputType != (\w+InputType)`)

// loadMethodExamples writes one example for every method of every element
// builder and of HtmlElement.
func loadMethodExamples(root string, aliasFile string, builders []elementBuilder) ([]methodExample, error) {
	fileSet := token.NewFileSet()
	source := elementSource{methods: map[string][]*ast.FuncDecl{}, constructors: map[string]*ast.FuncDecl{}, constants: map[string][]string{}, underlying: map[string]string{}}
	paths, err := filepath.Glob(filepath.Join(root, "element", "*.go"))
	if err != nil {
		return nil, err
	}
	bodies := map[*ast.FuncDecl]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		for _, declaration := range file.Decls {
			switch typed := declaration.(type) {
			case *ast.FuncDecl:
				if !typed.Name.IsExported() {
					continue
				}
				if typed.Recv == nil {
					source.constructors[typed.Name.Name] = typed
					continue
				}
				receiver := receiverName(typed.Recv.List[0].Type)
				source.methods[receiver] = append(source.methods[receiver], typed)
				bodies[typed] = nodeText(fileSet, typed.Body)
			case *ast.GenDecl:
				if typed.Tok == token.TYPE {
					for _, spec := range typed.Specs {
						named := spec.(*ast.TypeSpec)
						if basic, isIdentifier := named.Type.(*ast.Ident); isIdentifier {
							source.underlying[named.Name.Name] = basic.Name
						}
					}
					continue
				}
				if typed.Tok != token.CONST {
					continue
				}
				for _, spec := range typed.Specs {
					value := spec.(*ast.ValueSpec)
					if identifier, isIdentifier := value.Type.(*ast.Ident); isIdentifier {
						for _, name := range value.Names {
							source.constants[identifier.Name] = append(source.constants[identifier.Name], name.Name)
						}
					}
				}
			}
		}
	}
	if source.aliases, err = elementAliases(fileSet, aliasFile); err != nil {
		return nil, err
	}
	var examples []methodExample
	for _, builder := range builders {
		constructor := source.constructors[builder.name]
		receiver := receiverName(constructor.Type.Results.List[0].Type)
		if receiver == "HtmlElement" {
			continue
		}
		made := source.construct(builder)
		for _, method := range source.methods[receiver] {
			if sharedBuilderMethods[method.Name.Name] || deprecated(method) {
				continue
			}
			arguments, ok := source.sampleArguments(method)
			if !ok {
				continue
			}
			call := made
			body := bodies[optionOf(method, source.methods[receiver])]
			if match := inputTypeCheck.FindStringSubmatch(body); match != nil && method.Name.Name != "Type" {
				call += ".Type(" + source.alias(match[1]) + ")"
			} else if strings.Contains(body, "takesRange()") {
				call += ".Type(" + source.alias("NumberInputType") + ")"
			}
			examples = append(examples, methodExample{key: builder.name + "." + method.Name.Name, source: call + "." + method.Name.Name + "(" + arguments + ")"})
		}
	}
	for _, method := range source.methods["HtmlElement"] {
		if sharedBuilderMethods[method.Name.Name] || deprecated(method) {
			continue
		}
		if arguments, ok := source.sampleArguments(method); ok {
			examples = append(examples, methodExample{key: "HtmlElement." + method.Name.Name, source: `Span(Text("Harbour times")).Element().` + method.Name.Name + "(" + arguments + ")"})
		}
	}
	sort.Slice(examples, func(i, j int) bool { return examples[i].key < examples[j].key })
	return examples, nil
}

// deprecated reports whether a method's doc comment marks it deprecated,
// so the reference shows no example of it.
func deprecated(method *ast.FuncDecl) bool {
	return method.Doc != nil && strings.Contains(method.Doc.Text(), "Deprecated:")
}

// optionOf is the method a shortcut calls, such as FormEncoding for
// FormEncodingMultipart, whose body says what the attribute needs;
// any other method is its own.
func optionOf(method *ast.FuncDecl, methods []*ast.FuncDecl) *ast.FuncDecl {
	if method.Body == nil || len(method.Body.List) != 1 {
		return method
	}
	returned, isReturn := method.Body.List[0].(*ast.ReturnStmt)
	if !isReturn || len(returned.Results) != 1 {
		return method
	}
	call, isCall := returned.Results[0].(*ast.CallExpr)
	if !isCall {
		return method
	}
	selector, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return method
	}
	for _, option := range methods {
		if option.Name.Name == selector.Sel.Name && option != method {
			return option
		}
	}
	return method
}

// sharedBuilderMethods write no attribute, or take what an example cannot
// show in a line.
var sharedBuilderMethods = map[string]bool{
	"Element": true, "Render": true, "Component": true, "InsideHead": true, "Children": true, "As": true, "GetNode": true,
	"AddAttribute": true, "AddAttributeBool": true, "RemoveAttribute": true, "GetAttribute": true, "GetData": true,
	"ClassName": true, "ChangeTagName": true, "Style": true, "PreferredClassName": true, "PrefixCss": true, "CSSProperty": true, "Clone": true,
}

// receiverName is the type a receiver or a result points to.
func receiverName(expression ast.Expr) string {
	if star, isStar := expression.(*ast.StarExpr); isStar {
		expression = star.X
	}
	if identifier, isIdentifier := expression.(*ast.Ident); isIdentifier {
		return identifier.Name
	}
	return ""
}

// alias is the name the alias file gives an element identifier.
func (source elementSource) alias(name string) string {
	if alias, found := source.aliases[name]; found {
		return alias
	}
	return name
}

// voidElements hold no content, or only elements of their own kind, so
// their examples pass none.
var voidElements = map[string]bool{
	"ColGroup": true,
	"Img":      true, "Input": true, "Br": true, "Hr": true, "Wbr": true, "Meta": true, "Link": true, "Base": true,
	"Source": true, "Track": true, "Col": true, "Area": true, "Param": true,
}

// contentSamples are the words each element's examples hold.
var contentSamples = map[string]string{
	"A": "Read the docs", "Abbr": "HTML", "Button": "Save", "Label": "Email", "Option": "Monthly", "OptGroup": "Plans",
	"Td": "42", "Th": "Price", "Li": "Pack a coat", "Q": "Calm seas all week", "Blockquote": "The crossing takes forty minutes.",
	"Del": "Tuesday", "Ins": "Wednesday", "Time": "noon", "Data": "Unit 21", "Meter": "6 of 8", "Progress": "70%",
	"Output": "12", "Details": "More", "Summary": "Can I bring a bicycle?", "Dialog": "Saved", "Title": "Harbour times",
	"Style": "p { margin: 0 }", "Canvas": "A chart of crossings", "Caption": "Sailings", "Legend": "Cabin", "Code": "go run .",
}

// construct writes the call that makes an element for its examples.
func (source elementSource) construct(builder elementBuilder) string {
	constructor := source.constructors[builder.name]
	content := contentSamples[builder.name]
	if content == "" {
		content = "Harbour times"
	}
	var arguments []string
	for _, field := range constructor.Type.Params.List {
		switch typed := field.Type.(type) {
		case *ast.Ellipsis:
			if !voidElements[builder.name] {
				if element, isIdentifier := typed.Elt.(*ast.Ident); isIdentifier && element.Name == "IsElement" {
					arguments = append(arguments, fmt.Sprintf("Text(%q)", content))
				}
			}
		case *ast.Ident:
			switch typed.Name {
			case "string":
				arguments = append(arguments, fmt.Sprintf("%q", content))
			case "IsElement":
				if voidElements[builder.name] {
					arguments = append(arguments, "nil")
				} else {
					arguments = append(arguments, fmt.Sprintf("Text(%q)", content))
				}
			}
		case *ast.StarExpr:
			arguments = append(arguments, fmt.Sprintf("Text(%q)", content))
		}
	}
	return builder.alias + "(" + strings.Join(arguments, ", ") + ")"
}

// stringSamples are realistic values for methods that take a string, by
// method name.
var stringSamples = map[string]string{
	"Href": `"/docs"`, "Src": `"/images/ferry.png"`, "Alt": `"The morning ferry"`, "Name": `"email"`, "Value": `"monthly"`,
	"Placeholder": `"you@example.com"`, "Download": `"timetable.pdf"`, "Id": `"timetable"`, "Title": `"Updated daily"`,
	"Class": `"timetable"`, "Role": `"note"`, "Action": `"/subscribe"`, "Form": `"signup"`, "For": `"email"`, "List": `"ports"`,
	"Pattern": `"[0-9]{5}"`, "Cite": `"https://example.com/report"`, "DateTime": `"2026-12-30T12:00"`, "Label": `"English"`,
	"Integrity": `"sha384-oqVuAfXRKap7fdgcCY5uykM6+R9GqQ8K/uxy9rx7HNQlGYl1kPzQho1wx4JwY8wC"`, "Nonce": `"r4nd0m"`,
	"Content": `"width=device-width, initial-scale=1"`, "CharSet": `"utf-8"`, "Coords": `"0,0,120,80"`, "Poster": `"/images/poster.png"`,
	"SrcDoc": `"<p>Hello</p>"`, "Allow": `"fullscreen"`, "Data": `"/files/map.pdf"`, "Type": `"text/html"`, "UseMap": `"#harbour"`,
	"PopoverTarget": `"help"`, "CommandFor": `"settings"`, "Slot": `"footer"`, "Is": `"fancy-button"`,
	"ItemId": `"urn:isbn:0-330-34032-8"`, "ItemType": `"https://schema.org/Event"`, "ItemProp": `"name"`, "ItemRef": `"organiser"`,
	"Ping": `"/analytics"`, "Headers": `"price"`, "FormAction": `"/save"`, "Min": `"1"`, "Max": `"8"`,
	"PreserveAspectRatio": `"xMidYMid meet"`, "Abbr": `"Cost"`, "Dirname": `"comment.dir"`,
	"FormMethod": `"post"`, "Rel": `"stylesheet"`, "HttpEquivalent": `"refresh"`, "SrcLang": `"en"`, "Kind": `"subtitles"`,
}

// intSamples are realistic values for methods that take a number.
var intSamples = map[string]string{
	"Width": "320", "Height": "180", "ColSpan": "2", "RowSpan": "2", "Span": "2", "Start": "3", "Rows": "4", "Cols": "40",
	"Maxlength": "80", "MaxLength": "80", "MinLength": "8", "Size": "20", "TabIndex": "0", "Value": "3", "Max": "8", "Min": "0",
	"High": "7", "Low": "2", "Optimum": "5",
}

// builderSamples are values of the builder types the attribute methods
// take, written with the names the docs alias them to.
func (source elementSource) builderSamples() map[string]string {
	media := source.alias("Media")
	return map[string]string{
		"MediaQuery":  media + "().MinimumWidth(Rem(48))",
		"SourceSet":   source.alias("Sources") + `().Width("/images/ferry-640.png", 640).Width("/images/ferry-1280.png", 1280)`,
		"SourceSizes": source.alias("Sizes") + "().When(" + media + "().MinimumWidth(Rem(48)), ViewportWidth(50)).Otherwise(ViewportWidth(100))",
	}
}

// sampleArguments writes arguments for a method, or reports that its
// parameters take something an example cannot write in a line.
func (source elementSource) sampleArguments(method *ast.FuncDecl) (string, bool) {
	name := method.Name.Name
	var arguments []string
	for _, field := range method.Type.Params.List {
		count := len(field.Names)
		if count == 0 {
			count = 1
		}
		parameter := field.Type
		if ellipsis, isEllipsis := parameter.(*ast.Ellipsis); isEllipsis {
			parameter, count = ellipsis.Elt, 1
		}
		argument, ok := source.sampleOf(name, parameter, len(method.Type.Params.List) > 1 || count > 1)
		if !ok {
			return "", false
		}
		for range count {
			arguments = append(arguments, argument)
		}
	}
	if name == "Data" && len(arguments) == 2 {
		arguments = []string{`"sailing"`, `"morning"`}
	}
	if name == "Aria" && len(arguments) == 2 {
		arguments = []string{`"label"`, `"Timetable"`}
	}
	if name == "Coords" {
		arguments = []string{"0", "0", "120", "80"}
	}
	if name == "ViewBox" {
		arguments = []string{"0", "0", "24", "24"}
	}
	return strings.Join(arguments, ", "), true
}

// sampleOf writes one argument of a parameter type.
func (source elementSource) sampleOf(method string, parameter ast.Expr, several bool) (string, bool) {
	switch typed := parameter.(type) {
	case *ast.Ident:
		switch typed.Name {
		case "string":
			if sample, found := stringSamples[method]; found && !several {
				return sample, true
			}
			return `"value"`, true
		case "int", "int64":
			if sample, found := intSamples[method]; found {
				return sample, true
			}
			return "2", true
		case "float64":
			return "0.5", true
		case "float32":
			return "80", true
		case "bool":
			return "true", true
		case "rune":
			return "'s'", true
		case "IsElement":
			return `P(Text("Hello"))`, true
		case "isInputAccept":
			return source.alias("InputImage"), true
		}
		if sample, found := source.builderSamples()[typed.Name]; found {
			return sample, true
		}
		if constants := source.constants[typed.Name]; len(constants) > 0 {
			return source.alias(constants[0]), true
		}
		if basic, found := source.underlying[typed.Name]; found {
			if basic == "bool" {
				return "false", true
			}
			return source.sampleOf(method, ast.NewIdent(basic), several)
		}
		return "", false
	case *ast.SelectorExpr:
		if qualifier, isIdentifier := typed.X.(*ast.Ident); isIdentifier && qualifier.Name == "time" && typed.Sel.Name == "Time" {
			return "time.Date(2027, time.January, 4, 12, 0, 0, 0, time.UTC)", true
		}
		if qualifier, isIdentifier := typed.X.(*ast.Ident); isIdentifier && qualifier.Name == "value" && typed.Sel.Name == "Value" {
			return "Rem(1.5)", true
		}
	case *ast.StarExpr:
		if receiverName(typed) == "HtmlElement" {
			return `P(Text("Hello"))`, true
		}
	}
	return "", false
}

// emitMethodExamples renders the examples as a Go source file: each one
// as code that runs and as the text of that code.
func emitMethodExamples(examples []methodExample) string {
	var builder strings.Builder
	builder.WriteString(generatedHeader + "package markup\n\nimport \"time\"\n\n")
	builder.WriteString("// methodExamples call each method of each element builder, by\n// Function.Method, or HtmlElement.Method for the global ones.\n")
	builder.WriteString("var methodExamples = map[string]methodExample{\n")
	for _, example := range examples {
		fmt.Fprintf(&builder, "%s: {Source: %s, Make: func() IsElement { return %s }},\n", quote(example.key), quote(example.source), example.source)
	}
	builder.WriteString("}\n")
	return builder.String()
}

// nodeText prints a node of the syntax tree as source.
func nodeText(fileSet *token.FileSet, node ast.Node) string {
	var builder strings.Builder
	printer.Fprint(&builder, fileSet, node)
	return builder.String()
}
