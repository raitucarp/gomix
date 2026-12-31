// Grows a textarea marked data-autoresize with its content wherever CSS
// field-sizing does not already do it: in browsers without field-sizing, or
// where the stylesheet does not apply it.
(() => {
  const sizedByStyles = (textarea) => getComputedStyle(textarea).getPropertyValue("field-sizing") === "content";

  const fit = (textarea) => {
    if (sizedByStyles(textarea)) return;
    textarea.style.height = "auto";
    textarea.style.height = `${textarea.scrollHeight + textarea.offsetHeight - textarea.clientHeight}px`;
  };
  const isAutoresized = (target) => target instanceof HTMLTextAreaElement && target.hasAttribute("data-autoresize");

  document.addEventListener("input", (event) => {
    if (isAutoresized(event.target)) fit(event.target);
  });

  const fitAll = () => document.querySelectorAll("textarea[data-autoresize]").forEach(fit);
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", fitAll);
  } else {
    fitAll();
  }
  // A page the router swapped in has textareas of its own to fit.
  document.addEventListener("gomix:navigated", fitAll);
})();
