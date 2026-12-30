package htmx

import (
	"encoding/json"
	"strings"
)

// Vals adds values to the request's parameters: hx-vals, written as JSON.
// A value that cannot be written as JSON leaves the attribute out.
func (builder *htmx) Vals(values map[string]any) *htmx {
	return builder.json("hx-vals", values)
}

// Headers adds headers to the request: hx-headers, written as JSON.
func (builder *htmx) Headers(headers map[string]string) *htmx {
	return builder.json("hx-headers", headers)
}

// json writes value as JSON in an attribute.
func (builder *htmx) json(name string, value any) *htmx {
	encoded, err := json.Marshal(value)
	if err != nil {
		return builder
	}
	return builder.attribute(name, string(encoded))
}

// Include adds the values of other elements to the request, such as the
// fields of a form the element is not in: hx-include.
func (builder *htmx) Include(selector Selector) *htmx {
	return builder.attribute("hx-include", string(selector))
}

// ParamsAll sends every parameter: hx-params="*", htmx's default.
func (builder *htmx) ParamsAll() *htmx { return builder.attribute("hx-params", "*") }

// ParamsNone sends no parameters: hx-params="none".
func (builder *htmx) ParamsNone() *htmx { return builder.attribute("hx-params", "none") }

// ParamsOnly sends only the named parameters: hx-params.
func (builder *htmx) ParamsOnly(names ...string) *htmx {
	return builder.attribute("hx-params", strings.Join(names, ","))
}

// ParamsExcept sends every parameter but the named ones: hx-params="not".
func (builder *htmx) ParamsExcept(names ...string) *htmx {
	return builder.attribute("hx-params", "not "+strings.Join(names, ","))
}

// MultipartEncoding sends the request as multipart/form-data, which file
// uploads need: hx-encoding.
func (builder *htmx) MultipartEncoding() *htmx {
	return builder.attribute("hx-encoding", "multipart/form-data")
}
