package value

import "testing"

func TestRem(t *testing.T) {
	actual := Rem(2.5).Value()
	expected := "2.5rem"

	if actual != expected {
		t.Errorf("actual %s is not equal %s", actual, expected)
	}
}
func TestPx(t *testing.T) {
	actual := Px(96).Value()
	expected := "96px"

	if actual != expected {
		t.Errorf("actual %s is not equal %s", actual, expected)
	}
}

func TestViewportUnits(t *testing.T) {
	if actual := ViewportWidth(50).Value(); actual != "50vw" {
		t.Errorf("actual %s is not equal 50vw", actual)
	}
	if actual := ViewportHeight(33.5).Value(); actual != "33.5vh" {
		t.Errorf("actual %s is not equal 33.5vh", actual)
	}
}
