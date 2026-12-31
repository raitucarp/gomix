package main

import (
	"testing"

	"github.com/raitucarp/gomix/examples/docs/site"
)

func TestEveryPageHasAnIcon(t *testing.T) {
	for _, page := range site.Pages() {
		if page.Icon == nil {
			t.Errorf("%s has no icon: give it one, or list it in the site's page icons", page.Path())
			continue
		}
		if page.Icon().Element() == nil {
			t.Errorf("%s draws an empty icon", page.Path())
		}
	}
}
