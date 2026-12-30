// Marks the entry of the "On this page" list whose heading the reader is
// reading. A page the router swaps in has a list and headings of its own,
// so the marking starts over.
(() => {
  let observer = null;
  const start = () => {
    observer?.disconnect();
    observer = null;
    const list = document.querySelector("[data-table-of-contents]");
    if (!list || !("IntersectionObserver" in window)) {
      return;
    }
    const links = new Map();
    for (const link of list.querySelectorAll("a[href^='#']")) {
      links.set(decodeURIComponent(link.getAttribute("href").slice(1)), link);
    }
    const headings = [...links.keys()].map((id) => document.getElementById(id)).filter(Boolean);
    const mark = (id) => {
      for (const [key, link] of links) {
        if (key === id) {
          link.setAttribute("aria-current", "location");
        } else {
          link.removeAttribute("aria-current");
        }
      }
    };
    observer = new IntersectionObserver(
      (entries) => {
        const visible = entries.filter((entry) => entry.isIntersecting);
        if (visible.length > 0) {
          visible.sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
          mark(visible[0].target.id);
        }
      },
      { rootMargin: "-80px 0px -70% 0px" },
    );
    headings.forEach((heading) => observer.observe(heading));
  };
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start, { once: true });
  } else {
    start();
  }
  document.addEventListener("gomix:navigated", start);
})();
