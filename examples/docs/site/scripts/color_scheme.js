// Applies the reader's colour scheme before the page paints, and switches
// it when they press a colour scheme toggle. The choice is remembered;
// until they make one, the page follows their system setting.
(() => {
  const key = "gomix-color-scheme";
  const root = document.documentElement;
  const system = matchMedia("(prefers-color-scheme: dark)");

  const chosen = () => {
    try {
      return localStorage.getItem(key);
    } catch {
      return null;
    }
  };

  const apply = () => {
    const scheme = chosen() || (system.matches ? "dark" : "light");
    root.setAttribute("data-color-scheme", scheme);
    for (const toggle of document.querySelectorAll("[data-color-scheme-toggle]")) {
      toggle.setAttribute("aria-pressed", String(scheme === "dark"));
    }
  };

  apply();
  system.addEventListener("change", apply);
  document.addEventListener("DOMContentLoaded", apply);
  document.addEventListener("click", (event) => {
    const toggle = event.target instanceof Element && event.target.closest("[data-color-scheme-toggle]");
    if (!toggle) {
      return;
    }
    const next = root.getAttribute("data-color-scheme") === "dark" ? "light" : "dark";
    try {
      localStorage.setItem(key, next);
    } catch {
      // Without storage the choice lasts until the page changes.
    }
    root.setAttribute("data-color-scheme", next);
    apply();
  });
})();
