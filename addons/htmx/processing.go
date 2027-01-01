package htmx

import (
	"slices"
	"strings"
)

// Disable stops htmx from processing the element and its children:
// hx-disable.
func (builder *htmx) Disable() *htmx {
	builder.element.AddAttributeBool("hx-disable")
	return builder
}

// Preserve keeps the element as it is when a swap replaces its parent; it
// needs an id: hx-preserve.
func (builder *htmx) Preserve() *htmx {
	builder.element.AddAttributeBool("hx-preserve")
	return builder
}

// Extensions turns on htmx extensions for the element and its children:
// hx-ext. ExtensionAddon loads their scripts.
func (builder *htmx) Extensions(extensions ...Extension) *htmx {
	return builder.addExtensions(extensions...)
}

// addExtensions adds extensions to those hx-ext turns on, each once.
func (builder *htmx) addExtensions(extensions ...Extension) *htmx {
	for _, extension := range extensions {
		if !slices.Contains(builder.extensions, extension) {
			builder.extensions = append(builder.extensions, extension)
		}
	}
	names := make([]string, len(builder.extensions))
	for index, extension := range builder.extensions {
		names[index] = string(extension)
	}
	return builder.attribute("hx-ext", strings.Join(names, ","))
}

// Inherit lets the element's children inherit the named attributes, such
// as "hx-target", when inheritance is turned off in htmx's
// configuration: hx-inherit.
func (builder *htmx) Inherit(attributes ...string) *htmx {
	return builder.attribute("hx-inherit", strings.Join(attributes, " "))
}

// InheritAll lets the children inherit every attribute.
func (builder *htmx) InheritAll() *htmx { return builder.attribute("hx-inherit", "*") }

// Disinherit stops the element's children from inheriting the named
// attributes: hx-disinherit.
func (builder *htmx) Disinherit(attributes ...string) *htmx {
	return builder.attribute("hx-disinherit", strings.Join(attributes, " "))
}

// DisinheritAll stops the children from inheriting any attribute.
func (builder *htmx) DisinheritAll() *htmx { return builder.attribute("hx-disinherit", "*") }
