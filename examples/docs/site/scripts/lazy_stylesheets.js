// Links each element's stylesheet, named by its data-lazy-stylesheet
// attribute, once the element comes near the viewport, so a page of many
// fonts downloads only those the reader scrolls to.
(() => {
  const linked = new Set();

  const link = (address) => {
    if (linked.has(address)) {
      return;
    }
    linked.add(address);
    const element = document.createElement("link");
    element.rel = "stylesheet";
    element.href = address;
    document.head.append(element);
  };

  const start = () => {
    const elements = document.querySelectorAll("[data-lazy-stylesheet]");
    if (elements.length === 0) {
      return;
    }
    if (!("IntersectionObserver" in window)) {
      for (const element of elements) {
        link(element.dataset.lazyStylesheet);
      }
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            link(entry.target.dataset.lazyStylesheet);
            observer.unobserve(entry.target);
          }
        }
      },
      { rootMargin: "400px 0px" },
    );
    for (const element of elements) {
      observer.observe(element);
    }
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
})();
