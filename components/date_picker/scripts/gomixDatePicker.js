// A date picker: segmented date inputs to type a date, or a range's start
// and end, and a popover calendar to pick it, kept in step. Typing a full
// date shows it in the calendar; picking in the calendar fills the inputs
// and closes the popover, and so do the preset buttons. The value is a
// date (2026-03-05) or a range as an ISO 8601 interval
// (2026-03-05/2026-03-09), kept in a hidden input and announced with a
// gomix-value-change event from the root.
//
// Put x-data="gomixDatePicker({...})" and x-bind="root" on the root,
// x-bind="content" on the popover, x-bind="preset" on each preset button
// and x-bind="hiddenInput" on the hidden input.
function gomixDatePicker(options) {
  const o = Object.assign({ range: false }, options || {});
  return {
    value: o.range ? [0, 1].map((i) => [].concat(o.value ?? [])[i] || "") : (o.value ?? ""),

    root: {
      "@gomix-value-change"(event) {
        if (event.target === this.$root) return;
        event.stopPropagation();
        if (event.target.closest("[data-scope=calendar]")) this.fromCalendar(event.detail.value);
        else this.fromInput(event.target, event.detail.value);
      },
    },

    content: {
      "@toggle"(event) {
        if (event.newState === "open") this.signal(this.calendar(), "gomix-calendar-focus");
      },
    },

    preset: {
      ":aria-pressed"() { return String(this.serialized() === this.$el.dataset.value); },
      "@click"() {
        this.fromCalendar(this.$el.dataset.value);
        this.signal(this.calendar(), "gomix-calendar-set", { value: this.value });
      },
    },

    hiddenInput: {
      ":value"() { return this.serialized(); },
    },

    calendar() { return this.$root.querySelector("[data-scope=calendar][data-part=root]"); },

    inputs() { return [...this.$root.querySelectorAll("[data-scope=date-input][data-part=root]")]; },

    // signal sends an event to one element only, without bubbling, so
    // the picker's parts never hear each other's instructions.
    signal(target, name, detail) {
      if (target) target.dispatchEvent(new CustomEvent(name, { detail: detail || {} }));
    },

    serialized() { return o.range ? (this.value.every((v) => v) ? this.value.join("/") : "") : this.value; },

    // fromCalendar takes the calendar's value: a date, or an interval once
    // the range is complete. The inputs follow and the popover closes.
    fromCalendar(value) {
      if (!value) return;
      const changed = value !== this.serialized();
      this.value = o.range ? value.split("/") : value;
      this.inputs().forEach((input, index) => this.signal(input, "gomix-date-input-set", { value: o.range ? this.value[index] : this.value }));
      this.$root.querySelector("[data-part=content]")?.hidePopover?.();
      if (changed) this.announce();
    },

    // fromInput takes a typed date, from the only input or a range's
    // start or end, and shows it in the calendar once it is complete.
    fromInput(target, value) {
      const input = target.closest("[data-scope=date-input][data-part=root]");
      const index = Math.max(0, this.inputs().indexOf(input));
      if (o.range) {
        const next = [...this.value];
        next[index] = value;
        this.value = next;
        if (next.every((v) => v)) this.signal(this.calendar(), "gomix-calendar-set", { value: next[0] <= next[1] ? next : [next[1], next[0]] });
      } else {
        this.value = value;
        if (value) this.signal(this.calendar(), "gomix-calendar-set", { value });
      }
      this.announce();
    },

    announce() {
      this.$root.dispatchEvent(new CustomEvent("gomix-value-change", { detail: { value: this.serialized() }, bubbles: true }));
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixDatePicker", gomixDatePicker));
