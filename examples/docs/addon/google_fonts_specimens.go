package addon

// loadableFont is a font of the google-fonts addon, as its loader returns
// it: a family and the address of its stylesheet.
type loadableFont interface {
	FamilyName() string
	Link() string
}

// specimen is a font shown on the Google Fonts page: how to load it and
// the style that applies it.
type specimen struct {
	font  loadableFont
	style ApplyProp
}

// specimens are a hand-picked range of families: sans, serif, display,
// script and monospace.
var specimens = []specimen{
	{UseGoogleFontInter().DisplaySwap(), GoogleFontInter()},
	{UseGoogleFontRoboto().DisplaySwap(), GoogleFontRoboto()},
	{UseGoogleFontMontserrat().DisplaySwap(), GoogleFontMontserrat()},
	{UseGoogleFontPoppins().DisplaySwap(), GoogleFontPoppins()},
	{UseGoogleFontRaleway().DisplaySwap(), GoogleFontRaleway()},
	{UseGoogleFontSpaceGrotesk().DisplaySwap(), GoogleFontSpaceGrotesk()},
	{UseGoogleFontComfortaa().DisplaySwap(), GoogleFontComfortaa()},
	{UseGoogleFontLora().DisplaySwap(), GoogleFontLora()},
	{UseGoogleFontMerriweather().DisplaySwap(), GoogleFontMerriweather()},
	{UseGoogleFontPlayfairDisplay().DisplaySwap(), GoogleFontPlayfairDisplay()},
	{UseGoogleFontEbGaramond().DisplaySwap(), GoogleFontEbGaramond()},
	{UseGoogleFontCormorantGaramond().DisplaySwap(), GoogleFontCormorantGaramond()},
	{UseGoogleFontCrimsonText().DisplaySwap(), GoogleFontCrimsonText()},
	{UseGoogleFontIbmPlexSerif().DisplaySwap(), GoogleFontIbmPlexSerif()},
	{UseGoogleFontOswald().DisplaySwap(), GoogleFontOswald()},
	{UseGoogleFontBebasNeue().DisplaySwap(), GoogleFontBebasNeue()},
	{UseGoogleFontAbrilFatface().DisplaySwap(), GoogleFontAbrilFatface()},
	{UseGoogleFontArchivoBlack().DisplaySwap(), GoogleFontArchivoBlack()},
	{UseGoogleFontRighteous().DisplaySwap(), GoogleFontRighteous()},
	{UseGoogleFontLobster().DisplaySwap(), GoogleFontLobster()},
	{UseGoogleFontPacifico().DisplaySwap(), GoogleFontPacifico()},
	{UseGoogleFontCaveat().DisplaySwap(), GoogleFontCaveat()},
	{UseGoogleFontDancingScript().DisplaySwap(), GoogleFontDancingScript()},
	{UseGoogleFontPermanentMarker().DisplaySwap(), GoogleFontPermanentMarker()},
	{UseGoogleFontShadowsIntoLight().DisplaySwap(), GoogleFontShadowsIntoLight()},
	{UseGoogleFontSpaceMono().DisplaySwap(), GoogleFontSpaceMono()},
	{UseGoogleFontJetBrainsMono().DisplaySwap(), GoogleFontJetBrainsMono()},
	{UseGoogleFontFiraCode().DisplaySwap(), GoogleFontFiraCode()},
}

// The parts of the specimen gallery.
const (
	specimenCard   = "card"
	specimenFamily = "family"
	specimenSample = "sample"
)

var specimenRecipe = NewRecipe("addon-specimens",
	RecipeBase(
		RootStyle(CssGrid(), GridCols(1), Md(GridCols(2)), Gap(4), Mb(8)),
		PartStyle(specimenCard, CssFlex(), FlexCol(), Gap(1), Px(4), Py(3), RoundedMd(), Border(), BorderColor(TokenBorder)),
		PartStyle(specimenFamily, TextXs(), TextColor(TokenFgMuted)),
	),
)

// specimenSentence uses every letter of the alphabet.
const specimenSentence = "Sphinx of black quartz, judge my vow."

// specimenGallery loads each specimen's family with a link element on
// this page alone, and shows a sentence in it.
func specimenGallery() *HtmlElement {
	gallery := specimenRecipe.Part(Div().Element(), RootPart)
	for _, each := range specimens {
		sample := P(Text(specimenSentence)).Element().Style(each.style, TextXl())
		specimenRecipe.Part(sample, specimenSample)
		gallery.Children(specimenRecipe.Part(Div(
			HtmlLink().Rel(RelStylesheet).Href(each.font.Link()),
			specimenRecipe.Part(Span(Text(each.font.FamilyName())).Element(), specimenFamily),
			sample,
		).Element(), specimenCard))
	}
	return gallery
}
