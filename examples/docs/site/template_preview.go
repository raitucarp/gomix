package site

// The attributes the template preview script reads.
const (
	// templatePreviewAttribute marks a preview: its frame and the buttons
	// that size it.
	templatePreviewAttribute = "data-template-preview"
	// templateWidthAttribute holds, on a button, the width it gives the
	// frame: a length, or "" for the whole width.
	templateWidthAttribute = "data-template-width"
)

// TemplatePage is a template's page: what it is for, the page itself live
// in a frame the reader can resize, and its code.
type TemplatePage struct {
	Slug    string
	Order   int
	Title   string
	Summary string
	// Render builds the template: a whole page.
	Render func() IsComponent
	// Notes say what the template is made of and how to adapt it.
	Notes []string
}

func (template TemplatePage) documentationPage() DocumentationPage {
	return DocumentationPage{
		Section: Templates,
		Order:   template.Order,
		Slug:    template.Slug,
		Title:   template.Title,
		Summary: template.Summary,
		Content: template.render,
	}
}

// previewPath is where the template is served alone, for its frame.
func (template TemplatePage) previewPath() LocationPath {
	return Templates.Path + LocationPath(template.Slug) + "/preview/"
}

// RegisterTemplate adds a template's page to the site and serves the
// template alone at its preview path, for its frame. The preview stays
// out of search results: the template's page is the one to find. Each
// template file calls it from init.
func RegisterTemplate(template TemplatePage) {
	registered = append(registered, withIcon(withSourceFile(template.documentationPage(), 2)))
	render := template.Render
	RegisterWebParameters(PageAt(template.previewPath(),
		PageTitle(template.Title+" template"),
		PageComponent(func(*Page) IsComponent { return render() }),
		PageNoIndex(),
	))
}

func (template TemplatePage) render() IsComponent {
	blocks := []IsElement{
		Headline(template.Title),
		Lead(template.Summary),
		templatePreview(template),
		Subheading(SiteMessages.Code()),
		Paragraph("The whole page is one function made of components, with no element or utility class of its own. Copy it, rename it and change the words."),
		CodeListing(sourceOf(template.Render)),
	}
	if len(template.Notes) > 0 {
		blocks = append(blocks, Subheading(SiteMessages.Notes()), Bullets(template.Notes...))
	}
	return Content(blocks...)
}

// templatePreview shows the template in a frame, with buttons that give
// the frame a phone's, a tablet's or the whole width.
func templatePreview(template TemplatePage) *HtmlElement {
	var buttons []IsComponent
	for _, size := range []struct {
		label LanguagePhrase
		icon  IsComponent
		width string
	}{
		{SiteMessages.Phone(), LuSmartphone(), "390px"},
		{SiteMessages.Tablet(), LuTablet(), "820px"},
		{SiteMessages.Desktop(), LuMonitor(), ""},
	} {
		button := Button(Icon(size.icon), Translation(size.label)).VariantOutline().SizeSm()
		button.Element().AddAttribute(templateWidthAttribute, size.width)
		if size.width == "" {
			button.Element().Aria("pressed", "true")
		} else {
			button.Element().Aria("pressed", "false")
		}
		buttons = append(buttons, button)
	}
	sizes := Group(buttons...).Attached().LabelTranslation(SiteMessages.FrameWidth())
	frame := Iframe().Element()
	frame.AddAttribute("src", string(template.previewPath()))
	frame.AddAttribute("title", template.Title+" template")
	frame.AddAttribute("loading", "lazy")
	frame.Style(templateFrameStyle...)
	preview := Div(
		Div(
			sizes,
			Button(Icon(LuExternalLink()), Translation(SiteMessages.OpenAlone())).AsLink(string(template.previewPath())).VariantGhost().SizeSm(),
		).Element().Style(templateToolbarStyle...),
		Div(frame).Element().Style(templateStageStyle...),
	).Element().Style(templatePreviewStyle...)
	preview.AddAttributeBool(templatePreviewAttribute)
	return preview
}

var (
	templatePreviewStyle = []ApplyProp{Mb(10)}
	templateToolbarStyle = []ApplyProp{CssFlex(), FlexWrap(), ItemsCenter(), JustifyBetween(), Gap(3), Mb(3)}
	templateStageStyle   = []ApplyProp{
		CssFlex(), JustifyCenter(), CssP(3), Border(), BorderColor(TokenEdgeFaint), RoundedXl(), BgColor(TokenSurfaceSoft), OverflowXAuto(), OverflowYHidden(),
	}
	templateFrameStyle = []ApplyProp{
		WFull(), H(180), Border(), BorderColor(TokenEdgeFaint), RoundedLg(), BgColor(TokenSurface),
	}
)
