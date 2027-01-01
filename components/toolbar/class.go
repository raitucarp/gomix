package toolbar

import "github.com/raitucarp/gomix/element"

// addClass adds class to a child the caller made, keeping the child's
// utility class name. The renderer keeps that name only when its
// data-classname attribute follows the class attribute, and a child styled
// before it had a class has them the other way round.
func addClass(element *element.HtmlElement, class string) {
	utility := element.GetData("classname")
	element.RemoveAttribute("data-classname")
	element.Class(class)
	if utility != "" {
		element.Data("classname", utility)
	}
}
