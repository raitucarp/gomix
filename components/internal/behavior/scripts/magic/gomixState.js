// Maps an open flag to the data-state value parts are styled by.
//
// Use as x-bind:data-state="$gomixState(open)".
function gomixState() {
  return (open) => (open ? "open" : "closed");
}

document.addEventListener("alpine:init", () => Alpine.magic("gomixState", gomixState));
