// Counts visits with the providers a gomix page names, as the visitor's
// choices allow. The server writes each provider as an inert script tag;
// this script loads it once nothing stands in the way: no Global Privacy
// Control, no refusal in the consent banner, and consent given where the
// provider waits for it. It shows the consent banner while a provider
// waits for an answer, keeps the answer in a first-party cookie, and
// sends the events of marked buttons, links and forms to every provider
// loaded.
(() => {
  if (window.gomixAnalytics) {
    return;
  }
  window.gomixAnalytics = true;

  // The attributes the Go side writes, by the same names there.
  const settingsSelector = "script[data-analytics-settings]";
  const providerSelector = "script[data-analytics-provider]";
  const bannerSelector = "[data-analytics-consent-banner]";
  const answerAttribute = "data-analytics-consent-answer";
  const openerSelector = "[data-analytics-consent-open]";
  const eventAttribute = "data-analytics-event";
  const propertiesAttribute = "data-analytics-properties";
  const logSelector = "[data-analytics-log]";
  const ownAttributePrefix = "data-analytics-";

  const granted = "granted";
  const denied = "denied";

  const readJson = (text, fallback) => {
    try {
      return text ? JSON.parse(text) : fallback;
    } catch {
      return fallback;
    }
  };

  const settingsTag = document.querySelector(settingsSelector);
  const settings = readJson(settingsTag && settingsTag.textContent, {});

  // The visitor's answer, kept in a first-party cookie the server can read.
  const answer = () => {
    const prefix = settings.cookie + "=";
    const entry = document.cookie.split("; ").find((cookie) => cookie.startsWith(prefix));
    return entry ? entry.slice(prefix.length) : "";
  };
  const keep = (value) => {
    const secure = location.protocol === "https:" ? "; Secure" : "";
    const age = settings.lifetimeInDays * 24 * 60 * 60;
    document.cookie = `${settings.cookie}=${value}; Max-Age=${age}; Path=/; SameSite=Lax${secure}`;
  };

  // Signals the browser sends for the visitor, which refuse everything.
  const browserRefuses = () =>
    navigator.globalPrivacyControl === true || (settings.respectDoNotTrack === true && (navigator.doNotTrack === "1" || window.doNotTrack === "1"));

  const providers = Array.from(document.querySelectorAll(providerSelector)).map((tag) => ({
    tag,
    kind: tag.getAttribute("data-analytics-provider"),
    source: tag.getAttribute("data-analytics-source"),
    options: readJson(tag.getAttribute("data-analytics-options"), {}),
    afterConsent: tag.hasAttribute("data-analytics-after-consent"),
    active: false,
  }));

  // allowed tells whether a provider may load now. Google Analytics in
  // advanced consent mode loads before an answer, with storage denied.
  const allowed = (provider) => {
    if (browserRefuses() || answer() === denied) {
      return false;
    }
    if (!provider.afterConsent || answer() === granted) {
      return true;
    }
    return provider.kind === "google-analytics" && provider.options.advancedConsentMode === true && answer() === "";
  };

  // write adds a line to every Log on the page.
  const write = (line) => {
    for (const list of document.querySelectorAll(logSelector)) {
      const item = document.createElement("li");
      item.textContent = line;
      list.append(item);
    }
  };

  const activeKinds = () =>
    providers
      .filter((provider) => provider.active)
      .map((provider) => provider.kind)
      .join(", ") || "none";

  // load adds the provider's script, with the provider's own attributes.
  const load = (provider) => {
    if (!provider.source || settings.dryRun) {
      return;
    }
    const script = document.createElement("script");
    for (const attribute of provider.tag.attributes) {
      if (attribute.name !== "type" && !attribute.name.startsWith(ownAttributePrefix)) {
        script.setAttribute(attribute.name, attribute.value);
      }
    }
    script.async = true;
    script.src = provider.source;
    script.addEventListener("load", () => {
      provider.loaded = true;
      (provider.waiting || []).forEach((send) => send());
      provider.waiting = [];
    });
    document.head.append(script);
  };

  // whenLoaded runs send once the provider's script has loaded.
  const whenLoaded = (provider, send) => {
    if (provider.loaded) {
      send();
    } else {
      provider.waiting = (provider.waiting || []).concat(send);
    }
  };

  const googleConsent = (value) => ({
    ad_storage: denied,
    ad_user_data: denied,
    ad_personalization: denied,
    analytics_storage: value,
  });

  // gtag queues its arguments for Google's tag, which reads them as they are.
  const gtag = function () {
    window.dataLayer.push(arguments);
  };

  // campaign is the campaign parameters of the page's address.
  const campaign = () => {
    const parameters = new URLSearchParams();
    for (const [name, value] of new URLSearchParams(location.search)) {
      if (name.startsWith("utm_")) {
        parameters.append(name, value);
      }
    }
    return parameters.toString();
  };

  // referrer is the page on another site that linked to this one.
  const referrer = () => {
    try {
      return document.referrer && new URL(document.referrer).origin !== location.origin ? document.referrer : "";
    } catch {
      return "";
    }
  };

  // What each provider does as it starts and for each page view or event.
  // Plausible, Umami and Google Analytics count page views by themselves,
  // also as the router moves between pages.
  const kinds = {
    plausible: {
      start(provider) {
        window.plausible =
          window.plausible ||
          function () {
            (window.plausible.q = window.plausible.q || []).push(arguments);
          };
        window.plausible.init =
          window.plausible.init ||
          function (options) {
            window.plausible.o = options || {};
          };
        window.plausible.init(provider.options);
        load(provider);
      },
      event(provider, name, properties) {
        window.plausible(name, { props: properties });
      },
    },
    umami: {
      start: load,
      event(provider, name, properties) {
        whenLoaded(provider, () => window.umami && window.umami.track(name, properties));
      },
    },
    "google-analytics": {
      start(provider) {
        window.dataLayer = window.dataLayer || [];
        window.gtag = window.gtag || gtag;
        window.gtag("consent", "default", googleConsent(answer() === granted ? granted : denied));
        if (provider.options.urlPassthrough) {
          window.gtag("set", "url_passthrough", true);
        }
        window.gtag("js", new Date());
        window.gtag("config", provider.options.identifier);
        load(provider);
      },
      event(provider, name, properties) {
        window.gtag("event", name, properties);
      },
    },
    beacon: {
      start(provider) {
        kinds.beacon.pageView(provider);
      },
      pageView(provider) {
        kinds.beacon.send(provider, { kind: "pageview" });
      },
      event(provider, name, properties) {
        kinds.beacon.send(provider, { kind: "event", event: name, properties });
      },
      send(provider, hit) {
        if (settings.dryRun) {
          return;
        }
        const body = JSON.stringify({
          ...hit,
          path: location.pathname,
          referrer: referrer(),
          campaign: campaign(),
          language: navigator.language,
          screenWidth: screen.width,
        });
        fetch(provider.options.endpoint, { method: "POST", keepalive: true, headers: { "Content-Type": "application/json" }, body }).catch(() => {});
      },
    },
  };

  // start makes every provider allowed now active, loading those that
  // have not loaded before: one stopped by a refusal and allowed again is
  // already there.
  const start = () => {
    const started = providers.filter((provider) => !provider.active && kinds[provider.kind] && allowed(provider));
    for (const provider of started) {
      provider.active = true;
      if (!provider.started) {
        provider.started = true;
        kinds[provider.kind].start(provider);
      }
    }
    if (started.length > 0) {
      write(`pageview ${location.pathname} → ${started.map((provider) => provider.kind).join(", ")}`);
    }
  };

  // Page views as the router moves between pages, counted once per path.
  let countedPath = location.pathname;
  const navigated = () => {
    if (location.pathname === countedPath) {
      return;
    }
    countedPath = location.pathname;
    for (const provider of providers.filter((provider) => provider.active && kinds[provider.kind].pageView)) {
      kinds[provider.kind].pageView(provider);
    }
    if (providers.some((provider) => provider.active)) {
      write(`pageview ${location.pathname} → ${activeKinds()}`);
    }
  };
  const pushState = history.pushState;
  history.pushState = function () {
    const result = pushState.apply(this, arguments);
    navigated();
    return result;
  };
  addEventListener("popstate", navigated);

  // send sends an event to every provider loaded.
  const send = (source) => {
    const name = source.getAttribute(eventAttribute);
    const properties = readJson(source.getAttribute(propertiesAttribute), {});
    const active = providers.filter((provider) => provider.active);
    if (!settings.dryRun) {
      active.forEach((provider) => kinds[provider.kind].event(provider, name, properties));
    }
    const details = Object.keys(properties).length > 0 ? ` ${JSON.stringify(properties)}` : "";
    write(`event ${name}${details} → ${activeKinds()}`);
  };

  // The consent banner.
  let opener = null;
  const banners = () => Array.from(document.querySelectorAll(bannerSelector));
  const waitsForAnswer = () => !browserRefuses() && answer() === "" && providers.some((provider) => provider.afterConsent);
  const showBanners = (from) => {
    opener = from || null;
    banners().forEach((banner) => {
      banner.hidden = false;
    });
    if (opener) {
      const first = banners()[0];
      const button = first && first.querySelector(`[${answerAttribute}]`);
      if (button) {
        button.focus();
      }
    }
  };
  const hideBanners = () => {
    banners().forEach((banner) => {
      banner.hidden = true;
    });
    if (opener) {
      opener.focus();
      opener = null;
    }
  };

  // decide keeps the visitor's answer and acts on it at once. Scripts
  // already loaded cannot be taken back: a refusal tells each of them to
  // stop.
  const decide = (value) => {
    keep(value);
    write(`consent ${value}`);
    const refused = value === denied;
    try {
      if (refused) {
        localStorage.setItem("plausible_ignore", "true");
        localStorage.setItem("umami.disabled", "1");
      } else {
        localStorage.removeItem("plausible_ignore");
        localStorage.removeItem("umami.disabled");
      }
    } catch {}
    if (window.gtag && providers.some((provider) => provider.active && provider.kind === "google-analytics")) {
      window.gtag("consent", "update", googleConsent(value));
    }
    if (refused) {
      providers.forEach((provider) => {
        provider.active = false;
      });
    }
    hideBanners();
    start();
  };

  document.addEventListener("click", (event) => {
    const from = event.target.closest(openerSelector);
    if (from) {
      showBanners(from);
      return;
    }
    const answerButton = event.target.closest(`[${answerAttribute}]`);
    if (answerButton) {
      decide(answerButton.getAttribute(answerAttribute) === granted ? granted : denied);
      return;
    }
    const tracked = event.target.closest(`[${eventAttribute}]`);
    if (tracked && tracked.tagName !== "FORM") {
      send(tracked);
    }
  });
  document.addEventListener("submit", (event) => {
    if (event.target.hasAttribute(eventAttribute)) {
      send(event.target);
    }
  });

  const begin = () => {
    start();
    if (waitsForAnswer()) {
      showBanners();
    }
  };
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", begin);
  } else {
    begin();
  }
})();
