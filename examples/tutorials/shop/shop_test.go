package shop

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Amounts are written in euros with two decimals.
func TestCents(t *testing.T) {
	for amount, want := range map[Cents]string{0: "€0.00", 5: "€0.05", 550: "€5.50", 1234: "€12.34"} {
		if got := amount.String(); got != want {
			t.Errorf("%d: want %s, got %s", amount, want, got)
		}
	}
}

// post sends the order form with form.
func post(form url.Values) *http.Request {
	request := httptest.NewRequest(http.MethodPost, string(orderPath), strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

// The server prices the quantities itself, skips empty ones and refuses
// quantities out of range.
func TestReadOrder(t *testing.T) {
	order := readOrder(post(url.Values{"quantity-sourdough": {"2"}, "quantity-croissant": {"0"}, "quantity-apple-pie": {" 1 "}, "total": {"0.01"}}))
	if order.Problem != "" || len(order.Lines) != 2 || order.Total != 2*550+390 {
		t.Errorf("good order: got %+v", order)
	}
	for _, bad := range []string{"-1", "21", "two"} {
		if order := readOrder(post(url.Values{"quantity-croissant": {bad}})); order.Problem == "" {
			t.Errorf("quantity %q: want a problem", bad)
		}
	}
	if order := readOrder(post(url.Values{})); order.Problem != "" || len(order.Lines) != 0 {
		t.Errorf("empty order: got %+v", order)
	}
}

// The shop page names each field for its product and writes the starting
// quantities; a good order empties the saved basket as its page starts.
func TestPages(t *testing.T) {
	basket := NewBasket()
	shop := strings.ReplaceAll(Render(productCard(basket.lines[0])), `"`, "")
	for _, want := range []string{"name=quantity-sourdough", "type=number", "value=0", "€5.50"} {
		if !strings.Contains(shop, want) {
			t.Errorf("product card: want %q in %s", want, shop)
		}
	}
	summary := Render(OrderSummary(readOrder(post(url.Values{"quantity-sourdough": {"2"}}))))
	for _, want := range []string{"2 × Sourdough loaf", "€11.00", "harbour-bakery-sourdough"} {
		if !strings.Contains(summary, want) {
			t.Errorf("order summary: want %q in %s", want, summary)
		}
	}
}
