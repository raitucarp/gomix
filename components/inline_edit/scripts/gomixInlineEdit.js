// Text that turns into a field when edited. The preview shows the saved
// text (or the placeholder); activating it (by focus, click or double
// click, or with the edit button) shows the field. Enter saves, Escape
// discards, and leaving the field saves unless focus moves to the
// inline edit's own buttons. The field keeps the saved text, so it submits
// with the form.
//
// Put x-data="gomixInlineEdit({...})" on the root and x-bind="<part>" on the
// preview, the field and the buttons. The preview and the buttons carry the
// hidden attribute until this script runs; the field shows without it.
// The root dispatches "inline-edit-submit" and "inline-edit-cancel".
function gomixInlineEdit(options) {
  const o = Object.assign({ activation: "focus", submit: "both", placeholder: "", editing: false }, options || {});
  const submitsOn = (event) => o.submit === "both" || o.submit === event;

  return {
    editing: o.editing,
    value: "",
    draft: "",

    init() {
      const field = this.fieldElement();
      this.value = field ? field.value : "";
      this.draft = this.value;
    },

    fieldElement() {
      return this.$root.querySelector("[data-part=input], [data-part=textarea]");
    },

    locked() {
      const field = this.fieldElement();
      return !field || field.disabled || field.readOnly;
    },

    edit() {
      if (this.editing || this.locked()) return;
      this.draft = this.value;
      this.editing = true;
      this.$nextTick(() => {
        const field = this.fieldElement();
        field.focus();
        field.select();
      });
    },

    submit() {
      if (!this.editing) return;
      this.value = this.draft;
      this.editing = false;
      this.$root.dispatchEvent(new CustomEvent("inline-edit-submit", { detail: { value: this.value }, bubbles: true }));
      this.refocus();
    },

    cancel() {
      if (!this.editing) return;
      this.draft = this.value;
      this.editing = false;
      this.$root.dispatchEvent(new CustomEvent("inline-edit-cancel", { detail: { value: this.value }, bubbles: true }));
      this.refocus();
    },

    // refocus returns focus from the hidden field to the preview, unless
    // focus already went elsewhere.
    refocus() {
      this.$nextTick(() => {
        if (document.activeElement && document.activeElement !== document.body && !this.$root.contains(document.activeElement)) return;
        const target = this.$root.querySelector("[data-part=edit-trigger]:not([hidden])") ||
          this.$root.querySelector("[data-part=preview]");
        if (target && o.activation !== "focus") target.focus();
      });
    },

    preview: {
      ":hidden"() { return this.editing; },
      ":tabindex"() { return this.locked() || o.activation === "none" ? null : "0"; },
      ":data-placeholder-shown"() { return this.value ? null : ""; },
      "x-text"() { return this.value || o.placeholder; },
      "@focus"() { if (o.activation === "focus") this.edit(); },
      "@click"() { if (o.activation === "click") this.edit(); },
      "@dblclick"() { if (o.activation === "dblclick") this.edit(); },
      "@keydown"(event) {
        if (event.key === "Enter" || (event.key === " " && o.activation !== "none")) {
          event.preventDefault();
          this.edit();
        }
      },
    },

    field: {
      ":hidden"() { return !this.editing; },
      ":value"() { return this.draft; },
      "@input"(event) { this.draft = event.target.value; },
      "@keydown"(event) {
        const textarea = event.target.tagName === "TEXTAREA";
        if (event.key === "Escape") {
          event.preventDefault();
          this.cancel();
        } else if (event.key === "Enter" && submitsOn("enter") && (!textarea || event.ctrlKey || event.metaKey)) {
          event.preventDefault();
          this.submit();
        }
      },
      "@blur"(event) {
        if (!submitsOn("blur") || this.$root.contains(event.relatedTarget)) return;
        this.submit();
      },
    },

    editTrigger: {
      ":hidden"() { return this.editing; },
      "@click"() { this.edit(); },
    },

    submitTrigger: {
      ":hidden"() { return !this.editing; },
      "@click"() { this.submit(); },
    },

    cancelTrigger: {
      ":hidden"() { return !this.editing; },
      "@click"() { this.cancel(); },
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixInlineEdit", gomixInlineEdit));
