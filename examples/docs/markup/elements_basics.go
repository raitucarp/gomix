package markup

func firstElements() IsComponent {
	return Div(
		H3(Text("Harbour opening hours")),
		P(Text("The harbour office is open every day from 8 until 18.")),
		P(Text("Text is escaped, so the <b> in this sentence is shown, not applied.")),
	)
}

func linkAttributes() IsComponent {
	return A(Text("Read the gomix source on GitHub")).
		Href("https://github.com/raitucarp/gomix").
		Target(TargetBlank).
		Rel(Noopener).
		Element().
		Id("source-link").
		Title("Opens in a new tab").
		Lang(LangEnglish)
}

func listFromSlice() IsComponent {
	ports := []string{"Rotterdam", "Singapore", "Shanghai", "Tanjung Priok"}
	list := Ul().Element()
	for _, port := range ports {
		list.Children(Li(Text(port)))
	}
	return list
}

// elementsSharingNames lists the elements whose short name a component
// keeps, so the element's alias starts with Html.
func elementsSharingNames() *HtmlElement {
	return DataTable(
		[]string{"Element", "Its function", "The component with the short name"},
		[]string{"blockquote", "HtmlBlockquote", "Blockquote"},
		[]string{"button", "HtmlButton", "Button"},
		[]string{"code", "HtmlCode", "Code"},
		[]string{"datalist", "HtmlDataList", "DataList"},
		[]string{"dialog", "HtmlDialog", "Dialog"},
		[]string{"em", "HtmlEm", "Em"},
		[]string{"input", "HtmlInput", "Input"},
		[]string{"kbd", "HtmlKbd", "Kbd"},
		[]string{"link", "HtmlLink", "Link"},
		[]string{"mark", "HtmlMark", "Mark"},
		[]string{"menu", "HtmlMenu", "Menu"},
		[]string{"meter", "HtmlMeter", "Meter"},
		[]string{"progress", "HtmlProgress", "Progress"},
		[]string{"select", "HtmlSelect", "Select"},
		[]string{"style", "HtmlStyle", "Style (a page's styles)"},
		[]string{"table", "HtmlTable", "Table"},
	)
}
