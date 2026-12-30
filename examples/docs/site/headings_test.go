package site

import "testing"

// A heading in a tab panel, such as an example's, is not the page's.
func TestHeadingsLeaveOutTabPanels(t *testing.T) {
	panel := Div(H2(Text("In the example"))).Element()
	panel.AddAttribute("role", "tabpanel")
	article := Div(H2(Text("Install")), panel, H3(Text("Usage"))).Element()
	found := headingsOf(article)
	if len(found) != 2 || found[0].text != "Install" || found[1].text != "Usage" {
		t.Errorf("headings: %+v", found)
	}
}
