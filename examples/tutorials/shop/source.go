package shop

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go money.go product.go names.go basket.go quantity_stepper.go product_card.go basket_summary.go shop_page.go order.go order_page.go layout.go routes.go cmd/shop/main.go
var Source embed.FS
