package print_document

import "github.com/raitucarp/gomix/components/ui"

// The parts of a print document, each a class and data-part on its
// element.
const (
	partScreenOnly   = "screen-only"
	partPrintOnly    = "print-only"
	partPageBreak    = "page-break"
	partKeepTogether = "keep-together"
)

// Variant keys of the print document, besides orientation.
const (
	keyMargin        ui.VariantKey = "margin"
	keyLinkAddresses ui.VariantKey = "link-addresses"
)

// The values of the link-addresses key.
const (
	showAddresses = "true"
	hideAddresses = "false"
)
