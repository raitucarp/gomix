package element

import (
	"strings"
	"testing"
)

func TestAriaMethodsWriteTheirAttributes(t *testing.T) {
	for _, test := range []struct {
		element *HtmlElement
		want    string
	}{
		{Div().Element().AriaHidden(true), `aria-hidden="true"`},
		{Div().Element().AriaExpanded(false), `aria-expanded="false"`},
		{Div().Element().AriaCheckedMixed(), `aria-checked="mixed"`},
		{Div().Element().AriaInvalidSpelling(), `aria-invalid="spelling"`},
		{Div().Element().AriaLivePolite(), `aria-live="polite"`},
		{Div().Element().AriaCurrentPage(), `aria-current="page"`},
		{Div().Element().AriaCurrentItem(), `aria-current="true"`},
		{Div().Element().AriaHasPopupListBox(), `aria-haspopup="listbox"`},
		{Div().Element().AriaLevel(2), `aria-level="2"`},
		{Div().Element().AriaValueNow(0.5), `aria-valuenow="0.5"`},
		{Div().Element().AriaLabel("Close"), `aria-label="Close"`},
		{Div().Element().AriaKeyShortcuts("Control+K", "Meta+K"), `aria-keyshortcuts="Control+K Meta+K"`},
		{Div().Element().AriaControls("menu", "menu-button"), `aria-controls="menu menu-button"`},
		{Div().Element().AriaActiveDescendant("option-3"), `aria-activedescendant="option-3"`},
		{Div().Element().AriaRelevantAdditions().AriaRelevantText().AriaRelevantAdditions(), `aria-relevant="additions text"`},
		{Div().Element().RoleDialog(), `role="dialog"`},
		{Div().Element().RoleImage(), `role="img"`},
	} {
		if got := test.element.Render(); !strings.Contains(got, test.want) {
			t.Errorf("%s lacks %s", got, test.want)
		}
	}
}

func TestListedAttributesChain(t *testing.T) {
	for _, test := range []struct {
		element interface{ Render() string }
		want    string
	}{
		{Iframe().AllowCamera().AllowMicrophone(), `allow="camera; microphone"`},
		{Svg().PreserveAspectRatioXMinYMax().AspectRatioFitSlice(), `preserveAspectRatio="xMinYMax slice"`},
		{Svg().AspectRatioFitSlice().PreserveAspectRatioNone(), `preserveAspectRatio="none slice"`},
		{Svg().AspectRatioFitMeet(), `preserveAspectRatio="xMidYMid meet"`},
		{Meta().CharSetUTF8(), `charset="utf-8"`},
		{Link().TypeWOFF2(), `type="font/woff2"`},
		{Button().FormMethodPost(), `formmethod="post"`},
	} {
		if got := test.element.Render(); !strings.Contains(got, test.want) {
			t.Errorf("%s lacks %s", got, test.want)
		}
	}
}
