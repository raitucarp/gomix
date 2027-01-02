// Draws every diagram on the page, and those htmx swaps in: Mermaid
// source with Mermaid, DOT source with Graphviz (Viz.js). Each library is
// loaded from the address in the page's diagram settings when the first
// diagram that needs it appears. Mermaid diagrams redraw in Mermaid's dark
// theme when the colour scheme changes; themed DOT graphs follow it
// through the stylesheet.
(() => {
  const settingsElement = document.querySelector("[data-diagram-settings]");
  if (!settingsElement) {
    return;
  }
  const settings = JSON.parse(settingsElement.textContent);
  let mermaidLibrary;
  let graphviz;

  const dark = () => {
    const chosen = document.documentElement.getAttribute("data-color-scheme");
    return chosen ? chosen === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
  };

  const mermaid = async () => {
    mermaidLibrary ??= import(settings.mermaid).then((loaded) => loaded.default);
    const loaded = await mermaidLibrary;
    loaded.initialize({ startOnLoad: false, theme: dark() ? "dark" : "default", securityLevel: "strict" });
    return loaded;
  };

  const drawMermaid = async (diagrams) => {
    if (diagrams.length === 0) {
      return;
    }
    for (const diagram of diagrams) {
      diagram.dataset.diagramSource ??= diagram.textContent;
      diagram.textContent = diagram.dataset.diagramSource;
      diagram.removeAttribute("data-processed");
    }
    await (await mermaid()).run({ nodes: diagrams, suppressErrors: true });
    for (const diagram of diagrams) {
      diagram.setAttribute("data-diagram-drawn", "");
    }
  };

  const drawDot = async (graphs) => {
    if (graphs.length === 0) {
      return;
    }
    graphviz ??= import(settings.graphviz).then((loaded) => loaded.instance());
    const viz = await graphviz;
    for (const graph of graphs) {
      try {
        const drawing = viz.renderSVGElement(graph.textContent, { engine: graph.getAttribute("data-diagram-engine") || "dot" });
        graph.replaceChildren(drawing);
        graph.setAttribute("data-diagram-drawn", "");
      } catch (error) {
        graph.setAttribute("data-diagram-error", String(error.message || error));
      }
    }
  };

  const drawWithin = (root) => {
    const waiting = (language) => [...root.querySelectorAll(`[data-diagram="${language}"]:not([data-diagram-drawn])`)];
    drawMermaid(waiting("mermaid"));
    drawDot(waiting("dot"));
  };

  const redraw = () => drawMermaid([...document.querySelectorAll('[data-diagram="mermaid"][data-diagram-drawn]')]);

  drawWithin(document);
  document.addEventListener("htmx:after:settle", (event) => {
    drawWithin(event.target instanceof Element ? event.target : document);
  });
  // So does a page the router swapped in.
  document.addEventListener("gomix:navigated", (event) => {
    drawWithin(event.target instanceof Element ? event.target : document);
  });
  new MutationObserver(redraw).observe(document.documentElement, { attributes: true, attributeFilter: ["data-color-scheme"] });
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", redraw);
})();
