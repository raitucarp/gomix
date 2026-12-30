// Marks an avatar whose picture fails to load with data-state="error", so
// that the picture is hidden and the initials show. Pictures that failed
// before this script ran are found when the document is ready.
(() => {
  const picture = '[data-scope="avatar"][data-part="image"]';
  const fail = (element) => {
    const avatar = element.closest('[data-scope="avatar"][data-part="root"]');
    if (avatar) avatar.dataset.state = "error";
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
