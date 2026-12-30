package alpinejs

// BindObject applies a bind object, a set of directives that a data object
// or Alpine.bind defines under name, as x-bind="name".
func (a *alpine) BindObject(name string) *alpine {
	a.el.AddAttribute("x-bind", name)
	return a
}
