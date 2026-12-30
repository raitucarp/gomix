package addon

// stateShopAddress is the address of an item of the corner shop.
type stateShopAddress struct {
	Item string `route:"item"`
}

// stateShopRoute is the page of each item of the corner shop.
var stateShopRoute = NewRoute[stateShopAddress]("/addons/state/shop/{item}")

// shopItem is something the corner shop sells, the store's demo.
type shopItem struct {
	slug, name, text string
	icon             func() IsComponent
}

// cartItem is what the cart holds of an item: its name.
type cartItem struct {
	Name string `json:"name"`
}

// shopCart is the shop's cart, in the page-wide store so that it outlives
// moving between the shop's pages.
var shopCart = StateList[cartItem]("shopCart").AcrossPage()

var shopItems = []shopItem{
	{"tea", "Tea", "Loose leaf from the hills, sold by the scoop.", func() IsComponent { return LuLeaf() }},
	{"coffee", "Coffee", "Beans roasted on Thursdays, ground while you wait.", func() IsComponent { return LuCoffee() }},
}

func init() {
	for _, item := range shopItems {
		RegisterSubpage(DocumentationPage{
			Section: Addons,
			Slug:    "state/shop/" + item.slug,
			Title:   "A corner shop",
			Summary: "The state store's demo: two pages that share a cart.",
			Content: func() IsComponent { return cornerShop(item) },
		})
	}
}

// cornerShop is a page of the shop. Both pages hold the same cart from
// the page-wide store, so the cart keeps its items as the router swaps
// one page for the other.
func cornerShop(item shopItem) IsComponent {
	return State(Div(Content(
		Headline("A corner shop"),
		Lead("Put something in the cart, then go to the other shelf. The cart lives in the page-wide store, so it keeps what you put in."),
		shopShelves(item),
		shopShelf(item),
		shopCartSummary(),
		ExternalLink("Back to state", "/addons/state"),
	))).Holds(shopCart).Element()
}

// shopShelves are the links between the shop's pages.
func shopShelves(current shopItem) *HtmlElement {
	links := Nav().Element().Aria("label", "Shelves of the shop").Element().Style(harbourLinksStyle...)
	for _, item := range shopItems {
		link := stateShopRoute.Link(stateShopAddress{Item: item.slug}, Icon(item.icon()).SizeSm(), Text(item.name)).Style(harbourLinkStyle...)
		Router(link).CurrentPage()
		if item.slug == current.slug {
			link.Aria("current", "page")
		}
		links.Children(link)
	}
	return links
}

// shopShelf is the item on show, with its button to put it in the cart.
func shopShelf(item shopItem) IsComponent {
	return Card(
		CardBody(
			Div(
				Div(Icon(item.icon()).SizeLg()).Element().Style(harbourPictureStyle...),
				Div(
					H3(Text(item.name)).Element().Style(harbourStopNameStyle...),
					P(Text(item.text)),
				),
			).Element().Style(harbourStopBodyStyle...),
			State(Button(Icon(LuShoppingBasket()), Text("Put "+item.name+" in the cart"))).OnClick(shopCart.Append(cartItem{Name: item.name})),
		),
	).VariantOutline().Component().Mb(6)
}

// shopCartSummary says how many things the cart holds, and empties it.
func shopCartSummary() IsComponent {
	return Wrap(
		Text("In the cart:"),
		State(Badge().SizeLg()).Shows(shopCart.Count()),
		State(Button(Text("Empty the cart")).VariantGhost()).OnClick(shopCart.Clear()),
	).Gap(3).AlignCenter().Component().Mb(6)
}
