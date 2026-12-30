// Sizes a template's frame: each button gives it the width it names, or
// the whole width, and is marked pressed while it is the one in effect.
(() => {
  const start = (scope = document) => {
    for (const preview of scope.querySelectorAll("[data-template-preview]")) {
      const frame = preview.querySelector("iframe");
      const buttons = [...preview.querySelectorAll("[data-template-width]")];
      for (const button of buttons) {
        button.addEventListener("click", () => {
          frame.style.maxWidth = button.dataset.templateWidth || "";
          for (const other of buttons) {
            other.setAttribute("aria-pressed", String(other === button));
          }
        });
      }
    }
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", () => start());
  } else {
    start();
  }
  // A page the router swaps in brings its own.
  document.addEventListener("gomix:navigated", (event) => start(event.target));
})();
