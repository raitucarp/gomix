// Starts motion entrances as elements scroll into view, and moves the
// spotlight backdrop with the pointer. Without this script, or for readers
// who ask for reduced motion, elements show without moving.
(() => {
  const root = document.documentElement;
  if (!("IntersectionObserver" in window) || matchMedia("(prefers-reduced-motion: reduce)").matches) {
    return;
  }
  root.setAttribute("data-motion", "ready");

  const timings = [
    ["data-motion-delay", "--gomix-motion-delay"],
    ["data-motion-duration", "--gomix-motion-duration"],
    ["data-motion-stagger", "--gomix-motion-stagger"],
  ];

  const observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        const element = entry.target;
        const repeats = element.hasAttribute("data-motion-repeat");
        if (entry.isIntersecting) {
          element.setAttribute("data-motion-state", "shown");
          if (!repeats) {
            observer.unobserve(element);
          }
        } else if (repeats) {
          element.removeAttribute("data-motion-state");
        }
      }
    },
    { threshold: 0.12, rootMargin: "0px 0px -6% 0px" },
  );

  const prepare = (scope) => {
    for (const element of scope.querySelectorAll("[data-motion-entrance]:not([data-motion-state])")) {
      for (const [attribute, property] of timings) {
        const value = element.getAttribute(attribute);
        if (value) {
          element.style.setProperty(property, value + "ms");
        }
      }
      if (element.hasAttribute("data-motion-stagger")) {
        Array.from(element.children).forEach((child, index) => child.style.setProperty("--gomix-motion-order", index));
      }
      observer.observe(element);
    }
  };

  const follow = (event) => {
    const element = event.target instanceof Element && event.target.closest('[data-motion-backdrop="spotlight"]');
    if (!element) {
      return;
    }
    const box = element.getBoundingClientRect();
    element.style.setProperty("--gomix-motion-pointer-x", event.clientX - box.left + "px");
    element.style.setProperty("--gomix-motion-pointer-y", event.clientY - box.top + "px");
  };

  const start = () => {
    prepare(document);
    document.addEventListener("pointermove", follow, { passive: true });
    // Content swapped in later, such as by htmx, gets its entrances too.
    document.addEventListener("htmx:after:settle", (event) => prepare(event.target));
    // So does a page the router swapped in.
    document.addEventListener("gomix:navigated", (event) => prepare(event.target));
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start, { once: true });
  } else {
    start();
  }
})();
