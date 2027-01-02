// Keeps each chat log scrolled to its newest message while the reader is
// there: when the page loads, when messages are added and when the log
// changes size. A reader who scrolled up to older messages is left there.
(() => {
  const selector = '[data-scope="chat"][data-part="log"]';
  // How close to the end, in pixels, still counts as reading the newest.
  const nearness = 48;
  const watched = new WeakSet();
  const following = new WeakMap();

  const atEnd = (log) => log.scrollHeight - log.scrollTop - log.clientHeight <= nearness;
  const scrollToEnd = (log) => {
    log.scrollTop = log.scrollHeight;
  };
  const keepUp = (log) => {
    if (following.get(log)) scrollToEnd(log);
  };

  const watch = (log) => {
    if (watched.has(log)) return;
    watched.add(log);
    following.set(log, true);
    scrollToEnd(log);
    log.addEventListener("scroll", () => following.set(log, atEnd(log)), { passive: true });
    new MutationObserver(() => keepUp(log)).observe(log, { childList: true, subtree: true, characterData: true });
    new ResizeObserver(() => keepUp(log)).observe(log);
  };

  const watchAll = () => document.querySelectorAll(selector).forEach(watch);
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", watchAll);
  } else {
    watchAll();
  }
  // Logs a router or htmx swapped in are watched too.
  document.addEventListener("gomix:navigated", watchAll);
  document.addEventListener("htmx:after:process", watchAll);
})();
