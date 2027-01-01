package element

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

func TestSourceSetWritesItsCandidates(t *testing.T) {
	widths := Sources().Width("/ferry-640.jpg", 640).Width("/ferry-1280.jpg", 1280)
	if got, want := widths.String(), "/ferry-640.jpg 640w, /ferry-1280.jpg 1280w"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	densities := Sources().Density("/logo.png", 1).Density("/logo@2x.png", 2).Density("/logo@1.5x.png", 1.5)
	if got, want := densities.String(), "/logo.png 1x, /logo@2x.png 2x, /logo@1.5x.png 1.5x"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	small := Sources().Width("/a.jpg", 320)
	_ = small.Width("/b.jpg", 640)
	if small.String() != "/a.jpg 320w" {
		t.Errorf("chaining changed the set it started from: %q", small.String())
	}
}

func TestSourceSizesWriteConditionsInOrder(t *testing.T) {
	sizes := Sizes().
		When(Media().MinimumWidth(value.Rem(64)), value.Rem(40)).
		When(Media().MinimumWidth(value.Rem(48)), value.ViewportWidth(50)).
		Otherwise(value.ViewportWidth(100))
	if got, want := sizes.String(), "(width >= 64rem) 40rem, (width >= 48rem) 50vw, 100vw"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := Sizes().Automatic().Otherwise(value.ViewportWidth(100)).String(), "auto, 100vw"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if Sizes().String() != "" {
		t.Errorf("empty sizes wrote %q", Sizes().String())
	}
}

func TestImageSourcesAttributesTakeTheBuilders(t *testing.T) {
	candidates := Sources().Width("/a.jpg", 320)
	sizes := Sizes().Otherwise(value.ViewportWidth(100))
	for _, rendered := range []string{
		Img().SrcSet(candidates).Sizes(sizes).Render(),
		Source().SrcSet(candidates).Sizes(sizes).Render(),
	} {
		if !strings.Contains(rendered, `srcset="/a.jpg 320w"`) || !strings.Contains(rendered, `sizes="100vw"`) {
			t.Errorf("sources missing in %s", rendered)
		}
	}
	preload := Link().ImageSrcSet(candidates).ImageSizes(sizes).Render()
	if !strings.Contains(preload, `imagesrcset="/a.jpg 320w"`) || !strings.Contains(preload, `imagesizes="100vw"`) {
		t.Errorf("preload sources missing in %s", preload)
	}
}
