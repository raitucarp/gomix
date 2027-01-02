// Draws every map on the page with MapLibre, from the JSON description
// beside it, and those htmx swaps in. Each marker is a pin named by its
// label, reached with Tab, whose popup shows the content the server
// rendered in the map's list of places.
(() => {
  const maps = new Map();

  const dark = () => {
    const chosen = document.documentElement.getAttribute("data-color-scheme");
    return chosen ? chosen === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
  };

  const pinColour = () =>
    getComputedStyle(document.documentElement).getPropertyValue(`--color-cyan-${dark() ? "dark-" : ""}700`).trim() ||
    (dark() ? "#7dd3fc" : "#0891b2");

  const draw = (figure) => {
    const source = figure.querySelector("[data-map-description]");
    const canvas = figure.querySelector("[data-map-canvas]");
    if (!window.maplibregl || !source || !canvas || maps.has(figure)) {
      return;
    }
    const description = JSON.parse(source.textContent);
    const map = new window.maplibregl.Map({
      container: canvas,
      style: description.style,
      center: description.center,
      zoom: description.zoom,
    });
    map.addControl(new window.maplibregl.NavigationControl(), "top-right");

    (description.markers || []).forEach((described, index) => {
      const marker = new window.maplibregl.Marker({ color: pinColour() }).setLngLat(described.position);
      const pin = marker.getElement();
      pin.setAttribute("aria-label", described.label);
      pin.setAttribute("title", described.label);
      const content = figure.querySelector(`[data-map-place="${index}"] [data-map-popup]`);
      if (described.popup && content) {
        const popup = new window.maplibregl.Popup({ offset: 25 }).setDOMContent(content.cloneNode(true));
        marker.setPopup(popup);
        pin.setAttribute("role", "button");
      }
      marker.addTo(map);
    });

    maps.set(figure, map);
    figure.setAttribute("data-map-drawn", "");
  };

  const drawAll = (root) => {
    for (const figure of root.querySelectorAll("[data-map]")) {
      draw(figure);
    }
    // Maps that left the page let go of their resources.
    for (const [figure, map] of maps) {
      if (!figure.isConnected) {
        map.remove();
        maps.delete(figure);
      }
    }
  };

  drawAll(document);
  document.addEventListener("htmx:after:settle", (event) => {
    drawAll(event.target instanceof Element ? event.target : document);
  });
  // So does a page the router swapped in.
  document.addEventListener("gomix:navigated", (event) => {
    drawAll(event.target instanceof Element ? event.target : document);
  });
})();
