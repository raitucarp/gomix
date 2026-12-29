// A select built on a native select element, which always holds the value
// and submits it. Where the browser can style its picker (appearance:
// base-select) and only one value is chosen, the native select is used as
// it is. Elsewhere, or with multiple values or rich options, a button and a
// popover listbox drawn from the same items take its place and keep it in
// sync (the select-only combobox pattern: focus stays on the button and the
// highlighted option is announced through aria-activedescendant).
//
// Put x-data="gomixSelect({...})" on the root and x-bind="native",
// "trigger", "valueText", "clearTrigger", "content" and "option" on the
// parts.
function gomixSelect(options) {
  const o = options || {};
  return Object.assign(gomixListbox(Object.assign({ loop: false }, o)), {
    open: false,
    custom: false,
    keyboard: false,
    syncing: false,

    init() {
      this.custom = !!(o.multiple || o.custom) || !CSS.supports("appearance", "base-select");
      this.$root.dataset.mode = this.custom ? "custom" : "native";
      this.initListbox();
      this.$watch("value", () => this.syncNative());
    },

    native: {
      "@change"(event) {
        if (this.syncing) return;
        const select = event.target;
        this.value = o.multiple ? [...select.selectedOptions].map((e) => e.value) : select.value;
      },
    },

    trigger: {
      ":aria-expanded"() { return this.open ? "true" : "false"; },
      ":aria-activedescendant"() { return this.open ? this.activeDescendant() : null; },
      "@keydown"(event) { this.onTriggerKeydown(event); },
      // The click a key press may cause comes right after the key is
      // released; after that, clicks are the mouse's again.
      "@keyup"() { requestAnimationFrame(() => { this.keyboard = false; }); },
      "@click"() {
        if (this.keyboard) { this.keyboard = false; return; }
        this.open ? this.hide() : this.show();
      },
      "@blur"() { this.hide(); },
    },

    valueText: {
      "x-text"() { return this.selectedLabels().join(", ") || this.$el.dataset.placeholder || ""; },
      ":data-placeholder-shown"() { return this.hasValue() ? null : ""; },
    },

    clearTrigger: {
      ":hidden"() { return !this.hasValue(); },
      "@click"() {
        this.clear();
        (this.custom ? this.triggerElement() : this.nativeElement()).focus();
      },
    },

    content: {
      "@mousedown"(event) { event.preventDefault(); },
      "@click.outside"(event) { if (!this.$root.contains(event.target)) this.hide(); },
    },

    nativeElement() { return this.$root.querySelector("select"); },

    triggerElement() { return this.$root.querySelector("[data-part=trigger]"); },

    contentElement() { return this.$root.querySelector("[data-part=content]"); },

    show() {
      if (this.open || this.nativeElement().disabled) return;
      this.contentElement().showPopover();
      this.open = true;
      this.highlightSelected();
    },

    hide() {
      if (!this.open) return;
      this.contentElement().hidePopover();
      this.open = false;
    },

    onChoose() {
      if (!o.multiple) this.hide();
    },

    syncNative() {
      const select = this.nativeElement();
      for (const option of select.options) option.selected = this.isSelected(option.value);
      if (!this.hasValue() && !o.multiple) select.value = "";
      this.syncing = true;
      select.dispatchEvent(new Event("change", { bubbles: true }));
      this.syncing = false;
    },

    onTriggerKeydown(event) {
      const key = event.key;
      if (key === "Enter" || key === " ") this.keyboard = true;
      if (!this.open) {
        if (["ArrowDown", "ArrowUp", "Enter", " "].includes(key)) {
          event.preventDefault();
          this.show();
          if (key === "ArrowUp" && !this.hasValue()) this.last();
        } else if (key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey && !o.multiple) {
          const found = this.typeahead(key);
          if (found) this.choose(found);
        }
        return;
      }
      if (key === "Escape" || key === "Tab" || (key === "ArrowUp" && event.altKey)) {
        if (key !== "Tab") event.preventDefault();
        this.hide();
        return;
      }
      this.onListKeydown(event);
    },
  });
}

document.addEventListener("alpine:init", () => Alpine.data("gomixSelect", gomixSelect));
