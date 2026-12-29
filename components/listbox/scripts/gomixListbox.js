// An option list: options (data-option, with data-value) inside a
// component root, one of them highlighted and announced through
// aria-activedescendant, and a selection of one value or, with multiple,
// several. Select, Combobox and Command extend it.
//
// Put x-data="gomixListbox({...})" on the root, x-bind="list" on the
// element that keeps focus while the user moves through the options,
// x-bind="option" on each option and x-bind="hiddenInputs" on the element
// holding the hidden form inputs.
function gomixListbox(options) {
  const o = Object.assign({
    multiple: false, columns: 1, orientation: "vertical", loop: false,
    typeahead: true, deselectable: false, filter: "contains",
  }, options || {});
  return {
    value: o.multiple ? [].concat(o.value ?? []) : (o.value ?? ""),
    highlighted: "",
    matches: -1,
    query: "",
    queryTimer: null,

    list: {
      ":aria-activedescendant"() { return this.activeDescendant(); },
      "@keydown"(event) { this.onListKeydown(event); },
      "@focus"() { if (!this.highlightedOption()) this.highlightSelected(); },
    },

    option: {
      ":aria-selected"() { return this.isSelected(this.$el.dataset.value) ? "true" : "false"; },
      ":data-selected"() { return this.isSelected(this.$el.dataset.value) ? "" : null; },
      ":data-highlighted"() { return this.highlighted === this.$el.dataset.value ? "" : null; },
      "@mousedown"(event) { event.preventDefault(); },
      "@pointermove"() { if (this.enabled(this.$el)) this.highlighted = this.$el.dataset.value; },
      "@click"() { this.choose(this.$el); },
    },

    hiddenInputs: {
      "x-init"() { this.$watch("value", () => this.syncInputs(this.$el)); },
    },

    init() { this.initListbox(); },

    initListbox() {
      this.$watch("value", () => this.$dispatch("gomix-value-change", { value: this.value }));
    },

    // options are the component's own options, in document order.
    options() {
      return [...this.$root.querySelectorAll("[data-option]")]
        .filter((e) => e.closest("[data-part=root]") === this.$root);
    },

    enabled(e) { return !!e && !e.matches("[aria-disabled=true], [data-disabled]"); },

    reachable(e) { return !e.closest("[hidden]"); },

    // navigable are the options the keyboard moves through.
    navigable() { return this.options().filter((e) => this.reachable(e) && this.enabled(e)); },

    optionOf(value) { return this.options().find((e) => e.dataset.value === value) || null; },

    highlightedOption() {
      const e = this.optionOf(this.highlighted);
      return e && this.reachable(e) ? e : null;
    },

    activeDescendant() {
      const e = this.highlightedOption();
      return e ? e.id : null;
    },

    labelOf(e) { return e ? (e.dataset.label || e.textContent).trim() : ""; },

    highlight(e) {
      if (!e) return;
      if (!e.id) e.id = this.$id("gomix-option");
      this.highlighted = e.dataset.value;
      e.scrollIntoView({ block: "nearest" });
    },

    highlightSelected() {
      const items = this.navigable();
      this.highlight(items.find((e) => this.isSelected(e.dataset.value)) || items[0]);
    },

    move(delta) {
      const items = this.navigable();
      if (!items.length) return;
      const index = items.indexOf(this.highlightedOption());
      if (index < 0) { this.highlightSelected(); return; }
      let next = index + delta;
      if (o.loop) next = (next + items.length) % items.length;
      this.highlight(items[Math.max(0, Math.min(items.length - 1, next))]);
    },

    first() { this.highlight(this.navigable()[0]); },

    last() { this.highlight(this.navigable().at(-1)); },

    // onListKeydown moves the highlight, chooses the highlighted option and
    // finds options by typing, following the listbox orientation and grid.
    onListKeydown(event) {
      const rtl = getComputedStyle(this.$root).direction === "rtl";
      const across = o.orientation === "horizontal" || o.columns > 1;
      const down = o.orientation === "horizontal" ? 0 : o.columns;
      const step = { ArrowDown: down, ArrowUp: -down, ArrowRight: across ? (rtl ? -1 : 1) : 0, ArrowLeft: across ? (rtl ? 1 : -1) : 0 }[event.key];
      if (step) {
        event.preventDefault();
        this.move(step);
        if (event.shiftKey && o.multiple) this.choose(this.highlightedOption());
        return;
      }
      if (event.key === "Home" || event.key === "End") {
        event.preventDefault();
        event.key === "Home" ? this.first() : this.last();
      } else if (event.key === "Enter" || (event.key === " " && !this.query)) {
        event.preventDefault();
        this.choose(this.highlightedOption());
      } else if (o.multiple && event.key === "a" && (event.ctrlKey || event.metaKey)) {
        event.preventDefault();
        this.toggleAll();
      } else if (o.typeahead && event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
        this.typeahead(event.key);
      }
    },

    typeahead(key) {
      clearTimeout(this.queryTimer);
      this.query += key.toLocaleLowerCase();
      this.queryTimer = setTimeout(() => { this.query = ""; }, 500);
      const items = this.navigable();
      const from = items.indexOf(this.highlightedOption()) + (this.query.length > 1 ? 0 : 1);
      const found = items.slice(from).concat(items.slice(0, from))
        .find((e) => this.labelOf(e).toLocaleLowerCase().startsWith(this.query));
      if (found) this.highlight(found);
      return found;
    },

    // choose selects an option the user picked, or toggles it in a
    // multiple listbox, then lets the component react through onChoose.
    choose(e) {
      if (!this.enabled(e)) return;
      const v = e.dataset.value;
      this.highlighted = v;
      if (o.multiple || (o.deselectable && this.isSelected(v))) this.toggle(v);
      else this.select(v);
      this.onChoose(e);
    },

    onChoose() {},

    // filter hides the options that do not match text, and the groups left
    // empty, and counts the matches. Modes: contains, startsWith, words.
    filter(text) {
      const query = (text || "").trim().toLocaleLowerCase();
      const words = query.split(/\s+/);
      let count = 0;
      for (const e of this.options()) {
        if (e.hasAttribute("data-create")) continue;
        const haystack = (this.labelOf(e) + " " + (e.dataset.keywords || "")).toLocaleLowerCase();
        const match = !query || (o.filter === "startsWith" ? this.labelOf(e).toLocaleLowerCase().startsWith(query)
          : o.filter === "words" ? words.every((w) => haystack.includes(w)) : haystack.includes(query));
        e.hidden = !match;
        if (match) count++;
      }
      for (const group of this.$root.querySelectorAll("[data-option-group]")) {
        group.hidden = !group.querySelector("[data-option]:not([hidden])");
      }
      this.matches = count;
      if (!this.highlightedOption()) this.highlighted = "";
      return count;
    },

    isSelected(v) { return o.multiple ? this.value.includes(v) : this.value === v; },

    hasValue() { return o.multiple ? this.value.length > 0 : this.value !== ""; },

    select(v) {
      if (!o.multiple) { this.value = v; return; }
      if (!this.value.includes(v)) this.value = [...this.value, v];
    },

    deselect(v) {
      if (o.multiple) this.value = this.value.filter((x) => x !== v);
      else if (this.value === v) this.value = "";
    },

    toggle(v) { this.isSelected(v) ? this.deselect(v) : this.select(v); },

    toggleAll() {
      const all = this.navigable().map((e) => e.dataset.value);
      this.value = all.every((v) => this.value.includes(v)) ? [] : all;
    },

    clear() { this.value = o.multiple ? [] : ""; },

    // selectedLabels are the chosen options' labels in the options' order,
    // followed by any chosen value no option has.
    selectedLabels() {
      const values = [].concat(this.value).filter((v) => v !== "");
      const listed = this.options().map((e) => e.dataset.value).filter((v) => values.includes(v));
      return [...new Set([...listed, ...values])].map((v) => this.labelOf(this.optionOf(v)) || v);
    },

    // syncInputs keeps one hidden input per selected value in box, so
    // forms submit the selection.
    syncInputs(box) {
      box.replaceChildren(...[].concat(this.value).filter((v) => v !== "").map((v) => {
        const input = document.createElement("input");
        input.type = "hidden";
        input.name = box.dataset.name;
        input.value = v;
        return input;
      }));
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixListbox", gomixListbox));
