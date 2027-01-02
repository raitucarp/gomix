// Typesets every formula on the page with KaTeX, and those htmx swaps in.
// A formula's text is its TeX source; once typeset, it is marked so it is
// not typeset twice.
(() => {
  const typeset = (root) => {
    if (!window.katex) {
      return;
    }
    for (const formula of root.querySelectorAll("[data-math]:not([data-math-typeset])")) {
      window.katex.render(formula.textContent, formula, {
        displayMode: formula.getAttribute("data-math") === "block",
        output: "htmlAndMathml",
        throwOnError: false,
      });
      formula.setAttribute("data-math-typeset", "");
    }
  };

  typeset(document);
  document.addEventListener("htmx:after:settle", (event) => {
    typeset(event.target instanceof Element ? event.target : document);
  });
  // So does a page the router swapped in.
  document.addEventListener("gomix:navigated", (event) => {
    typeset(event.target instanceof Element ? event.target : document);
  });
})();
