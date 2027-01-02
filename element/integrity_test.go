package element

import (
	"strings"
	"testing"
)

// The hashes of "alert('Hello, world.');", as the Subresource Integrity
// specification gives them.
func TestIntegrityHashesMatchTheSpecification(t *testing.T) {
	content := []byte("alert('Hello, world.');")
	cases := map[IntegrityHash]string{
		SHA256Integrity(content): "sha256-qznLcsROx4GACP2dm0UCKCzCG+HiZ1guq6ZZDob/Tng=",
		SHA384Integrity(content): "sha384-H8BRh8j48O9oYatfu5AZzq6A9RINhZO5H16dQZngK7T62em8MUt1FLm52t+eX6xO",
		SHA512Integrity(content): "sha512-Q2bFTOhEALkN8hOms2FKTDLy7eugP2zFZ1T8LCvX42Fp3WoNr3bjZSAHeOsHrbV1Fu9/A0EzCinRE7Af1ofPrw==",
	}
	for got, want := range cases {
		if string(got) != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
	rendered := Script().Integrity(SHA256Integrity(content), "sha384-published").Render()
	if !strings.Contains(rendered, `integrity="sha256-qznLcsROx4GACP2dm0UCKCzCG+HiZ1guq6ZZDob/Tng= sha384-published"`) {
		t.Errorf("script integrity missing in %s", rendered)
	}
}

func TestLinkSizesListIconSizes(t *testing.T) {
	if rendered := Link().Sizes(IconSquare(16), IconRectangle(64, 32)).Render(); !strings.Contains(rendered, `sizes="16x16 64x32"`) {
		t.Errorf("icon sizes missing in %s", rendered)
	}
	if rendered := Link().SizesAny().Render(); !strings.Contains(rendered, `sizes="any"`) {
		t.Errorf("any size missing in %s", rendered)
	}
}

func TestAccessKeyListsItsKeys(t *testing.T) {
	if rendered := Div().Element().AccessKey('s', '1').Render(); !strings.Contains(rendered, `accesskey="s 1"`) {
		t.Errorf("access keys missing in %s", rendered)
	}
}
