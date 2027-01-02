// Lets the reader pause a live chart. The pause button is hidden until
// this script runs, since nothing else can press it. While a chart is
// paused, htmx neither polls its route nor swaps in what its event stream
// sends; the stream stays open, so resuming shows the next update.
(() => {
  const chart = '[data-scope="live-chart"]';
  const pauseButton = '[data-scope="live-chart"][data-part="pause"]';

  const isPaused = (node) => node instanceof Element && Boolean(node.closest(chart + "[data-paused]"));
  const hold = (event) => {
    if (isPaused(event.target)) event.preventDefault();
  };

  document.addEventListener("click", (event) => {
    const toggle = event.target instanceof Element ? event.target.closest(pauseButton) : null;
    if (!toggle) return;
    const root = toggle.closest(chart);
    const pause = !root.hasAttribute("data-paused");
    root.toggleAttribute("data-paused", pause);
    toggle.setAttribute("aria-pressed", String(pause));
  });
  document.addEventListener("htmx:before:request", hold);
  document.addEventListener("htmx:sse:before:message", hold);

  const reveal = (root) => root.querySelectorAll(pauseButton).forEach((toggle) => toggle.removeAttribute("hidden"));
  const revealAll = () => reveal(document);
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", revealAll);
  } else {
    revealAll();
  }
  // Charts a router or htmx swapped in get theirs too.
  document.addEventListener("gomix:navigated", revealAll);
  document.addEventListener("htmx:after:process", (event) => reveal(event.target instanceof Element ? event.target : document));
})();
