// A row of one-character cells for a code. Typing a character moves to the
// next cell; Backspace clears a cell or moves back; the arrow keys, Home and
// End move between cells; pasting or autofilling a code spreads it over the
// cells from the focused one. Characters the cells do not accept are
// dropped. A hidden input submits the whole code under the cells' name.
//
// Put x-data="gomixPinInput({...})" on the root and x-bind="cell" on each
// cell. When every cell is filled the root gets data-complete and
// dispatches "pin-complete" with the code; with autoSubmit the form is
// submitted.
function gomixPinInput(options) {
  const o = Object.assign({ type: "numeric", autoSubmit: false }, options || {});
  const accepted = {
    numeric: /^[0-9]$/,
    alphabetic: /^[a-z]$/i,
    alphanumeric: /^[a-z0-9]$/i,
  }[o.type] || /^.$/u;

  return {
    values: [],
    hidden: null,

    init() {
      const cells = this.cells();
      this.values = cells.map((cell) => (accepted.test(cell.value) ? cell.value : ""));

      this.hidden = document.createElement("input");
      this.hidden.type = "hidden";
      const name = cells.length ? cells[0].name : "";
      if (name) {
        this.hidden.name = name;
        cells.forEach((cell) => cell.removeAttribute("name"));
      }
      const formId = cells.length ? cells[0].getAttribute("form") : null;
      if (formId) this.hidden.setAttribute("form", formId);
      this.$root.append(this.hidden);

      // Autofill writes a whole code into one cell, so lift the server's
      // one-character limit and split what arrives instead.
      cells.forEach((cell) => cell.removeAttribute("maxlength"));
      this.sync(false);
    },

    cell: {
      ":value"() { return this.values[this.indexOf(this.$el)] || ""; },
      ":data-filled"() { return this.values[this.indexOf(this.$el)] ? "" : null; },
      "@input"(event) { this.onInput(event); },
      "@keydown"(event) { this.onKeydown(event); },
      "@paste"(event) {
        event.preventDefault();
        this.fill(this.indexOf(event.target), event.clipboardData.getData("text"));
      },
      "@focus"(event) { event.target.select(); },
    },

    cells() {
      return [...this.$root.querySelectorAll("[data-part=input]")];
    },

    indexOf(cell) {
      return Number(cell.dataset.index);
    },

    focusCell(index) {
      const cells = this.cells();
      const cell = cells[Math.max(0, Math.min(cells.length - 1, index))];
      if (cell) {
        cell.focus();
        cell.select();
      }
    },

    onInput(event) {
      const cell = event.target;
      const index = this.indexOf(cell);
      const previous = this.values[index] || "";
      let text = cell.value;
      // Typing into a filled cell adds a character next to the old one;
      // keep the new one.
      if (text.length === 2 && previous && text.includes(previous)) {
        text = text.startsWith(previous) ? text.slice(1) : text.slice(0, 1);
      }
      if ([...text].length > 1) {
        this.fill(index, text);
        return;
      }
      if (text === "" || accepted.test(text)) {
        this.values[index] = text;
        cell.value = text;
        this.sync(true);
        if (text) this.focusCell(index + 1);
      } else {
        cell.value = previous;
      }
    },

    // fill spreads text over the cells from index, skipping characters the
    // cells do not accept, and focuses the cell after the last one filled.
    fill(index, text) {
      const characters = [...String(text).trim()].filter((character) => accepted.test(character));
      const cells = this.cells();
      let position = index;
      for (const character of characters) {
        if (position >= cells.length) break;
        this.values[position] = character;
        cells[position].value = character;
        position += 1;
      }
      cells[index].value = this.values[index] || "";
      this.sync(true);
      this.focusCell(position);
    },

    onKeydown(event) {
      const index = this.indexOf(event.target);
      const last = this.cells().length - 1;
      switch (event.key) {
        case "Backspace":
          if (this.values[index]) {
            this.values[index] = "";
            event.target.value = "";
          } else if (index > 0) {
            this.values[index - 1] = "";
            this.focusCell(index - 1);
          }
          this.sync(true);
          break;
        case "Delete":
          this.values[index] = "";
          event.target.value = "";
          this.sync(true);
          break;
        case "ArrowLeft": this.focusCell(index - 1); break;
        case "ArrowRight": this.focusCell(index + 1); break;
        case "Home": this.focusCell(0); break;
        case "End": this.focusCell(last); break;
        default: return;
      }
      event.preventDefault();
    },

    complete() {
      return this.values.length > 0 && this.values.every((value) => value !== "");
    },

    // sync updates the submitted code and the completion state, announcing
    // completion when it has just happened.
    sync(announce) {
      const wasComplete = this.$root.hasAttribute("data-complete");
      const code = this.values.join("");
      this.hidden.value = code;
      const complete = this.complete();
      this.$root.toggleAttribute("data-complete", complete);
      if (announce && complete && !wasComplete) {
        this.$root.dispatchEvent(new CustomEvent("pin-complete", { detail: { value: code }, bubbles: true }));
        if (o.autoSubmit && this.hidden.form) this.hidden.form.requestSubmit();
      }
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixPinInput", gomixPinInput));
