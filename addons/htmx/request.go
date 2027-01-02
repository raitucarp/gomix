package htmx

// Get sends a GET request to address: hx-get.
func (builder *htmx) Get(address string) *htmx { return builder.attribute(getAttribute, address) }

// Post sends a POST request to address: hx-post.
func (builder *htmx) Post(address string) *htmx { return builder.attribute(postAttribute, address) }

// Put sends a PUT request to address: hx-put.
func (builder *htmx) Put(address string) *htmx { return builder.attribute(putAttribute, address) }

// Patch sends a PATCH request to address: hx-patch.
func (builder *htmx) Patch(address string) *htmx { return builder.attribute(patchAttribute, address) }

// Delete sends a DELETE request to address: hx-delete. Like Get, it sends
// the element's own value in the address, and the fields of a form only
// when Include names it.
func (builder *htmx) Delete(address string) *htmx { return builder.attribute(deleteAttribute, address) }
