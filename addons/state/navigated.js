// Starts the reactions of content the router swaps in. hyperscript reads
// the scripts of the page as it loads, and of what htmx swaps in, but not
// of what the router puts in place.
document.addEventListener("gomix:navigated", (event) => {
  if (window._hyperscript) {
    window._hyperscript.processNode(event.target);
  }
});
