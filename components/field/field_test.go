package field

import (
	"io"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/validation"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// email is a field around a plain input element.
func email() *RootComponent {
	control := element.Input().Element()
	control.AddAttribute("type", "email")
	control.AddAttribute("name", "email")
	return Root(
		Label(element.Text("Email")),
		control,
		HelperText(element.Text("We never share it.")),
		ErrorText(ErrorIcon(), element.Text("Enter a valid email address.")),
	)
}

func TestLabelPointsAtTheControl(t *testing.T) {
	html := email().Id("email").Element().Render()
	for _, want := range []string{`for="email"`, `id="email"`, `aria-describedby="email-helper"`, `id="email-helper"`, `id="email-error"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestGeneratedIdentifierIsStable(t *testing.T) {
	first := email().Element().Render()
	if first != email().Element().Render() {
		t.Error("the generated ids change between renders")
	}
	if !strings.Contains(first, `id="gomix-field-`) {
		t.Errorf("control has no generated id:\n%s", first)
	}
}

func TestControlKeepsItsOwnIdentifier(t *testing.T) {
	control := element.Input().Element()
	control.AddAttribute("id", "work-email")
	html := Root(Label(element.Text("Work email")), control).Element().Render()
	if !strings.Contains(html, `for="work-email"`) {
		t.Errorf("label does not point at the control's own id:\n%s", html)
	}
}

func TestErrorTextShowsOnlyWhileInvalid(t *testing.T) {
	valid := email().Id("email").Element().Render()
	if !strings.Contains(valid, `id="email-error" hidden`) && !strings.Contains(valid, `hidden="" id="email-error"`) {
		if strings.Count(valid, "hidden") < 2 {
			t.Errorf("error text visible while valid:\n%s", valid)
		}
	}
	invalid := email().Id("email").Invalid().Element().Render()
	for _, want := range []string{`aria-invalid="true"`, `aria-describedby="email-helper email-error"`, "data-invalid"} {
		if !strings.Contains(invalid, want) {
			t.Errorf("invalid field lacks %s:\n%s", want, invalid)
		}
	}
	if strings.Contains(invalid, `id="email-error" hidden`) {
		t.Errorf("error text hidden while invalid:\n%s", invalid)
	}
}

func TestStatePassesToANativeControl(t *testing.T) {
	html := email().Required().Disabled().ReadOnly().Element().Render()
	control := html[strings.Index(html, "<input"):]
	control = control[:strings.Index(control, ">")]
	for _, want := range []string{"required", "disabled", "readonly", "data-disabled", "data-readonly"} {
		if !strings.Contains(control, want) {
			t.Errorf("control lacks %s: %s", want, control)
		}
	}
	if strings.Count(html, `hidden=""`) != 1 {
		t.Errorf("required indicator still hidden, or error text shown:\n%s", html)
	}
}

func TestStatePassesToAWidgetRole(t *testing.T) {
	slider := element.Div().Element()
	slider.RoleSlider()
	html := Root(Label(element.Text("Volume")), slider, HelperText(element.Text("0 to 10"))).Id("volume").Required().Disabled().ReadOnly().Invalid().Element().Render()
	for _, want := range []string{
		`aria-labelledby="volume-label"`, `id="volume-label"`, `aria-required="true"`,
		`aria-disabled="true"`, `aria-readonly="true"`, `aria-invalid="true"`, `aria-describedby="volume-helper"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `for="volume"`) {
		t.Errorf("label points with for at an element that is not labelable:\n%s", html)
	}
}

func TestCheckableControlGetsTheReadOnlyGuard(t *testing.T) {
	box := element.Input().Element()
	box.AddAttribute("type", "checkbox")
	html := Root(Label(element.Text("Subscribed")), box).ReadOnly().Element().Render()
	if !strings.Contains(html, `aria-readonly="true"`) || strings.Contains(html, "readonly=") && !strings.Contains(html, "data-readonly") {
		t.Errorf("checkbox lacks the read-only guard:\n%s", html)
	}
}

func TestFindControlSkipsHiddenInputs(t *testing.T) {
	hidden := element.Input().Element()
	hidden.AddAttribute("type", "hidden")
	visible := element.Input().Element()
	html := Root(Label(element.Text("Name")), element.Div(hidden, visible).Element()).Id("name").Element().Render()
	if !strings.Contains(html, `<input type="hidden"/>`) {
		t.Errorf("hidden input was taken as the control:\n%s", html)
	}
}

func TestGroupControlPassesStateToItsRadios(t *testing.T) {
	group := element.Div().Element()
	group.RoleRadioGroup()
	for _, value := range []string{"door", "hand"} {
		radio := element.Input().Element()
		radio.AddAttribute("type", "radio")
		radio.AddAttribute("value", value)
		group.Children(radio)
	}
	html := Root(Label(element.Text("Delivery")), group).Required().Disabled().ReadOnly().Element().Render()
	radios := strings.Split(html, "<input")[1:]
	if len(radios) != 2 {
		t.Fatalf("expected two radios:\n%s", html)
	}
	for _, radio := range radios {
		radio = radio[:strings.Index(radio, ">")]
		for _, want := range []string{" required", " disabled", " " + behavior.CheckableReadOnlyAttribute} {
			if !strings.Contains(radio, want) {
				t.Errorf("radio lacks %s: %s", want, radio)
			}
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := email().Orientation(ui.OrientationHorizontal).Element().Render()
	short := email().OrientationHorizontal().Element().Render()
	if long != short || !strings.Contains(short, `data-orientation="horizontal"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{".gomix-field__label", ".gomix-field__error-text", `[data-orientation="horizontal"]`, "display:none"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// recipeCSS returns the recipe's CSS after checking that every rule parses
// and that no declaration is empty or carries a formatting error.
func recipeCSS(t *testing.T) string {
	t.Helper()
	rules := recipe.CSS(theme.Default)
	for _, rule := range rules {
		parser := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := parser.Next()
			if grammar == css.ErrorGrammar {
				if err := parser.Err(); err != io.EOF {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar != css.DeclarationGrammar && grammar != css.CustomPropertyGrammar {
				continue
			}
			text := ""
			for _, token := range parser.Values() {
				text += string(token.Data)
			}
			if strings.TrimSpace(text) == "" || strings.Contains(text, "%!") || strings.Contains(text, "pxpx") || strings.Contains(text, "<nil>") {
				t.Errorf("bad declaration %s: %q in %q", data, text, rule)
			}
		}
	}
	return strings.Join(rules, "\n")
}

func TestValidationErrorsDrawTheFieldsFailure(t *testing.T) {
	failures := validation.Errors{{Field: "email", Rule: validation.RuleEmail, Message: validation.Messages.Email()}}
	control := element.Input().Element()
	control.AddAttribute("name", "email")
	html := Root(Label(element.Text("Email")), control).Id("email").ValidationErrors(failures).Element().Render()
	for _, want := range []string{`aria-invalid="true"`, `id="email-error"`, "Enter a valid email address.", "data-gomix-phrase"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `id="email-error" hidden`) {
		t.Errorf("the error text is hidden:\n%s", html)
	}

	own := email().ValidationErrors(failures).Element().Render()
	if strings.Count(own, "Enter a valid email address.") != 1 || strings.Contains(own, "data-gomix-phrase") {
		t.Errorf("the field's own error text gave way:\n%s", own)
	}

	other := validation.Errors{{Field: "name", Rule: validation.RuleRequired, Message: validation.Messages.Required()}}
	if html := email().ValidationErrors(other).Element().Render(); strings.Contains(html, `aria-invalid`) {
		t.Errorf("another field's failure marked this one:\n%s", html)
	}
}
