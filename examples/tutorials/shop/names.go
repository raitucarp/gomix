package shop

// The addresses of the two pages.
const (
	shopPath  LocationPath = "/"
	orderPath LocationPath = "/order"
)

// The prefixes of each product's form field and storage key: a product's
// slug follows them.
const (
	quantityFieldPrefix = "quantity-"
	storageKeyPrefix    = "harbour-bakery-"
)

// mostOfOne is the most of one product a single order takes.
const mostOfOne = 20
