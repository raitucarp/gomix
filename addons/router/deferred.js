// Settles the parts of a page that load after it, made with the router's
// Deferred. Once a part's content arrives the part is no longer busy, so
// screen readers read it. When it cannot load, because the server answers
// with an error or not at all, the part shows its failed content, kept in
// an inert template until then.
(() => {
  if (window.gomixDeferred) {
    return;
  }
  window.gomixDeferred = true;

  // The attributes Deferred writes, named in deferred.go with the same
  // words.
  const deferredAttribute = "data-router-deferred";
  const failedSelector = ":scope > template[data-router-failed]";

  // isDeferred is whether element is a part Deferred loads.
  const isDeferred = (element) =>
    element instanceof Element && element.hasAttribute(deferredAttribute);

  // takeFocus gives part the focus that was inside what it held, such as
  // on a pending button, when that is gone, so a keyboard reader is not
  // sent back to the top of the page.
  const takeFocus = (part) => {
    if (!part.contains(document.activeElement)) {
      part.setAttribute("tabindex", "-1");
      part.focus({ preventScroll: true });
    }
  };

  // keepFocus runs change, which replaces what part holds, keeping focus
  // in the part.
  const keepFocus = (part, change) => {
    const hadFocus = part.contains(document.activeElement);
    change();
    if (hadFocus) {
      takeFocus(part);
    }
  };

  // Focus is checked before the swap, while the pending content is there.
  const focusedParts = new WeakSet();
  document.addEventListener("htmx:before:swap", (event) => {
    const part = event.detail.ctx.target;
    if (isDeferred(part) && part.contains(document.activeElement)) {
      focusedParts.add(part);
    }
  });

  document.addEventListener("htmx:after:swap", (event) => {
    const part = event.detail.ctx.target;
    if (!isDeferred(part)) {
      return;
    }
    part.removeAttribute("aria-busy");
    if (focusedParts.has(part)) {
      focusedParts.delete(part);
      takeFocus(part);
    }
  });

  // fail shows a part's failed content in place of what it holds, where
  // htmx would swap in the error's answer.
  const fail = (event) => {
    const request = event.detail.ctx;
    if (!request || !isDeferred(request.sourceElement)) {
      return;
    }
    const part = request.sourceElement;
    request.swap = "none";
    const failed = part.querySelector(failedSelector);
    if (failed) {
      keepFocus(part, () => part.replaceChildren(failed.content.cloneNode(true)));
      if (window.htmx) {
        window.htmx.process(part);
      }
    }
    part.removeAttribute("aria-busy");
  };
  for (const name of ["htmx:response:error", "htmx:error"]) {
    document.addEventListener(name, fail);
  }
})();
