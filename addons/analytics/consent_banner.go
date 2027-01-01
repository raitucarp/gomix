package analytics

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/element"
)

// bannerTitleIdentifier is the id of the banner's title, which names the
// banner's region. A page holds one banner.
const bannerTitleIdentifier = "gomix-analytics-consent-title"

// ConsentBannerComponent asks the visitor whether the providers that wait
// for consent may load, made with ConsentBanner.
type ConsentBannerComponent struct {
	title     components.IsComponent
	message   components.IsComponent
	allow     components.IsComponent
	refuse    components.IsComponent
	placement BannerPlacement
	built     *element.HtmlElement
}

// ConsentBanner asks the visitor whether the providers that wait for
// consent may load: a title, a message that says what is measured and
// why, with a link to the privacy policy, and the two answers, given
// with Answers.
//
//	ConsentBanner(
//		Text("Count this visit?"),
//		Text("We count visits to learn which pages help. Nothing is shared."),
//	).Answers(Text("Allow"), Text("Refuse"))
//
// The server writes the banner hidden; the page shows it only while the
// visitor has not answered and a provider waits for consent. It is a
// region at the foot of the window, not a dialog, so the page stays
// readable and usable while it shows. The two answers are buttons of the
// same look, so refusing is as easy as allowing. The answer is kept for
// ConsentLifetime days; a button marked OpensConsentBanner asks again.
//
// Put the banner once in the layout, so every page holds it.
func ConsentBanner(title components.IsComponent, message components.IsComponent) *ConsentBannerComponent {
	return &ConsentBannerComponent{title: title, message: message, placement: PlacementFixed}
}

// Answers sets the labels of the two buttons: allow lets the providers
// load, refuse keeps them from loading. Both are needed: a banner
// without them has no way to answer.
func (banner *ConsentBannerComponent) Answers(allow components.IsComponent, refuse components.IsComponent) *ConsentBannerComponent {
	banner.allow = allow
	banner.refuse = refuse
	return banner
}

// Placement sets where the banner shows: PlacementFixed, the default, at the
// foot of the window, or PlacementInline, where it stands in the page.
func (banner *ConsentBannerComponent) Placement(placement BannerPlacement) *ConsentBannerComponent {
	banner.placement = placement
	return banner
}

// Element builds the banner once.
func (banner *ConsentBannerComponent) Element() *element.HtmlElement {
	if banner.built != nil {
		return banner.built
	}
	title := element.H2(banner.title.Element()).Element()
	title.Id(bannerTitleIdentifier)
	bannerRecipe.Part(title, partTitle)
	message := element.Div(banner.message.Element()).Element()
	bannerRecipe.Part(message, partMessage)
	actions := element.Div().Element()
	bannerRecipe.Part(actions, partActions)
	for _, answer := range []struct {
		label   components.IsComponent
		consent Consent
	}{{banner.allow, ConsentGranted}, {banner.refuse, ConsentDenied}} {
		if answer.label != nil {
			actions.Children(banner.answer(answer.label, answer.consent))
		}
	}
	root := element.Section(title, message, actions).Element()
	bannerRecipe.Part(root, partRoot)
	bannerRecipe.Set(root, keyPlacement, string(banner.placement))
	root.AriaLabelledBy(element.ElementIdentifier(bannerTitleIdentifier))
	root.AddAttributeBool(bannerAttribute)
	root.Hidden()
	banner.built = root
	return root
}

// answer is the button that gives one answer, labelled label.
func (banner *ConsentBannerComponent) answer(label components.IsComponent, consent Consent) *element.HtmlElement {
	answer := button.Root(label).Variant(button.Outline).Element()
	answer.AddAttribute(answerAttribute, string(consent))
	return answer
}

// Render writes the banner.
func (banner *ConsentBannerComponent) Render() string {
	return components.Render(banner)
}
