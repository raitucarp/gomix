// A date typed into day, month and year segments, each a spin button: the
// up and down arrows step it, digits type it and move on when it is full,
// Backspace empties it, the left and right arrows move between segments
// and Home and End set its lowest and highest value. The date, once every
// segment is filled and the day exists, is kept as an ISO string
// (2026-03-05) in a hidden input, and announced with a
// gomix-value-change event.
//
// Put x-data="gomixDateInput({...})" and x-bind="root" on the root,
// x-bind="segment" (with data-segment="day", "month" or "year") on each
// segment and x-bind="hiddenInput" on the hidden input.
function gomixDateInput(options) {
  const o = Object.assign({ min: "", max: "", placeholders: {} }, options || {});
  const [year, month, day] = (o.value || "--").split("-");
  const pad = (text, length) => (text ? String(text).padStart(length, "0") : "");
  const daysIn = (y, m) => (y && m ? new Date(Date.UTC(Number(y), Number(m), 0)).getUTCDate() : 31);

  return {
    segments: { year: year || "", month: month || "", day: day || "" },
    typed: "",

    root: {
      ":data-invalid"() { return this.outOfRange() ? "" : null; },
      "@gomix-date-input-set"(event) { this.setValue(event.detail.value); },
    },

    segment: {
      "x-text"() { return this.display(this.$el.dataset.segment); },
      ":aria-valuenow"() { return this.segments[this.$el.dataset.segment] ? String(Number(this.segments[this.$el.dataset.segment])) : null; },
      ":aria-valuetext"() { return this.segments[this.$el.dataset.segment] ? String(Number(this.segments[this.$el.dataset.segment])) : this.$gomixSay("empty"); },
      ":aria-valuemax"() { return String(this.limits(this.$el.dataset.segment)[1]); },
      ":data-placeholder-shown"() { return this.segments[this.$el.dataset.segment] ? null : ""; },
      "@keydown"(event) { this.onKeydown(event, this.$el.dataset.segment); },
      "@focus"() { this.typed = ""; },
      "@blur"() { this.typed = ""; this.clampDay(); },
    },

    hiddenInput: {
      ":value"() { return this.value(); },
      "x-init"() { this.$watch(() => this.value(), (value) => this.$dispatch("gomix-value-change", { value })); },
    },

    // value is the ISO date once every segment is filled and the day
    // exists in its month, else an empty string.
    value() {
      const { year, month, day } = this.segments;
      if (!year || !month || !day || Number(day) > daysIn(year, month)) return "";
      return pad(year, 4) + "-" + pad(month, 2) + "-" + pad(day, 2);
    },

    outOfRange() {
      const value = this.value();
      return !!value && ((!!o.min && value < o.min) || (!!o.max && value > o.max));
    },

    display(name) {
      const text = this.segments[name];
      return text ? pad(text, name === "year" ? 4 : 2) : o.placeholders[name];
    },

    limits(name) {
      if (name === "year") return [1, 9999];
      if (name === "month") return [1, 12];
      return [1, daysIn(this.segments.year, this.segments.month)];
    },

    setValue(value) {
      const [y, m, d] = (value || "--").split("-");
      this.segments = { year: y || "", month: m || "", day: d || "" };
    },

    // clampDay brings the day back into its month, as when 31 is left in
    // a month that turned into April.
    clampDay() {
      const last = daysIn(this.segments.year, this.segments.month);
      if (this.segments.day && Number(this.segments.day) > last) this.segments.day = String(last);
    },

    step(name, delta) {
      const [low, high] = this.limits(name);
      const current = this.segments[name] ? Number(this.segments[name]) : null;
      let next = current === null ? (name === "year" ? new Date().getFullYear() : low) : current + delta;
      if (name === "year") next = Math.max(low, Math.min(high, next));
      else if (next > high) next = low;
      else if (next < low) next = high;
      this.segments[name] = String(next);
    },

    moveFocus(from, delta) {
      const segments = [...this.$root.querySelectorAll("[data-part=segment]")];
      segments[segments.indexOf(from) + delta]?.focus();
    },

    onKeydown(event, name) {
      const rtl = getComputedStyle(this.$root).direction === "rtl";
      const [low, high] = this.limits(name);
      if (event.key === "ArrowUp" || event.key === "ArrowDown") {
        event.preventDefault();
        this.step(name, event.key === "ArrowUp" ? 1 : -1);
      } else if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
        event.preventDefault();
        this.moveFocus(event.target, (event.key === "ArrowRight") !== rtl ? 1 : -1);
      } else if (event.key === "Home" || event.key === "End") {
        event.preventDefault();
        this.segments[name] = String(event.key === "Home" ? low : high);
      } else if (event.key === "Backspace" || event.key === "Delete") {
        event.preventDefault();
        this.segments[name] = "";
        this.typed = "";
      } else if (/^[0-9]$/.test(event.key)) {
        event.preventDefault();
        const length = name === "year" ? 4 : 2;
        this.typed = (this.typed + event.key).slice(-length);
        const number = Number(this.typed);
        this.segments[name] = name === "year" ? this.typed : String(Math.min(Math.max(number, 0), high));
        if (this.typed.length >= length || number * 10 > high) {
          if (name !== "year" && number === 0) this.segments[name] = String(low);
          this.typed = "";
          this.moveFocus(event.target, 1);
        }
      }
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixDateInput", gomixDateInput));
