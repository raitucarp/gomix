// Moves between the pages of a gomix app without reloading them. A click on
// a link to another page of the site fetches that page whole, then swaps
// only what differs: each outlet of the page that the next page fills with
// something else. The rest of the page stays as it is, with its scroll, its
// open menus and its state. Anything the router cannot swap safely loads
// the ordinary way. Pages are fetched ahead of the click, as the reader
// shows the intent to follow a link, and swaps may animate with view
// transitions.
(() => {
  if (window.gomixRouter) {
    return;
  }

  const outletAttribute = "data-router-outlet";
  const currentAttribute = "data-router-current";
  const addressesAttribute = "data-router-addresses";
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
  // a page that needs others loads whole, so they run. Data a page holds in
  // a script, such as its structured data, runs nothing, so it is left out.
  const runs = (script) => !script.type || /^(module|text\/javascript|importmap)$/.test(script.type);
  const scriptsOf = (page) =>
    Array.from(page.head.querySelectorAll("script"))
      .filter(runs)
      .map((script) => script.outerHTML)
      .join("\n");
  const sameScripts = (next) => scriptsOf(document) === scriptsOf(next);

  // sameLanguage tells whether the next page is in the language and
  // direction of the page on show. Another language changes the whole
  // page, the parts every page shares as well, so it is loaded whole.
  const sameLanguage = (next) =>
    next.documentElement.lang === document.documentElement.lang && next.documentElement.dir === document.documentElement.dir;

  // loadStylesheets adds the stylesheets the next page links and this one
  // lacks, such as a component's that only the next page renders, and
  // waits until they load, so the next page never shows unstyled.
  const loadStylesheets = (next) =>
    Promise.all(
      Array.from(next.head.querySelectorAll('link[rel="stylesheet"]'))
        .filter((link) => !document.head.querySelector(`link[rel="stylesheet"][href="${CSS.escape(link.getAttribute("href"))}"]`))
        .map((link) => {
          const fresh = document.importNode(link, true);
          const loaded = new Promise((resolve) => {
            fresh.addEventListener("load", resolve);
            fresh.addEventListener("error", resolve);
          });
          document.head.append(fresh);
          return loaded;
        }),
    );

  // adoptIcons adds the icons the next page draws once, in its hidden
  // sprite, to this page's sprite, so every icon it shows finds its
  // drawing. An icon's id names its drawing, so one already here is kept.
  const iconSpriteId = "gomix-icons";
  const adoptIcons = (next) => {
    const incoming = next.getElementById(iconSpriteId);
    if (!incoming) {
      return;
    }
    const sprite = document.getElementById(iconSpriteId);
    if (!sprite) {
      document.body.append(document.importNode(incoming, true));
      return;
    }
    const drawings = sprite.querySelector("defs");
    for (const icon of incoming.querySelectorAll("defs > [id]")) {
      if (!document.getElementById(icon.id)) {
        drawings.append(document.importNode(icon, true));
      }
    }
  };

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
    const data = Array.from(next.head.querySelectorAll("script")).filter((script) => !runs(script));
    document.head.querySelectorAll("script").forEach((script) => runs(script) || script.remove());
    document.head.append(...data.map((script) => document.importNode(script, true)));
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

  // targetsOf lists the paths a marked element follows: those it names, or
  // the one a link points to.
  const targetsOf = (marked) => {
    const named = marked.getAttribute(addressesAttribute);
    if (named !== null) {
      return named.split(" ").filter(Boolean).map((address) => pathOf(new URL(address, location.href)));
    }
    return marked.href ? [pathOf(new URL(marked.href, location.href))] : [];
  };

  // markCurrent keeps the elements that follow the page pointing at it: a
  // link to a page is current on that page, a link to a section on every
  // page under it, and an element naming addresses on every page under
  // one of them.
  const markCurrent = () => {
    const here = pathOf(location);
    for (const link of document.querySelectorAll(`[${currentAttribute}]`)) {
      const section = link.getAttribute(currentAttribute) === "section";
      const current = targetsOf(link).some((target) => (section ? here === target || here.startsWith(target + "/") : here === target));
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

  // settingOf reads one of the addon's settings, written as a meta tag.
  const settingOf = (name) => document.querySelector(`meta[name="gomix-router-${name}"]`)?.getAttribute("content");

  // pageKey is an address without its fragment: the page it names.
  const pageKey = (address) => {
    const target = new URL(address, location.href);
    target.hash = "";
    return target.href;
  };

  // Pages fetched ahead of a click, by pageKey, kept for half a minute.
  const fetched = new Map();
  const freshFor = 30000;

  // fetchPage fetches the page at address and gives its final address and
  // markup; it fails for a reply that is not a page. Without a signal the
  // fetch is a preload, kept for the click that may follow.
  const fetchPage = (address, signal) => {
    const key = pageKey(address);
    const kept = fetched.get(key);
    if (kept && Date.now() - kept.time < freshFor) {
      return kept.page;
    }
    const page = fetch(key, { signal, priority: signal ? "high" : "low", headers: { "X-Gomix-Router": "true" } }).then(async (response) => {
      const kind = response.headers.get("content-type") || "";
      if ((!response.ok && response.status !== 404) || !kind.includes("text/html")) {
        throw new Error("not a page");
      }
      return { address: response.url || key, markup: await response.text() };
    });
    if (!signal) {
      fetched.set(key, { page, time: Date.now() });
      page.catch(() => fetched.delete(key));
    }
    return page;
  };

  // nameTransitions gives the elements named with TransitionName their
  // view transition names.
  const nameTransitions = (scope) => {
    for (const element of scope.querySelectorAll("[data-router-transition]")) {
      element.style.viewTransitionName = element.getAttribute("data-router-transition");
    }
  };

  // transitions tells whether swaps animate: the app asks for it, the
  // browser can, the reader does not ask for reduced motion and the page
  // is on show. A hidden page draws no frames, so a transition there would
  // wait for one and hold the swap back.
  const transitions = () =>
    settingOf("transitions") === "on" &&
    "startViewTransition" in document &&
    !reducedMotion.matches &&
    document.visibilityState === "visible";

  // animate makes update a view transition. A page that draws no frames,
  // such as one in a window out of sight, never starts the transition, so
  // when the transition has not run update in a moment, the swap goes ahead
  // without it. update runs once either way.
  const animate = async (update) => {
    let updated = false;
    const once = () => {
      if (!updated) {
        updated = true;
        update();
      }
    };
    const transition = document.startViewTransition(once);
    // A transition skipped or cut short, as when the page is hidden, turns
    // down its animation; the swap still happens.
    transition.ready.catch(() => {});
    const moment = new Promise((resolve) => setTimeout(resolve, 300));
    await Promise.race([transition.updateCallbackDone.catch(() => {}), moment]);
    if (!updated) {
      transition.skipTransition();
      once();
    }
  };

  // navigate shows the page at address. It loads the page whole whenever
  // a swap would not do: a failed request, a reply that is not a page, a
  // page in another language or direction, a page with other scripts or
  // a page with no frame in common.
  const navigate = async (address, { push, scroll } = { push: true }) => {
    const target = new URL(address, location.href);
    inFlight?.abort();
    const request = new AbortController();
    inFlight = request;
    startBar();
    let next;
    let finalAddress = target;
    try {
      const page = await fetchPage(target.href, request.signal);
      finalAddress = new URL(page.address);
      finalAddress.hash = target.hash;
      next = new DOMParser().parseFromString(page.markup, "text/html");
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
    fetched.delete(pageKey(target.href));
    const swaps = sameLanguage(next) && sameScripts(next) ? plan(next) : null;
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
    await loadStylesheets(next);
    const update = () => {
      closeOverlays();
      adoptHead(next);
      adoptIcons(next);
      swap(swaps);
      markCurrent();
      nameTransitions(document);
      land(finalAddress.hash, scroll);
    };
    if (transitions()) {
      await animate(update);
    } else {
      update();
    }
    await adoptAssets(next);
    for (const [shown] of swaps) {
      watchSight(shown);
    }
    announce(swaps);
    stopBar();
  };

  // routableLink tells whether a link leads to a page the router can show:
  // one of this site, opened here, that is not a file or another #anchor
  // of the page on show.
  const routableLink = (link) => {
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

  // routable tells whether a click on a link is the router's to handle: a
  // plain click, with no key that opens the link elsewhere.
  const routable = (event, link) =>
    !event.defaultPrevented && event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey && routableLink(link);

  // preloadOf is when a link's page is fetched: as the nearest Preload
  // around it says, or as the addon does.
  const preloadOf = (link) =>
    link.closest("[data-router-preload]")?.getAttribute("data-router-preload") || settingOf("preload") || "intent";

  // preload fetches a link's page ahead of the click, unless the reader
  // asks to save data or the link leads nowhere the router goes.
  const preload = (link) => {
    if (navigator.connection?.saveData || !routableLink(link) || pageKey(link.href) === pageKey(location.href)) {
      return;
    }
    fetchPage(link.href).catch(() => {});
  };

  // linkOf is the link an event happened on, if any.
  const linkOf = (event) => (event.target instanceof Element ? event.target.closest("a[href]") : null);

  // Links marked PreloadOnSight are fetched as they scroll into view.
  const sight =
    "IntersectionObserver" in window
      ? new IntersectionObserver((entries) => {
          for (const entry of entries) {
            if (entry.isIntersecting) {
              sight.unobserve(entry.target);
              preload(entry.target);
            }
          }
        })
      : null;
  const watchSight = (scope) => {
    for (const link of scope.querySelectorAll("a[href]")) {
      if (preloadOf(link) === "sight") {
        sight?.observe(link);
      }
    }
  };

  const start = () => {
    document.body.append(announcer, bar);
    history.scrollRestoration = "manual";
    history.replaceState({ ...history.state, gomixRouter: true }, "");
    nameTransitions(document);
    watchSight(document);

    document.addEventListener("click", (event) => {
      const link = linkOf(event);
      if (!link || !routable(event, link)) {
        return;
      }
      event.preventDefault();
      navigate(link.href);
    });

    // A pointer that rests on a link a moment shows the intent to follow
    // it; focus and touch show it at once.
    let resting = 0;
    document.addEventListener("pointerover", (event) => {
      const link = linkOf(event);
      if (link && preloadOf(link) === "intent") {
        clearTimeout(resting);
        resting = setTimeout(() => preload(link), 65);
      }
    });
    document.addEventListener("pointerout", (event) => {
      if (linkOf(event)) {
        clearTimeout(resting);
      }
    });
    for (const type of ["focusin", "touchstart"]) {
      document.addEventListener(
        type,
        (event) => {
          const link = linkOf(event);
          if (link && preloadOf(link) === "intent") {
            preload(link);
          }
        },
        { passive: true },
      );
    }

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
