// Draws every chart on the page with Chart.js, from the JSON description
// beside its canvas, and those htmx swaps in. Colours come from the
// theme's palette and tokens; charts redraw when the colour scheme
// changes.
(() => {
  const cycle = ["cyan", "violet", "pink", "amber", "grass", "iris", "orange", "teal", "crimson", "sky"];
  const charts = new Map();

  const dark = () => {
    const chosen = document.documentElement.getAttribute("data-color-scheme");
    return chosen ? chosen === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
  };

  const variable = (name, fallback) =>
    getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback;

  const hue = (name, step) =>
    variable(`--color-${name}-${dark() ? "dark-" : ""}${step}`, dark() ? "#7dd3fc" : "#0891b2");

  const translucent = (colour, alpha) => {
    const value = colour.replace("#", "");
    if (value.length !== 6) {
      return colour;
    }
    const [red, green, blue] = [0, 2, 4].map((at) => parseInt(value.slice(at, at + 2), 16));
    return `rgba(${red}, ${green}, ${blue}, ${alpha})`;
  };

  const sliced = (kind) => kind === "pie" || kind === "doughnut" || kind === "polarArea";

  const configuration = (description) => {
    const kind = description.kind === "area" ? "line" : description.kind;
    const ink = variable("--gomix-ink-soft", dark() ? "#b4b4b4" : "#646464");
    const edge = variable("--gomix-edge-faint", dark() ? "#2e2e2e" : "#e8e8e8");
    const format = (value) => `${description.prefix || ""}${Number(value).toLocaleString()}${description.suffix || ""}`;

    const datasets = description.series.map((series, index) => {
      const name = series.hue || cycle[index % cycle.length];
      const colour = hue(name, 700);
      const dataset = {
        label: series.name,
        data: series.points || series.values,
        borderColor: colour,
        backgroundColor: translucent(colour, kind === "bar" ? 0.85 : 0.25),
        borderWidth: 2,
        borderDash: series.dashed ? [6, 4] : undefined,
        fill: description.kind === "area" ? (description.stacked && index > 0 ? "-1" : "origin") : false,
        tension: description.smooth ? 0.4 : 0,
        pointRadius: kind === "scatter" ? 4 : 2,
        borderRadius: kind === "bar" ? 4 : 0,
      };
      if (sliced(kind)) {
        const colours = (series.values || []).map((_, slice) => hue(cycle[slice % cycle.length], 700));
        dataset.backgroundColor = colours.map((slice) => translucent(slice, kind === "polarArea" ? 0.6 : 0.9));
        dataset.borderColor = variable("--gomix-surface", dark() ? "#111113" : "#ffffff");
      }
      return dataset;
    });

    const many = datasets.length > 1 || sliced(kind);
    const legend = description.legend || (many ? "top" : "hidden");
    const axis = (stacked, isValue) => ({
      stacked,
      grid: { color: edge },
      border: { color: edge },
      ticks: { color: ink, callback: isValue ? format : undefined },
      min: isValue ? description.minimum : undefined,
      max: isValue ? description.maximum : undefined,
    });

    const scales = {};
    if (kind === "radar") {
      scales.r = { grid: { color: edge }, angleLines: { color: edge }, pointLabels: { color: ink }, ticks: { color: ink, backdropColor: "transparent", callback: format } };
    } else if (kind === "polarArea") {
      scales.r = { grid: { color: edge }, ticks: { color: ink, backdropColor: "transparent", callback: format } };
    } else if (!sliced(kind)) {
      const along = kind === "scatter" ? axis(false, false) : { ...axis(description.stacked, false), ticks: { color: ink } };
      const up = axis(description.stacked, true);
      Object.assign(scales, description.horizontal ? { x: up, y: along } : { x: along, y: up });
    }

    return {
      type: kind,
      data: { labels: description.labels, datasets },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        indexAxis: description.horizontal ? "y" : "x",
        animation: matchMedia("(prefers-reduced-motion: reduce)").matches ? false : undefined,
        cutout: kind === "doughnut" ? "62%" : undefined,
        scales,
        plugins: {
          legend: { display: legend !== "hidden", position: legend === "hidden" ? "top" : legend, labels: { color: ink, usePointStyle: true } },
          title: { display: Boolean(description.title), text: description.title, color: variable("--gomix-ink", dark() ? "#eeeeee" : "#202020"), font: { size: 15, weight: "600" } },
          tooltip: { callbacks: { label: (item) => `${item.dataset.label}: ${format(item.parsed.y ?? item.parsed.r ?? item.parsed)}` } },
        },
      },
    };
  };

  const draw = (figure) => {
    const source = figure.querySelector("[data-chart-description]");
    const canvas = figure.querySelector("canvas");
    if (!window.Chart || !source || !canvas) {
      return;
    }
    charts.get(figure)?.destroy();
    charts.set(figure, new window.Chart(canvas, configuration(JSON.parse(source.textContent))));
    figure.setAttribute("data-chart-drawn", "");
  };

  const drawAll = (root) => {
    for (const figure of root.querySelectorAll("[data-chart]")) {
      draw(figure);
    }
  };

  const redraw = () => {
    for (const figure of charts.keys()) {
      if (figure.isConnected) {
        draw(figure);
      } else {
        charts.get(figure).destroy();
        charts.delete(figure);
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
  new MutationObserver(redraw).observe(document.documentElement, { attributes: true, attributeFilter: ["data-color-scheme"] });
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", redraw);
})();
