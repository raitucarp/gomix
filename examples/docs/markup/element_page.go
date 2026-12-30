package markup

import (
	"sort"
	"strings"
)

func init() {
	order := 20
	for _, group := range elementCatalogue {
		for _, element := range group.Entries {
			Register(DocumentationPage{
				Section: Elements,
				Order:   order,
				Slug:    strings.ToLower(element.Function),
				Title:   element.Function,
				Summary: element.Description,
				Group:   group.Title,
				// The Code button shows the file of the element's example,
				// not the file that makes every element page.
				SourceFile: exampleFiles[group.Path],
				Content:    func() IsComponent { return elementPage(group, element) },
			})
			order++
		}
	}
}

// exampleFiles hold the examples of each kind of element, by the path of
// the kind's page.
var exampleFiles = map[string]string{
	"/elements/sections":        "markup/element_examples_sections.go",
	"/elements/phrasing":        "markup/element_examples_text.go",
	"/elements/lists":           "markup/element_examples_lists.go",
	"/elements/forms":           "markup/element_examples_forms.go",
	"/elements/interactive":     "markup/element_examples_interactive.go",
	"/elements/media":           "markup/element_examples_media.go",
	"/elements/tables":          "markup/element_examples_tables.go",
	"/elements/vector-graphics": "markup/element_examples_vector.go",
	"/elements/document":        "markup/element_examples_document.go",
}

// elementPage is one element's page: what it is, how to make it, and
// every attribute the HTML standard gives it, with the method that writes
// each one or a note that none does yet.
func elementPage(group catalogueGroup, element catalogueEntry) IsComponent {
	reference := elementPackage()
	builder := builderOf(reference.documented, element.Function)
	tag := element.Tag
	facts := [][]string{}
	if tag != "" {
		facts = append(facts, []string{"Tag", "<" + tag + ">"})
	}
	facts = append(facts, []string{"Kind", group.Title}, []string{"Constructor", constructorOf(reference, element.Function)})
	blocks := []IsElement{
		Headline(element.Function),
		Lead(element.Description),
		DataTable([]string{"", ""}, facts...),
	}
	if example, found := elementExamples[element.Function]; found {
		blocks = append(blocks, Subheading("Example"))
		if codeOnlyElements[element.Function] {
			blocks = append(blocks, CodeExample(element.Description, example))
		} else {
			blocks = append(blocks, ElementExample(element.Description, example))
		}
	}
	probed := probeElement(element.Function, builder)
	blocks = append(blocks, attributeSection(reference, element.Function, tag, builder, probed)...)
	blocks = append(blocks,
		Subheading("Global attributes"),
		Paragraph("Every element also takes the global attributes: id, class, lang, title, hidden, tabindex, role, aria-* and data-* and the rest. Their methods are on the HtmlElement that Element returns, so call Element after the element's own methods."),
		RelatedLinks(
			RelatedLink{Title: "The global attributes and their methods", Path: "/elements/global-attributes"},
			RelatedLink{Title: "Examples of " + strings.ToLower(group.Title), Path: group.Path},
			RelatedLink{Title: "Every element", Path: "/elements/every-element"},
		),
	)
	return Content(blocks...)
}

