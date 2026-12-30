package hyperscript

// LocalVariable is a variable of one feature, gone once the feature has
// run. Hyperscript's reactivity does not follow it.
func LocalVariable() Place { return place(GeneratedName("Local")) }

// ElementVariable is a variable of one element, shared by its features.
func ElementVariable() Place { return place(":" + GeneratedName("Element")) }

// DomVariable is a variable of the element that sets it, read by
// everything inside that element.
func DomVariable() Place { return place("^" + GeneratedName("Dom")) }

// GlobalVariable is a variable of the whole page.
func GlobalVariable() Place { return place("$" + GeneratedName("Global")) }
