package steps

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func checkout() *RootComponent {
	return Root(
		List(
			Item(Title(Text("Contact")), Description(Text("Email"))),
			Item(Title(Text("Shipping"))),
			Item(Title(Text("Payment"))),
		),
		Content(0, Text("Your email.")),
		Content(1, Text("Your address.")),
		Content(2, Text("Your card.")),
		CompletedContent(Text("Order placed.")),
		Div(PrevTrigger(Text("Back")), NextTrigger(Text("Next"))),
	)
}

func TestNumbersTheStepsAndJoinsThem(t *testing.T) {
	html := checkout().Element().Render()
	for _, want := range []string{"<ol", `data-index="2"`, ">3</span>", `data-glyph="check"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if got := strings.Count(html, `class="gomix-steps__separator"`); got != 2 {
		t.Errorf("%d separators, want 2:\n%s", got, html)
	}
}

func TestDefaultStepMarksEachStep(t *testing.T) {
	steps := checkout().DefaultStep(1)
	items := steps.list.items
	for index, want := range []string{"data-complete", "data-current", "data-incomplete"} {
		if !hasAttribute(items[index].element, want) || !hasAttribute(items[index].indicator, want) {
			t.Errorf("step %d lacks %s:\n%s", index, want, items[index].element.Render())
		}
	}
	if items[1].trigger.GetAttribute("aria-current") != "step" || hasAttribute(items[0].trigger, "aria-current") {
		t.Errorf("aria-current not on the current step only:\n%s", steps.Element().Render())
	}
	html := steps.Element().Render()
	if !strings.Contains(html, `data-index="0" x-bind="content" hidden=""`) || strings.Contains(html, `data-index="1" x-bind="content" hidden=""`) {
		t.Errorf("only the second panel must show:\n%s", html)
	}
}

func TestEndsDisableTheTriggers(t *testing.T) {
	first := checkout().Element().Render()
	if !regexp.MustCompile(`gomix-steps__prev-trigger"[^>]*disabled`).MatchString(first) {
		t.Errorf("back not disabled on the first step:\n%s", first)
	}
	done := checkout().DefaultStep(3).Element().Render()
	if !regexp.MustCompile(`gomix-steps__next-trigger"[^>]*disabled`).MatchString(done) {
		t.Errorf("next not disabled once complete:\n%s", done)
	}
	if strings.Contains(done, `x-bind="completedContent" hidden`) {
		t.Errorf("completed content hidden once complete:\n%s", done)
	}
}

func TestBehaviourAttributes(t *testing.T) {
	html := checkout().DefaultStep(2).Clickable().Element().Render()
	for _, want := range []string{
		`x-data="gomixSteps({&#34;step&#34;:2,&#34;count&#34;:3})"`, `x-modelable="step"`,
		`x-bind="stepState"`, `x-bind="trigger"`, `x-bind="content"`, `x-bind="completedContent"`,
		`x-bind="previous"`, `x-bind="next"`, `<button class="gomix-steps__trigger"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := checkout().Variant(Subtle).Size(SizeLg).Palette(PaletteGreen).Element().Render()
	short := checkout().VariantSubtle().SizeLarge().PaletteGreen().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="subtle"`, `data-size="lg"`, `data-palette="green"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
	if html := checkout().Vertical().Element().Render(); !strings.Contains(html, `data-orientation="vertical"`) {
		t.Errorf("vertical not set:\n%s", html)
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixSteps.js")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`\bfunction gomixSteps\(`).Match(content) || !strings.Contains(string(content), `Alpine.data("gomixSteps", gomixSteps)`) {
		t.Error("gomixSteps.js does not define and register gomixSteps")
	}
	for _, binding := range []ComponentBinding{stateBinding, triggerBinding, contentBinding, completedContentBinding, previousBinding, nextBinding} {
		if !regexp.MustCompile(`(?m)^\s+` + string(binding) + `: \{`).Match(content) {
			t.Errorf("gomixSteps.js lacks the %s binding", binding)
		}
	}
	bundle, err := Script()
	if err != nil || !strings.Contains(bundle, "gomixSteps") {
		t.Errorf("bundle lacks gomixSteps: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(ThemeDefault) {
		if regexp.MustCompile(`[:;{]\s*;|:\s*}`).MatchString(rule) || strings.Contains(rule, "pxpx") {
			t.Errorf("empty or broken declaration in %q", rule)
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
	all := strings.Join(recipe.CSS(ThemeDefault), "\n")
	for _, want := range []string{"--gomix-steps-size:calc(var(--spacing) * 10)", "[data-complete]", "calc(var(--gomix-steps-size) / 2 - 1px)"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func hasAttribute(element *HtmlElement, key string) bool {
	for _, attribute := range element.GetNode().Attr {
		if attribute.Key == key {
			return true
		}
	}
	return false
}
