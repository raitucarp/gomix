// Marks an image whose picture fails to load with data-state="error", so
// that its fallback shows. Pictures that failed before this script ran are
// found when the document is ready.
(() => {
  const picture = '[data-scope="image"][data-part="image"]';
  const fail = (element) => {
    const frame = element.closest('[data-scope="image"][data-part="root"]');
    if (frame) frame.dataset.state = "error";
  };
  document.addEventListener("error", (event) => {
    if (event.target instanceof Element && event.target.matches(picture)) fail(event.target);
  }, true);
  const check = () => document.querySelectorAll(picture).forEach((element) => {
    if (element.complete && element.naturalWidth === 0 && element.currentSrc) fail(element);
  });
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", check);
  else check();
  // A page the router swapped in may hold pictures that already failed.
  document.addEventListener("gomix:navigated", check);
})();
