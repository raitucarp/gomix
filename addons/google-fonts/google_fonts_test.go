package googlefonts

import (
	"net/url"
	"testing"

	"github.com/raitucarp/gomix/styles"
)

func TestFontFamilyIsQuoted(t *testing.T) {
	cases := map[string]styles.ApplyProp{
		`"Inter"`:     FontInter(),
		`"Open Sans"`: FontOpenSans(),
		`"M PLUS 1p"`: FontMPlus1P(),
	}
	for want, style := range cases {
		properties := *style(&styles.Style{}).(*styles.Properties)
		if got := properties["font-family"]; got != want {
			t.Errorf("font-family = %v, want %s", got, want)
		}
	}
}

func TestQuotedFamilyEscapes(t *testing.T) {
	if got, want := quotedFamily(`A "B" \ C`), `"A \"B\" \\ C"`; got != want {
		t.Errorf("quotedFamily = %s, want %s", got, want)
	}
}

func TestLinkFamily(t *testing.T) {
	cases := []struct {
		font *googleFont
		want string
	}{
		{UseGoogleFontOpenSans(), "Open Sans"},
		{UseGoogleFontMPlus1P(), "M PLUS 1p"},
		{UseGoogleFontLora().Bold(), "Lora:bold"},
		{UseGoogleFontLora().Italic(), "Lora:italic"},
		{UseGoogleFontLora().BoldItalic(), "Lora:bolditalic"},
		{UseGoogleFontLora().Weight(300), "Lora:300"},
		{UseGoogleFontLora().Weight(300).Italic(), "Lora:300italic"},
		{UseGoogleFontLora().Weight(300).Bold(), "Lora:300"},
		{UseGoogleFontLora().Weights(400, 600, 700), "Lora:400,600,700"},
		{UseGoogleFontLora().Weights(400, 700).Italic(), "Lora:400italic,700italic"},
		{UseGoogleFontLora().Weight(300).Weights(500), "Lora:500"},
	}
	for _, test := range cases {
		link, err := url.Parse(test.font.Link())
		if err != nil {
			t.Fatal(err)
		}
		if got := link.Query().Get("family"); got != test.want {
			t.Errorf("family = %q, want %q (%s)", got, test.want, test.font.Link())
		}
	}
}

func TestLinkOptions(t *testing.T) {
	font := UseGoogleFontInter().DisplayFallback().Subset("latin", "cyrillic").Text("Hi")
	want := "https://fonts.googleapis.com/css?display=fallback&family=Inter&subset=latin%2Ccyrillic&text=Hi"
	if got := font.Link(); got != want {
		t.Errorf("Link = %s, want %s", got, want)
	}
	for display, want := range map[*googleFont]FontDisplay{
		UseGoogleFontInter().DisplayAuto():     DisplayAuto,
		UseGoogleFontInter().DisplayBlock():    DisplayBlock,
		UseGoogleFontInter().DisplaySwap():     DisplaySwap,
		UseGoogleFontInter().DisplayOptional(): DisplayOptional,
	} {
		if display.display != want {
			t.Errorf("display = %s, want %s", display.display, want)
		}
	}
}
