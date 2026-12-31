// A field that turns text into tags. Enter, the delimiter or pasting adds
// the typed text as tags, after checking the pattern, duplicates and the
// maximum; leaving the field adds what is left. In the empty field
// Backspace selects the last tag and a second press deletes it; the arrow
// keys move the selection, Delete removes the selected tag and Escape
// clears the selection. A live region announces each change.
//
// The tags are elements: those the server rendered, and copies of the
// item template for new ones, each with a hidden input that submits its
// value. Put x-data="gomixTagsInput({...})" on the root and
// x-bind="<part>" on the control, the text input and each delete button.
// The root dispatches "tags-change" with the tags.
function gomixTagsInput(options) {
  const o = Object.assign({ delimiter: ",", max: 0, pattern: "", allowDuplicates: false }, options || {});
  const accepted = o.pattern ? new RegExp(`^(?:${o.pattern})$`, "u") : null;

  // root is the component's root element. Alpine finds $root from the
  // element a handler runs on, so once a delete button has removed its own
  // item, $root is gone; this keeps the root for the rest of that handler.
  let root;

  return {
    name: "",
    highlighted: null,
    invalid: false,
    message: "",

    init() {
      root = this.$root;
      const field = this.field();
      this.name = field.name;
      field.removeAttribute("name");
      this.invalid = root.hasAttribute("data-invalid");
    },

    // markInvalid marks the text box and the root as holding rejected text.
    markInvalid(invalid) {
      this.invalid = invalid;
      root.toggleAttribute("data-invalid", invalid);
    },

    field() {
      return root.querySelector("[data-part=input]");
    },

    items() {
      return [...root.querySelectorAll("[data-part=control] > [data-part=item]")];
    },

    tags() {
      return this.items().map((item) => item.dataset.value);
    },

    locked() {
      const field = this.field();
      return field.disabled || field.readOnly;
    },

    control: {
      "@click"(event) { if (event.target === this.$el) this.field().focus(); },
    },

    input: {
      ":aria-invalid"() { return this.invalid ? "true" : null; },
      "@keydown"(event) { this.onKeydown(event); },
      "@input"() {
        this.markInvalid(false);
        this.highlight(null);
        const field = this.field();
        if (o.delimiter && field.value.includes(o.delimiter)) this.addText(field);
      },
      "@paste"(event) {
        event.preventDefault();
        const field = this.field();
        field.value += event.clipboardData.getData("text");
        this.addText(field, true);
      },
      "@blur"() { if (this.field().value.trim()) this.addText(this.field(), true); },
    },

    deleteTrigger: {
      ":hidden"() { return false; },
      ":disabled"() { return this.locked(); },
      "@click"() { this.remove(this.$el.closest("[data-part=item]")); },
    },

    onKeydown(event) {
      const field = event.target;
      const atStart = field.selectionStart === 0 && field.selectionEnd === 0;
      const items = this.items();
      const index = items.indexOf(this.highlighted);
      switch (event.key) {
        case "Enter":
          if (!field.value.trim()) return;
          this.addText(field, true);
          break;
        case "Backspace":
          if (!atStart) return;
          if (this.highlighted) this.remove(this.highlighted);
          else this.highlight(items.at(-1) || null);
          break;
        case "Delete":
          if (!this.highlighted) return;
          this.remove(this.highlighted);
          break;
        case "ArrowLeft":
          if (!atStart || !items.length) return;
          this.highlight(index < 0 ? items.at(-1) : items[Math.max(0, index - 1)]);
          break;
        case "ArrowRight":
          if (index < 0) return;
          this.highlight(items[index + 1] || null);
          break;
        case "Escape":
          if (!this.highlighted) return;
          this.highlight(null);
          break;
        default:
          return;
      }
      event.preventDefault();
    },

    highlight(item) {
      this.items().forEach((each) => each.toggleAttribute("data-highlighted", each === item));
      this.highlighted = item;
    },

    // addText adds the tags in a field's text. Without all, the text after
    // the last delimiter stays in the field, still being typed.
    addText(field, all) {
      const pieces = field.value.split(o.delimiter && !all ? o.delimiter : new RegExp(`[${(o.delimiter || ",").replace(/[\]\\^-]/g, "\\$&")}\\n]`));
      const rest = all ? "" : pieces.pop();
      const rejected = pieces.map((piece) => piece.trim()).filter((piece) => piece && !this.add(piece));
      field.value = [...rejected, rest].filter(Boolean).join(o.delimiter || ",");
      if (rejected.length) this.markInvalid(true);
    },

    // add adds one tag, reporting whether it was accepted.
    add(text) {
      if (this.locked()) return false;
      const tags = this.tags();
      if (o.max && tags.length >= o.max) return this.announce(this.$gomixSay("at-most-tags", { count: o.max })), false;
      if (accepted && !accepted.test(text)) return this.announce(this.$gomixSay("not-valid", { name: text })), false;
      if (!o.allowDuplicates && tags.includes(text)) return this.announce(this.$gomixSay("already-added", { name: text })), false;

      const template = root.querySelector("template[data-part=item-template]");
      const item = template.content.firstElementChild.cloneNode(true);
      item.dataset.value = text;
      item.querySelector("[data-part=item-text]").textContent = text;
      const value = item.querySelector("[data-part=item-value]");
      value.value = text;
      if (this.name) value.name = this.name;
      const remove = item.querySelector("[data-part=item-delete-trigger]");
      remove.setAttribute("aria-label", this.$gomixSay("remove-item", { name: text }));
      this.field().before(item);
      this.changed(this.$gomixSay("item-added", { name: text }));
      return true;
    },

    remove(item) {
      if (!item || this.locked()) return;
      const text = item.dataset.value;
      item.remove();
      this.highlighted = null;
      this.field().focus();
      this.changed(this.$gomixSay("item-removed", { name: text }));
    },

    changed(message) {
      this.announce(message);
      root.dispatchEvent(new CustomEvent("tags-change", { detail: { value: this.tags() }, bubbles: true }));
    },

    announce(message) {
      const region = root.querySelector("[data-part=live-region]");
      if (region) region.textContent = message;
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixTagsInput", gomixTagsInput));
