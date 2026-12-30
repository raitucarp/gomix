// Plays with a component: each select of a playground sets its attribute
// on the component on the stage, and on the parts that carry it, and the
// code beneath shows the methods of every choice that is not the default.
// A rendered playground instead swaps in the version of the component
// rendered ahead for the chosen values, kept in a template.
(() => {
  const start = (scope = document) => {
    const methodSpans = (methods) =>
      methods.flatMap((method) => {
        const dot = document.createElement("span");
        dot.className = "gomix-syntax__punctuation";
        dot.textContent = ".";
        const name = document.createElement("span");
        name.className = "gomix-syntax__name-function";
        name.textContent = method;
        const call = document.createElement("span");
        call.className = "gomix-syntax__punctuation";
        call.textContent = "()";
        return [dot, name, call];
      });

    for (const playground of scope.querySelectorAll("[data-playground]")) {
      const stage = playground.querySelector("[data-playground-stage]");
      const component = stage?.firstElementChild;
      const rendered = playground.hasAttribute("data-playground-rendered");
      const lines = playground.querySelectorAll(".gomix-syntax__line");
      const lastLine = lines[lines.length - 1];
      const clipboard = playground.querySelector("[data-scope=clipboard][data-part=root]");
      const selects = [...playground.querySelectorAll("[data-playground-axis]")].map((wrapper) => {
        const select = wrapper.matches("select") ? wrapper : wrapper.querySelector("select");
        select.dataset.playgroundAxis = wrapper.dataset.playgroundAxis;
        return select;
      });
      if (!component || !lastLine) {
        continue;
      }
      const defaults = new Map(selects.map((select) => [select, select.value]));
      const chain = document.createElement("span");
      lastLine.insertBefore(chain, lastLine.lastChild);

      const swap = () => {
        const key = selects.map((select) => select.value).join("|");
        const version = [...playground.querySelectorAll("template[data-playground-combination]")].find(
          (template) => template.dataset.playgroundCombination === key,
        );
        if (version) {
          stage.replaceChildren(version.content.cloneNode(true));
        }
      };

      const apply = (select) => {
        if (rendered) {
          swap();
          return;
        }
        const attribute = select.dataset.playgroundAxis;
        const carriers = [component, ...component.querySelectorAll(`[${attribute}]`)];
        for (const element of carriers) {
          if (select.value === "") {
            element.removeAttribute(attribute);
          } else {
            element.setAttribute(attribute, select.value);
          }
        }
      };

      const writeCode = () => {
        const methods = selects
          .filter((select) => select.value !== defaults.get(select))
          .map((select) => select.selectedOptions[0].dataset.playgroundMethod);
        chain.replaceChildren(...methodSpans(methods));
        if (clipboard) {
          clipboard.dataset.value =
            playground.dataset.playgroundSource + methods.map((method) => `.${method}()`).join("");
        }
      };

      for (const select of selects) {
        select.addEventListener("change", () => {
          apply(select);
          writeCode();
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
