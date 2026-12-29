package link_overlay

// partBox is the part that holds the content the overlay covers.
const partBox = "box"

// interactive selects what must stay clickable above the overlay: other
// links and controls inside the box.
const interactive = "a[href]:not(.gomix-link-overlay), button, input, select, textarea, summary, label, [tabindex]"
