package element

import "testing"

func TestAriaStateMethodsWriteTheirExactValues(t *testing.T) {
	for _, test := range []struct {
		name    string
		element *HtmlElement
		want    string
	}{
		{"atomic", Div().Element().AriaAtomic(), `<div aria-atomic="true"></div>`},
		{"not atomic", Div().Element().AriaNotAtomic(), `<div aria-atomic="false"></div>`},
		{"busy", Div().Element().AriaBusy(), `<div aria-busy="true"></div>`},
		{"not busy", Div().Element().AriaNotBusy(), `<div aria-busy="false"></div>`},
		{"disabled", Div().Element().AriaDisabled(), `<div aria-disabled="true"></div>`},
		{"not disabled", Div().Element().AriaNotDisabled(), `<div aria-disabled="false"></div>`},
		{"modal", Div().Element().AriaModal(), `<div aria-modal="true"></div>`},
		{"not modal", Div().Element().AriaNotModal(), `<div aria-modal="false"></div>`},
		{"multiline", Div().Element().AriaMultiline(), `<div aria-multiline="true"></div>`},
		{"not multiline", Div().Element().AriaNotMultiline(), `<div aria-multiline="false"></div>`},
		{"multiselectable", Div().Element().AriaMultiselectable(), `<div aria-multiselectable="true"></div>`},
		{"not multiselectable", Div().Element().AriaNotMultiselectable(), `<div aria-multiselectable="false"></div>`},
		{"read only", Div().Element().AriaReadOnly(), `<div aria-readonly="true"></div>`},
		{"not read only", Div().Element().AriaNotReadOnly(), `<div aria-readonly="false"></div>`},
		{"required", Div().Element().AriaRequired(), `<div aria-required="true"></div>`},
		{"not required", Div().Element().AriaNotRequired(), `<div aria-required="false"></div>`},

		{"checked", Div().Element().AriaChecked(), `<div aria-checked="true"></div>`},
		{"not checked", Div().Element().AriaNotChecked(), `<div aria-checked="false"></div>`},
		{"checked mixed", Div().Element().AriaCheckedMixed(), `<div aria-checked="mixed"></div>`},
		{"checked undefined", Div().Element().AriaChecked().AriaCheckedUndefined(), `<div></div>`},
		{"pressed", Div().Element().AriaPressed(), `<div aria-pressed="true"></div>`},
		{"not pressed", Div().Element().AriaNotPressed(), `<div aria-pressed="false"></div>`},
		{"pressed mixed", Div().Element().AriaPressedMixed(), `<div aria-pressed="mixed"></div>`},
		{"pressed undefined", Div().Element().AriaNotPressed().AriaPressedUndefined(), `<div></div>`},

		{"expanded", Div().Element().AriaExpanded(), `<div aria-expanded="true"></div>`},
		{"not expanded", Div().Element().AriaNotExpanded(), `<div aria-expanded="false"></div>`},
		{"expanded undefined", Div().Element().AriaNotExpanded().AriaExpandedUndefined(), `<div></div>`},
		{"selected", Div().Element().AriaSelected(), `<div aria-selected="true"></div>`},
		{"not selected", Div().Element().AriaNotSelected(), `<div aria-selected="false"></div>`},
		{"selected undefined", Div().Element().AriaSelected().AriaSelectedUndefined(), `<div></div>`},
		{"hidden", Div().Element().AriaHidden(), `<div aria-hidden="true"></div>`},
		{"not hidden", Div().Element().AriaNotHidden(), `<div aria-hidden="false"></div>`},
		{"hidden undefined", Div().Element().AriaHidden().AriaHiddenUndefined(), `<div></div>`},

		{"invalid", Div().Element().AriaInvalid(), `<div aria-invalid="true"></div>`},
		{"not invalid", Div().Element().AriaNotInvalid(), `<div aria-invalid="false"></div>`},
		{"invalid grammar", Div().Element().AriaInvalidGrammar(), `<div aria-invalid="grammar"></div>`},
		{"invalid spelling", Div().Element().AriaInvalidSpelling(), `<div aria-invalid="spelling"></div>`},

		{"the last state wins", Div().Element().AriaExpanded().AriaNotExpanded(), `<div aria-expanded="false"></div>`},
		{"undefined on an element without it", Div().Element().AriaHiddenUndefined(), `<div></div>`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.element.Render(); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}
