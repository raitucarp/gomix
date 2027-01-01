package formatbyte

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestScalesToTheLargestUnitReached(t *testing.T) {
	cases := []struct {
		size *RootComponent
		want string
	}{
		{Root(500), "500 byte"},
		{Root(1450), "1.45 kB"},
		{Root(1_450_000), "1.45 MB"},
		{Root(999_999), "1 MB"},
		{Root(3_200_000_000_000), "3.2 TB"},
		{Root(1_450_000).UnitSystem(UnitSystemBinary), "1.38 MiB"},
		{Root(1024).UnitSystem(UnitSystemBinary).UnitDisplay(UnitDisplayLong), "1 kibibyte"},
		{Root(1536).UnitSystem(UnitSystemBinary).UnitDisplay(UnitDisplayNarrow), "1.5KiB"},
		{Root(512).UnitSystem(UnitSystemBinary), "512 byte"},
		{Root(1_450_000).Unit(UnitBit), "1.45 Mb"},
		{Root(1_450_000).UnitDisplay(UnitDisplayLong), "1.45 megabytes"},
		{Root(1_450_000).UnitDisplay(UnitDisplayNarrow), "1.45MB"},
		{Root(1_234_567).MaximumFractionDigits(0), "1 MB"},
		{Root(1500).Locale(German), "1,5 kB"},
		{Root(1500).Locale(French), "1,5 ko"},
	}
	for _, test := range cases {
		if got := test.size.String(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

func TestRendersADataElementWithTheExactCount(t *testing.T) {
	html := Root(1_450_000).Element().Render()
	for _, want := range []string{"<data", `value="1450000"`, `class="gomix-format-byte"`, ">1.45 MB</data>"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestRefreshSendsTheScaledSizeToTheBrowser(t *testing.T) {
	html := Root(1536).UnitSystem(UnitSystemBinary).Refresh().Element().Render()
	for _, want := range []string{`x-data="gomixFormatByte(`, `&#34;value&#34;:1.5`, `&#34;label&#34;:&#34;KiB&#34;`, `&#34;locale&#34;:&#34;en-US&#34;`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	decimal := Root(1500).ReaderLocale().Element().Render()
	if !strings.Contains(decimal, `&#34;unit&#34;:&#34;kilobyte&#34;`) || strings.Contains(decimal, "locale") {
		t.Errorf("expected an Intl unit and no locale:\n%s", decimal)
	}
}

func TestShortcutsSetTheSameOptions(t *testing.T) {
	long := Root(2048).Unit(UnitBit).UnitSystem(UnitSystemBinary).UnitDisplay(UnitDisplayLong).Locale(German).Element().Render()
	short := Root(2048).UnitBit().UnitSystemBinary().UnitDisplayLong().LocaleGerman().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, formatByteData); err != nil {
		t.Error(err)
	}
}
