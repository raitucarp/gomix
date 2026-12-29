// A slider over native range inputs, which keep the submitted values.
//
// With one input the input itself stays in charge: it lies, transparent,
// over the drawn track and thumb, so pointer, keyboard and assistive
// technology all use the native control, and this script only moves the
// drawing. With two inputs (a range) the inputs are hidden and the thumbs
// become sliders: they take focus and the keyboard (arrows, Page Up and
// Page Down, Home and End), the track takes the pointer and moves the
// nearest thumb, and every change is written back to its input, which
// fires input and change events as if the reader had used it.
//
// Put x-data="gomixSlider({...})" on the root and x-bind="<part>" on the
// control, each input, the track, the range, each thumb and the value text.
// Inputs and thumbs carry data-index; the track carries the hidden
// attribute until this script runs. The root gets data-enhanced.
function gomixSlider(options) {
  const o = Object.assign({ min: 0, max: 100, step: 1, largeStep: 0, minStepsBetween: 0, orientation: "horizontal", labels: [] }, options || {});
  const vertical = o.orientation === "vertical";
  const decimals = (String(o.step).split(".")[1] || "").length;
  const largeStep = o.largeStep || Math.max(o.step, (o.max - o.min) / 10);

  return {
    values: [],
    dragging: -1,

    init() {
      this.values = this.inputs().map((input) => Number(input.value));
      this.$root.setAttribute("data-enhanced", "");
    },

    inputs() {
      return [...this.$root.querySelectorAll("[data-part=input]")];
    },

    isRange() {
      return this.values.length > 1;
    },

    disabled() {
      const input = this.inputs()[0];
      return !input || input.disabled;
    },

    index() {
      return Number(this.$el.dataset.index || 0);
    },

    percent(value) {
      return ((value - o.min) / (o.max - o.min)) * 100;
    },

    format(value) {
      return value.toLocaleString(undefined, { maximumFractionDigits: decimals });
    },

    // position places an element along the track at a percentage.
    position(start, end) {
      if (vertical) return end === undefined ? { bottom: `${start}%` } : { bottom: `${start}%`, top: `${100 - end}%` };
      return end === undefined ? { insetInlineStart: `${start}%` } : { insetInlineStart: `${start}%`, insetInlineEnd: `${100 - end}%` };
    },

    control: {
      "@pointerdown"(event) {
        if (!this.isRange() || this.disabled() || event.button !== 0) return;
        event.preventDefault();
        const value = this.valueAt(event);
        const nearest = Math.abs(value - this.values[0]) <= Math.abs(value - this.values[1]) &&
          !(value > this.values[1] && this.values[0] === this.values[1]) ? 0 : 1;
        this.dragging = nearest;
        this.$el.setPointerCapture(event.pointerId);
        this.set(nearest, value);
        this.thumbs()[nearest].focus();
      },
      "@pointermove"(event) {
        if (this.dragging < 0) return;
        this.set(this.dragging, this.valueAt(event));
      },
      "@pointerup"() { this.finish(); },
      "@lostpointercapture"() { this.finish(); },
    },

    input: {
      ":tabindex"() { return this.isRange() ? "-1" : null; },
      ":aria-hidden"() { return this.isRange() ? "true" : null; },
      "@input"(event) {
        if (!this.isRange()) this.values = [Number(event.target.value)];
      },
    },

    track: {
      ":hidden"() { return false; },
    },

    range: {
      ":style"() {
        const ends = this.isRange() ? this.values : [o.min, this.values[0]];
        return this.position(this.percent(Math.min(...ends)), this.percent(Math.max(...ends)));
      },
    },

    thumb: {
      ":style"() { return this.position(this.percent(this.values[this.index()])); },
      ":role"() { return this.isRange() ? "slider" : null; },
      ":tabindex"() { return this.isRange() && !this.disabled() ? "0" : null; },
      ":aria-hidden"() { return this.isRange() ? null : "true"; },
      ":aria-label"() { return this.isRange() ? o.labels[this.index()] : null; },
      ":aria-orientation"() { return this.isRange() ? o.orientation : null; },
      ":aria-valuemin"() { return this.isRange() ? (this.index() === 0 ? o.min : this.values[0]) : null; },
      ":aria-valuemax"() { return this.isRange() ? (this.index() === 0 ? this.values[1] : o.max) : null; },
      ":aria-valuenow"() { return this.isRange() ? this.values[this.index()] : null; },
      ":aria-valuetext"() { return this.isRange() ? this.format(this.values[this.index()]) : null; },
      ":aria-disabled"() { return this.isRange() && this.disabled() ? "true" : null; },
      ":data-dragging"() { return this.dragging === this.index() ? "" : null; },
      "@keydown"(event) { this.onKeydown(event, this.index()); },
    },

    valueText: {
      "x-text"() { return this.values.map((value) => this.format(value)).join(" – "); },
    },

    thumbs() {
      return [...this.$root.querySelectorAll("[data-part=thumb]")];
    },

    onKeydown(event, index) {
      if (!this.isRange() || this.disabled()) return;
      const value = this.values[index];
      const forward = document.dir === "rtl" && !vertical ? -1 : 1;
      const moves = {
        ArrowRight: value + o.step * forward,
        ArrowUp: value + o.step,
        ArrowLeft: value - o.step * forward,
        ArrowDown: value - o.step,
        PageUp: value + largeStep,
        PageDown: value - largeStep,
        Home: o.min,
        End: o.max,
      };
      if (!(event.key in moves)) return;
      event.preventDefault();
      this.set(index, moves[event.key]);
      this.commit(index);
    },

    // valueAt converts a pointer position on the track to a value.
    valueAt(event) {
      const track = this.$root.querySelector("[data-part=track]").getBoundingClientRect();
      let ratio = vertical
        ? (track.bottom - event.clientY) / track.height
        : (event.clientX - track.left) / track.width;
      if (!vertical && getComputedStyle(this.$root).direction === "rtl") ratio = 1 - ratio;
      return o.min + Math.min(1, Math.max(0, ratio)) * (o.max - o.min);
    },

    // set moves one end to value, snapped to the step and kept within the
    // bounds and the other end, and writes it to its input.
    set(index, value) {
      let snapped = Math.round((value - o.min) / o.step) * o.step + o.min;
      const gap = o.minStepsBetween * o.step;
      let low = o.min;
      let high = o.max;
      if (this.isRange()) {
        if (index === 0) high = this.values[1] - gap;
        else low = this.values[0] + gap;
      }
      snapped = Number(Math.min(high, Math.max(low, snapped)).toFixed(decimals));
      if (snapped === this.values[index]) return;
      this.values.splice(index, 1, snapped);
      const input = this.inputs()[index];
      input.value = snapped;
      input.dispatchEvent(new Event("input", { bubbles: true }));
    },

    finish() {
      if (this.dragging < 0) return;
      this.commit(this.dragging);
      this.dragging = -1;
    },

    commit(index) {
      this.inputs()[index].dispatchEvent(new Event("change", { bubbles: true }));
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixSlider", gomixSlider));
