// A number field that follows the WAI-ARIA spin button pattern: the arrow
// keys step the value (ten steps with Shift), PageUp and PageDown take
// large steps, Home and End jump to the minimum and maximum, and the step
// buttons repeat while held. While the field is not focused it shows the
// value formatted with Intl.NumberFormat; a hidden input submits the plain
// number under the field's name.
//
// Put x-data="gomixNumberInput({...})" on the root and x-bind="<part>" on
// the input and the two step buttons. The server renders a native number
// input, which this script turns into a text spin button.
function gomixNumberInput(options) {
  const o = Object.assign({ step: 1, largeStep: 0 }, options || {});
  const hasMin = typeof o.min === "number";
  const hasMax = typeof o.max === "number";
  const decimals = (n) => (String(n).split(".")[1] || "").length;
  const precision = Math.max(decimals(o.step), hasMin ? decimals(o.min) : 0);
  const formatter = o.format ? new Intl.NumberFormat(o.locale || undefined, o.format) : null;
  const decimalSeparator = (1.5).toLocaleString(o.locale || undefined).charAt(1);

  return {
    value: null,
    text: "",
    focused: false,
    disabled: false,
    readOnly: false,
    repeat: null,

    init() {
      const field = this.$root.querySelector("[data-part=input]");
      this.disabled = field.disabled;
      this.readOnly = field.readOnly;
      this.value = this.parse(field.value);
      this.text = this.display(this.value);

      const hidden = document.createElement("input");
      hidden.type = "hidden";
      if (field.name) {
        hidden.name = field.name;
        field.removeAttribute("name");
      }
      const formId = field.getAttribute("form");
      if (formId) hidden.setAttribute("form", formId);
      this.$root.append(hidden);
      const sync = () => { hidden.value = this.value === null ? "" : String(this.value); };
      sync();
      this.$watch("value", sync);

      field.type = "text";
      field.inputMode = precision > 0 || (hasMin && o.min < 0) ? "decimal" : "numeric";
      field.setAttribute("role", "spinbutton");
      field.setAttribute("autocomplete", "off");
      field.removeAttribute("step");
      field.removeAttribute("min");
      field.removeAttribute("max");
    },

    input: {
      ":value"() { return this.text; },
      ":aria-valuenow"() { return this.value === null ? null : this.value; },
      ":aria-valuemin"() { return hasMin ? o.min : null; },
      ":aria-valuemax"() { return hasMax ? o.max : null; },
      ":aria-valuetext"() { return this.value === null ? null : this.format(this.value); },
      ":aria-invalid"() { return this.outOfRange() || this.$el.dataset.invalid !== undefined ? "true" : null; },
      "@focus"() {
        this.focused = true;
        this.text = this.value === null ? "" : this.plain(this.value);
      },
      "@blur"() {
        this.focused = false;
        this.commit(this.parse(this.$el.value));
      },
      "@input"(event) {
        this.text = event.target.value;
        const parsed = this.parse(this.text);
        if (parsed !== null || this.text.trim() === "") this.value = parsed;
      },
      "@keydown"(event) { this.onKeydown(event); },
    },

    increment: {
      ":hidden"() { return false; },
      ":disabled"() { return this.disabled || this.readOnly || (hasMax && this.value !== null && this.value >= o.max); },
      "@pointerdown"(event) { this.hold(event, 1); },
      "@click"(event) { if (event.detail === 0) this.stepBy(1); },
    },

    decrement: {
      ":hidden"() { return false; },
      ":disabled"() { return this.disabled || this.readOnly || (hasMin && this.value !== null && this.value <= o.min); },
      "@pointerdown"(event) { this.hold(event, -1); },
      "@click"(event) { if (event.detail === 0) this.stepBy(-1); },
    },

    onKeydown(event) {
      if (this.readOnly) return;
      const large = o.largeStep || o.step * 10;
      switch (event.key) {
        case "ArrowUp": this.stepBy(event.shiftKey ? 10 : 1); break;
        case "ArrowDown": this.stepBy(event.shiftKey ? -10 : -1); break;
        case "PageUp": this.stepBy(large / o.step); break;
        case "PageDown": this.stepBy(-large / o.step); break;
        case "Home": if (!hasMin) return; this.commit(o.min); break;
        case "End": if (!hasMax) return; this.commit(o.max); break;
        case "Enter": this.commit(this.parse(this.$el.value)); return;
        default: return;
      }
      event.preventDefault();
    },

    // hold steps once on press, then repeatedly while the button is held.
    hold(event, direction) {
      if (event.button !== 0 || this.disabled || this.readOnly) return;
      event.preventDefault();
      this.stepBy(direction);
      const stop = () => {
        clearTimeout(this.repeat);
        clearInterval(this.repeat);
        removeEventListener("pointerup", stop);
        removeEventListener("pointercancel", stop);
      };
      addEventListener("pointerup", stop);
      addEventListener("pointercancel", stop);
      this.repeat = setTimeout(() => { this.repeat = setInterval(() => this.stepBy(direction), 60); }, 400);
    },

    stepBy(steps) {
      if (this.value === null) { this.commit(hasMin ? o.min : 0); return; }
      this.commit(this.value + steps * o.step);
    },

    // commit clamps a value into range, rounds it to the step's precision
    // and shows it.
    commit(next) {
      if (next === null || Number.isNaN(next)) {
        this.value = null;
      } else {
        let clamped = next;
        if (hasMin) clamped = Math.max(o.min, clamped);
        if (hasMax) clamped = Math.min(o.max, clamped);
        this.value = Number(clamped.toFixed(precision));
      }
      this.text = this.focused ? (this.value === null ? "" : this.plain(this.value)) : this.display(this.value);
      this.$root.dispatchEvent(new CustomEvent("number-change", { detail: { value: this.value }, bubbles: true }));
    },

    outOfRange() {
      return this.value !== null && ((hasMin && this.value < o.min) || (hasMax && this.value > o.max));
    },

    parse(text) {
      const cleaned = String(text).split(decimalSeparator).map((part) => part.replace(/[^\d-]/g, "")).join(".");
      if (cleaned === "" || cleaned === "-" || cleaned === ".") return null;
      const number = parseFloat(cleaned);
      return Number.isNaN(number) ? null : number;
    },

    plain(number) {
      return String(number).replace(".", decimalSeparator);
    },

    format(number) {
      return formatter ? formatter.format(number) : this.plain(number);
    },

    display(number) {
      return number === null ? "" : this.format(number);
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixNumberInput", gomixNumberInput));
