package stretched_link

// partBox is the part that holds the content the stretched link covers.
const partBox = "box"

// interactive selects what must stay clickable above the stretched link: other
// links and controls inside the box.
const interactive = "a[href]:not(.gomix-stretched-link), button, input, select, textarea, summary, label, [tabindex]"
