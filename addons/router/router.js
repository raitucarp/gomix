// Moves between the pages of a gomix app without reloading them. A click on
// a link to another page of the site fetches that page whole, then swaps
// only what differs: each outlet of the page that the next page fills with
// something else. The rest of the page stays as it is, with its scroll, its
// open menus and its state. Anything the router cannot swap safely loads
// the ordinary way.
(() => {
  if (window.gomixRouter) {
    return;
  }

  const outletAttribute = "data-router-outlet";
  const currentAttribute = "data-router-current";
  const offSelector = '[data-router="off"]';
  const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");

  // pathOf gives an address's path with no slash at its end, so
  // /components/button and /components/button/ are the same page.
  const pathOf = (address) => address.pathname.replace(/\/+$/, "") || "/";

  // The address on show, without its fragment: going back to the same page
  // at another #anchor is the browser's to scroll.
  const addressOf = (address) => pathOf(address) + address.search;
  let shownAddress = addressOf(location);
  let inFlight = null;

  // outletsIn lists the outlets directly inside scope: those with no other
  // outlet between them and it.
  const outletSelector = `[${outletAttribute}]`;
  const outletsIn = (scope) => {
    const owner = scope.matches(outletSelector) ? scope : null;
    return Array.from(scope.querySelectorAll(outletSelector)).filter((outlet) => outlet.parentElement.closest(outletSelector) === owner);
  };

  const nameOf = (outlet) => outlet.getAttribute(outletAttribute);

  // sameNames tells whether two lists of outlets hold the same names.
  const sameNames = (shown, next) =>
    shown.length === next.length && next.every((outlet) => shown.some((other) => nameOf(other) === nameOf(outlet)));

  // plan pairs each outlet on show with the one of the next page that
  // replaces it: as deep as both pages share their outlets, so the frame
  // around a deeper outlet stays. It returns null when the pages share no
  // frame at all, and the page must load whole.
  const plan = (next) => {
    const shownRoots = outletsIn(document.body);
    const nextRoots = outletsIn(next.body);
    if (shownRoots.length === 0 || !sameNames(shownRoots, nextRoots)) {
      return null;
    }
    const swaps = [];
    const pair = (shown, incoming) => {
      const shownInside = outletsIn(shown);
      const nextInside = outletsIn(incoming);
      if (nextInside.length > 0 && sameNames(shownInside, nextInside)) {
        for (const outlet of nextInside) {
          pair(shownInside.find((other) => nameOf(other) === nameOf(outlet)), outlet);
        }
        return;
      }
      swaps.push([shown, incoming]);
    };
    for (const outlet of nextRoots) {
      pair(shownRoots.find((other) => nameOf(other) === nameOf(outlet)), outlet);
    }
    return swaps;
  };

  // sameScripts tells whether the next page runs the scripts this one does;
  // a page that needs others loads whole, so they run.
  const scriptsOf = (page) => Array.from(page.head.querySelectorAll("script"), (script) => script.outerHTML).join("\n");
  const sameScripts = (next) => scriptsOf(document) === scriptsOf(next);

  // adoptHead takes the next page's title, description and styles. Class
  // names are hashes of their rules, so the next page's stylesheet styles
  // everything that stays as well as everything that comes in.
  const adoptHead = (next) => {
    document.title = next.title;
    const description = next.head.querySelector('meta[name="description"]');
    const shownDescription = document.head.querySelector('meta[name="description"]');
    if (description && shownDescription) {
      shownDescription.setAttribute("content", description.getAttribute("content"));
    }
    for (const link of next.head.querySelectorAll('link[rel="stylesheet"]')) {
      if (!document.head.querySelector(`link[rel="stylesheet"][href="${CSS.escape(link.getAttribute("href"))}"]`)) {
        document.head.append(document.importNode(link, true));
      }
    }
    const styles = Array.from(next.head.querySelectorAll("style"), (style) => document.importNode(style, true));
    document.head.querySelectorAll("style").forEach((style) => style.remove());
    document.head.append(...styles);
  };

  // Page-wide assets: the scripts and stylesheets a page's body holds
  // outside its outlets, such as those addons add to the pages that use
  // them, a formula's typesetter or a chart's library.
  const assetSelector = 'script, link[rel="stylesheet"]';
  const assetsOf = (page) =>
    Array.from(page.body.querySelectorAll(assetSelector)).filter((asset) => !asset.closest(outletSelector));

  // adoptAssets adds the next page's assets that this page lacks, in their
  // order, each script after the file before it has loaded, so a script
  // finds the library it uses. A script runs once; the scripts already
  // here handle the swapped content through gomix:navigated.
  const adoptAssets = async (next) => {
    const here = new Set(assetsOf(document).map((asset) => asset.outerHTML));
    for (const asset of assetsOf(next)) {
      if (here.has(asset.outerHTML)) {
        continue;
      }
      if (asset.tagName !== "SCRIPT" || (asset.type && !/^(module|text\/javascript|importmap)$/.test(asset.type))) {
        document.body.append(document.importNode(asset, true));
        continue;
      }
      const fresh = document.createElement("script");
      for (const attribute of asset.attributes) {
        fresh.setAttribute(attribute.name, attribute.value);
      }
      fresh.textContent = asset.textContent;
      const loaded = new Promise((resolve) => {
        if (!asset.src) {
          resolve();
          return;
        }
        fresh.addEventListener("load", resolve);
        fresh.addEventListener("error", resolve);
      });
      document.body.append(fresh);
      await loaded;
    }
  };

  // markCurrent keeps the links that follow the page pointing at it: a link
  // to a page is current on that page, and a link to a section on every
  // page under it.
  const markCurrent = () => {
    const here = pathOf(location);
    for (const link of document.querySelectorAll(`a[${currentAttribute}]`)) {
      const target = pathOf(new URL(link.href, location.href));
      const current =
        link.getAttribute(currentAttribute) === "section" ? here === target || here.startsWith(target + "/") : here === target;
      if (current) {
        link.setAttribute("aria-current", "page");
        // A group folded around the current page opens, as it would on a
        // page loaded whole.
        for (let group = link.closest("details"); group; group = group.parentElement.closest("details")) {
          group.open = true;
        }
      } else {
        link.removeAttribute("aria-current");
      }
    }
  };

  // closeOverlays shuts what a full load would have shut: open dialogs,
  // drawers and popovers.
  const closeOverlays = () => {
    document.querySelectorAll("dialog[open]").forEach((dialog) => dialog.close());
    document.querySelectorAll(":popover-open").forEach((popover) => popover.hidePopover());
  };

  // A line that tells screen readers which page came in, since nothing
  // else announces a page that did not load.
  const announcer = document.createElement("p");
  announcer.setAttribute("aria-live", "polite");
  announcer.setAttribute("aria-atomic", "true");
  Object.assign(announcer.style, {
    position: "absolute",
    width: "1px",
    height: "1px",
    margin: "-1px",
    padding: "0",
    overflow: "hidden",
    clip: "rect(0 0 0 0)",
    whiteSpace: "nowrap",
    border: "0",
  });

  // The bar along the top of the page while a slow page loads. It shows
  // only once loading takes longer than a glance.
  const bar = document.createElement("div");
  bar.setAttribute("aria-hidden", "true");
  Object.assign(bar.style, {
    position: "fixed",
    insetInlineStart: "0",
    top: "0",
    height: "3px",
    width: "0",
    zIndex: "2147483647",
    background: "var(--gomix-palette-fill, #0090ff)",
    opacity: "0",
    pointerEvents: "none",
  });
  let barTimer = 0;
  const startBar = () => {
    clearTimeout(barTimer);
    barTimer = setTimeout(() => {
      bar.style.transition = reducedMotion.matches ? "none" : "width 8s cubic-bezier(0.1, 0.7, 0.2, 1), opacity 0.2s";
      bar.style.opacity = "1";
      bar.style.width = "85%";
    }, 150);
  };
  const stopBar = () => {
    clearTimeout(barTimer);
    if (bar.style.opacity !== "1") {
      return;
    }
    bar.style.transition = reducedMotion.matches ? "none" : "width 0.2s, opacity 0.3s 0.2s";
    bar.style.width = "100%";
    bar.style.opacity = "0";
    setTimeout(() => {
      bar.style.transition = "none";
      bar.style.width = "0";
    }, 600);
  };

  // land scrolls and moves focus as a full load would: to the #anchor, or
  // to where the reader was when they come back, or to the top; and focus
  // to the page's heading, so the next Tab starts on the new page.
  const land = (hash, scroll) => {
    const anchor = hash && document.getElementById(decodeURIComponent(hash.slice(1)));
    if (typeof scroll === "number") {
      window.scrollTo(0, scroll);
    } else if (anchor) {
      anchor.scrollIntoView();
    } else {
      window.scrollTo(0, 0);
    }
    const heading = document.querySelector("main h1") || document.querySelector("h1") || document.querySelector("main");
    if (heading) {
      if (!heading.hasAttribute("tabindex")) {
        heading.setAttribute("tabindex", "-1");
      }
      heading.focus({ preventScroll: true });
    }
    announcer.textContent = document.title;
  };

  // swap replaces each planned outlet's content and hands it to htmx.
  const swap = (swaps) => {
    for (const [shown, incoming] of swaps) {
      shown.replaceChildren(...Array.from(incoming.childNodes, (node) => document.importNode(node, true)));
      // Scripts parsed from a fetched page never run; fresh copies do.
      for (const script of shown.querySelectorAll("script")) {
        const fresh = document.createElement("script");
        for (const attribute of script.attributes) {
          fresh.setAttribute(attribute.name, attribute.value);
        }
        fresh.textContent = script.textContent;
        script.replaceWith(fresh);
      }
      if (window.htmx) {
        window.htmx.process(shown);
      }
    }
  };

  // announce tells the scripts of the page that each swapped outlet holds
  // new content.
  const announce = (swaps) => {
    for (const [shown] of swaps) {
      shown.dispatchEvent(new CustomEvent("gomix:navigated", { bubbles: true, detail: { address: location.href } }));
    }
  };

  // navigate shows the page at address. It loads the page whole whenever
  // a swap would not do: a failed request, a reply that is not a page, a
  // page with other scripts or a page with no frame in common.
  const navigate = async (address, { push, scroll } = { push: true }) => {
    const target = new URL(address, location.href);
    inFlight?.abort();
    const request = new AbortController();
    inFlight = request;
    startBar();
    let next;
    let finalAddress = target;
    try {
      const response = await fetch(target.href, { signal: request.signal, headers: { "X-Gomix-Router": "true" } });
      const kind = response.headers.get("content-type") || "";
      if ((!response.ok && response.status !== 404) || !kind.includes("text/html")) {
        throw new Error("not a page");
      }
      finalAddress = new URL(response.url || target.href);
      finalAddress.hash = target.hash;
      next = new DOMParser().parseFromString(await response.text(), "text/html");
    } catch (error) {
      if (error.name === "AbortError") {
        return;
      }
      stopBar();
      location.assign(target.href);
      return;
    }
    if (inFlight !== request) {
      return;
    }
    inFlight = null;
    const swaps = sameScripts(next) ? plan(next) : null;
    if (!swaps) {
      stopBar();
      location.assign(finalAddress.href);
      return;
    }
    if (push) {
      history.replaceState({ ...history.state, gomixRouter: true, scroll: window.scrollY }, "");
      history.pushState({ gomixRouter: true }, "", finalAddress.href);
    }
    shownAddress = addressOf(finalAddress);
    closeOverlays();
    adoptHead(next);
    swap(swaps);
    markCurrent();
    land(finalAddress.hash, scroll);
    await adoptAssets(next);
    announce(swaps);
    stopBar();
  };

  // routable tells whether a click on a link is the router's to handle.
  const routable = (event, link) => {
    if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
      return false;
    }
    if ((link.target && link.target !== "_self") || link.hasAttribute("download") || link.closest(offSelector)) {
      return false;
    }
    const target = new URL(link.href, location.href);
    if (target.origin !== location.origin || !/^https?:$/.test(target.protocol)) {
      return false;
    }
    // A file such as an image or an archive is not a page.
    if (/\.[a-z0-9]+$/i.test(target.pathname) && !/\.html?$/i.test(target.pathname)) {
      return false;
    }
    // Another #anchor of the page on show is the browser's to scroll to.
    if (addressOf(target) === shownAddress && target.hash) {
      return false;
    }
    return true;
  };

  const start = () => {
    document.body.append(announcer, bar);
    history.scrollRestoration = "manual";
    history.replaceState({ ...history.state, gomixRouter: true }, "");

    document.addEventListener("click", (event) => {
      const link = event.target instanceof Element && event.target.closest("a[href]");
      if (!link || !routable(event, link)) {
        return;
      }
      event.preventDefault();
      navigate(link.href);
    });

    window.addEventListener("popstate", (event) => {
      if (addressOf(location) === shownAddress) {
        return;
      }
      navigate(location.href, { push: false, scroll: event.state?.scroll });
    });

    // The reader's place on the page, kept for when they come back to it.
    window.addEventListener("pagehide", () => {
      history.replaceState({ ...history.state, scroll: window.scrollY }, "");
    });
  };

  window.gomixRouter = { navigate };
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start, { once: true });
  } else {
    start();
  }
})();