// attributeSection lists an element's own attributes: those the standard
// gives it, then any other its methods write, then methods that wrote
// nothing when they were tried.
func attributeSection(reference elementReference, function string, tag string, builder string, probed []probedMethod) []IsElement {
	writers := map[string]probedMethod{}
	for _, method := range probed {
		for _, attribute := range method.Attributes {
			name, _, _ := strings.Cut(attribute, "=")
			writers[name] = method
		}
	}
	standard := elementAttributes[tag]
	var rows []IsElement
	covered := map[string]bool{}
	for _, attribute := range standard {
		covered[attribute] = true
		method, found := writers[attribute]
		if !found {
			rows = append(rows, attributeBlock(attribute, describeAttribute(tag, attribute), nil, "")...)
			continue
		}
		rows = append(rows, attributeBlock(attribute, describeAttribute(tag, attribute), methodFacts(reference, builder, method), function+"."+method.Name)...)
	}
	var others []string
	for attribute := range writers {
		if !covered[attribute] {
			others = append(others, attribute)
		}
	}
	sort.Strings(others)
	for _, attribute := range others {
		rows = append(rows, attributeBlock(attribute, describeOther(tag, attribute), methodFacts(reference, builder, writers[attribute]), function+"."+writers[attribute].Name)...)
	}
	blocks := []IsElement{Subheading("Attributes")}
	switch {
	case len(rows) == 0 && tag == "":
		blocks = append(blocks, Paragraph("This is not an element with a tag of its own, so it has no attributes."))
	case len(rows) == 0:
		blocks = append(blocks, Paragraph("The HTML standard gives <"+tag+"> no attributes of its own: it takes the global attributes only."))
	default:
		blocks = append(blocks, Paragraph("Every attribute the HTML standard gives <"+tag+">, what it does, the method of the builder that writes it, and a call of that method beside the HTML it renders. A method that takes a named type lists the constants it has."))
		blocks = append(blocks, rows...)
	}
	var silent, plain []string
	for _, method := range probed {
		if len(method.Attributes) > 0 {
			continue
		}
		if covered[strings.ToLower(method.Name)] {
			silent = append(silent, reference.signatureFor(builder, method.Name))
		} else {
			plain = append(plain, reference.signatureFor(builder, method.Name))
		}
	}
	if len(plain) > 0 {
		blocks = append(blocks, Subheading("Other methods"), Paragraph("These methods of the builder write no attribute."))
		for _, method := range probed {
			if len(method.Attributes) == 0 && !covered[strings.ToLower(method.Name)] {
				blocks = append(blocks, Minor(method.Name), DataTable([]string{"", ""}, []string{"Method", reference.signatureFor(builder, method.Name)}))
				blocks = append(blocks, methodExampleOf(function+"."+method.Name)...)
			}
		}
	}
	if len(silent) > 0 {
		blocks = append(blocks, Note("Known gap: called with a sample value, these methods wrote no attribute: "+strings.Join(silent, ", ")+"."))
	}
	return blocks
}

// attributeBlock shows one attribute: its name as a heading, what it does,
// the method that writes it, or how to write it while no method does,
// and a call of that method with the HTML it renders.
func attributeBlock(attribute string, description string, facts [][]string, example string) []IsElement {
	if facts == nil {
		facts = [][]string{{"Method", "None yet: AddAttribute(\"" + attribute + "\", value)"}}
	}
	blocks := []IsElement{Minor(attribute), Paragraph(description), DataTable([]string{"", ""}, facts...)}
	return append(blocks, methodExampleOf(example)...)
}

// methodExampleOf shows the example of a method, by Function.Method, or
// nothing when it has none.
func methodExampleOf(key string) []IsElement {
	example, found := methodExamples[key]
	if !found {
		return nil
	}
	return []IsElement{MethodExample(example.Source, example.Make().Element())}
}

// methodFacts are the method that writes an attribute, when it applies,
// and the values its parameter type has.
func methodFacts(reference elementReference, builder string, method probedMethod) [][]string {
	signature := reference.signatureFor(builder, method.Name)
	facts := [][]string{{"Method", signature}}
	if method.Gated != "" {
		facts = append(facts, []string{"Applies", "When Type is " + method.Gated})
	}
	if values := reference.valuesOf(parameterType(signature)); values != "" {
		facts = append(facts, []string{"Values", values})
	}
	return facts
}

// signatureFor is a builder method's signature, or its name with empty
// parentheses when the reference does not list it.
func (reference elementReference) signatureFor(builder string, method string) string {
	if signature, found := reference.signatures[builder+"."+method]; found {
		return signature
	}
	return method + "()"
}

// constructorOf is the declaration of the function that makes an element,
// without the func keyword.
func constructorOf(reference elementReference, function string) string {
	for _, group := range reference.documented.Groups {
		for _, item := range group.Items {
			if item.Kind == DeclarationFunction && item.Name == function {
				return strings.TrimPrefix(item.Declaration, "func ")
			}
		}
	}
	return function + "()"
}

// probeElement probes the builder of one element, or nothing for an
// element no builder makes on its own.
func probeElement(function string, builder string) []probedMethod {
	make, found := elementBuilders[function]
	if !found || builder == "HtmlElement" {
		return nil
	}
	return probeBuilder(make, elementPackage().typeValues(builder))
}

// describeOther says what an attribute outside the element's own does: a
// global attribute, or one the standard does not give the element.
func describeOther(tag string, attribute string) string {
	description := describeAttribute(tag, attribute)
	for _, global := range globalAttributes {
		if global == attribute {
			return description + " A global attribute, which this builder also writes."
		}
	}
	return strings.TrimSpace(description + " Not an attribute the HTML standard gives <" + tag + ">.")
}
