package shop

import (
	"net/http"
	"net/url"
	"strings"
)

// SampleReceipt is the receipt of an order of two loaves and a croissant,
// priced by readOrder, for the documentation.
func SampleReceipt() IsComponent {
	form := url.Values{products[0].Field(): {"2"}, products[1].Field(): {"1"}}
	request, _ := http.NewRequest(http.MethodPost, string(orderPath), strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return Receipt(readOrder(request))
}
