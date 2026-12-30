package htmx

// Get sends a GET request to address: hx-get.
func (builder *htmx) Get(address string) *htmx { return builder.attribute("hx-get", address) }

// Post sends a POST request to address: hx-post.
func (builder *htmx) Post(address string) *htmx { return builder.attribute("hx-post", address) }

// Put sends a PUT request to address: hx-put.
func (builder *htmx) Put(address string) *htmx { return builder.attribute("hx-put", address) }

// Patch sends a PATCH request to address: hx-patch.
func (builder *htmx) Patch(address string) *htmx { return builder.attribute("hx-patch", address) }

// Delete sends a DELETE request to address: hx-delete.
func (builder *htmx) Delete(address string) *htmx { return builder.attribute("hx-delete", address) }
