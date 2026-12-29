// A text input with a popover list of suggestions (the WAI-ARIA combobox
// pattern with list autocomplete): typing filters the options, the arrow
// keys move a highlight announced through aria-activedescendant while focus
// stays in the input, and Enter chooses. An optional "create" option offers
// the typed text as a new value. With remote set, the options come from the
// server (htmx swaps them into the list) and are not filtered here.
//
// Put x-data="gomixCombobox({...})" on the root and x-bind="input",
// "trigger", "clearTrigger", "content", "option", "empty", "create",
// "createText" and "hiddenInputs" on the parts.
function gomixCombobox(options) {
  const o = Object.assign({ filter: "contains" }, options || {});
  return Object.assign(gomixListbox(Object.assign({}, o, { typeahead: false, multiple: false })), {
    open: false,
    text: "",

    init() {
      this.text = this.inputElement().value;
      this.initListbox();
    },

    input: {
      ":aria-expanded"() { return this.open ? "true" : "false"; },
      ":aria-activedescendant"() { return this.open ? this.activeDescendant() : null; },
      "@input"(event) {
        this.text = event.target.value;
        if (!o.remote) this.filter(this.text);
        this.highlighted = "";
        this.show();
        if (this.text) this.first();
      },
      "@keydown"(event) { this.onInputKeydown(event); },
      "@click"() { if (o.openOnClick) this.show(); },
      "@blur"() { this.hide(); this.restoreText(); },
    },

    trigger: {
      ":aria-expanded"() { return this.open ? "true" : "false"; },
      "@mousedown"(event) { event.preventDefault(); },
      "@click"() {
        this.inputElement().focus();
        this.open ? this.hide() : this.show();
      },
    },

    clearTrigger: {
      ":hidden"() { return !this.text && !this.hasValue(); },
      "@mousedown"(event) { event.preventDefault(); },
      "@click"() {
        this.reset();
        this.inputElement().focus();
      },
    },

    content: {
      "@mousedown"(event) { event.preventDefault(); },
      "@htmx:after-swap"() {
        this.matches = this.options().filter((e) => !e.hasAttribute("data-create")).length;
        this.highlighted = "";
        this.first();
      },
    },

    empty: {
      ":hidden"() { return this.matches !== 0 || this.canCreate(); },
    },

    create: {
      ":hidden"() { return !this.canCreate(); },
      ":data-value"() { return this.text.trim(); },
      ":data-label"() { return this.text.trim(); },
    },

    createText: {
      "x-text"() { return this.text.trim(); },
    },

    inputElement() { return this.$root.querySelector("[data-part=input]"); },

    contentElement() { return this.$root.querySelector("[data-part=content]"); },

    // canCreate reports whether the typed text can become a new value: it
    // is allowed, not empty and not already an option's label.
    canCreate() {
      const text = this.text.trim().toLocaleLowerCase();
      return !!o.creatable && text !== "" &&
        !this.options().some((e) => !e.hasAttribute("data-create") && this.labelOf(e).toLocaleLowerCase() === text);
    },

    // reset clears the value and the typed text.
    reset() {
      this.clear();
      this.text = "";
      this.inputElement().value = "";
      if (!o.remote) this.filter("");
    },

    show() {
      if (this.open || this.inputElement().disabled || this.inputElement().readOnly) return;
      this.contentElement().showPopover();
      this.open = true;
    },

    hide() {
      if (!this.open) return;
      this.contentElement().hidePopover();
      this.open = false;
    },

    // restoreText puts the chosen option's label back in the input when
    // the user leaves it with text that chose nothing.
    restoreText() {
      if (o.allowCustomValue) return;
      const label = this.selectedLabels()[0] || "";
      if (this.text !== label) {
        this.text = label;
        this.inputElement().value = label;
        if (!o.remote) this.filter("");
      }
    },

    onChoose(e) {
      const label = this.labelOf(e);
      if (e.hasAttribute("data-create")) this.$dispatch("gomix-create", { value: this.value });
      this.text = label;
      this.inputElement().value = label;
      if (!o.remote) this.filter("");
      this.hide();
    },

    onInputKeydown(event) {
      const key = event.key;
      if (key === "ArrowDown" || key === "ArrowUp") {
        event.preventDefault();
        if (!this.open) {
          this.show();
          if (event.altKey) return;
          if (!this.highlightedOption()) { key === "ArrowDown" ? this.highlightSelected() : this.last(); return; }
        }
        this.move(key === "ArrowDown" ? 1 : -1);
      } else if (key === "Enter") {
        if (this.open && this.highlightedOption()) {
          event.preventDefault();
          this.choose(this.highlightedOption());
        }
      } else if (key === "Escape") {
        event.preventDefault();
        if (this.open) this.hide();
        else this.reset();
      } else if (key === "Tab") {
        this.hide();
      }
    },
  });
}

document.addEventListener("alpine:init", () => Alpine.data("gomixCombobox", gomixCombobox));
