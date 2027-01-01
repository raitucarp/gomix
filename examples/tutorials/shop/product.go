package shop

// Product is something the bakery sells: its slug, which names it in the
// form and in the browser's storage, its name, a line about it, its price
// and its icon.
type Product struct {
	Slug        string
	Name        string
	Description string
	Price       Cents
	Icon        func() IsComponent
}

// Field is the name the product's quantity is sent under.
func (product Product) Field() string {
	return quantityFieldPrefix + product.Slug
}

// storageKey is the key the browser keeps the product's quantity under.
func (product Product) storageKey() StateStorageKey {
	return StateStorageKey(storageKeyPrefix + product.Slug)
}

// products is what the bakery sells today.
var products = []Product{
	{"sourdough", "Sourdough loaf", "A slow, tangy loaf with a dark crust.", 550, func() IsComponent { return LuWheat() }},
	{"croissant", "Croissant", "Buttery layers, baked at six.", 220, func() IsComponent { return LuCroissant() }},
	{"cinnamon-bun", "Cinnamon bun", "Cardamom dough rolled with cinnamon sugar.", 310, func() IsComponent { return LuDonut() }},
	{"apple-pie", "Apple pie slice", "Bramley apples under a lattice crust.", 390, func() IsComponent { return LuCakeSlice() }},
}
