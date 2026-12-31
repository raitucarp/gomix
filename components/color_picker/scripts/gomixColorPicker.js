// A colour picker over a native colour input. Without this script the
// native input is the picker; with it, the native input hides and gives its
// name to a hidden input that submits the colour in the chosen format (hex,
// rgb or hsl, with alpha when it is below 1).
//
// The colour is held as hue, saturation, brightness and alpha. The area
// sets saturation and brightness, the channel sliders set hue and alpha,
// the channel inputs edit the colour in the chosen format, the swatches and
// the eyedropper (where the browser has one) pick a colour outright. The
// area thumb and the slider thumbs take the arrow keys (Shift for larger
// steps), Page Up and Page Down, Home and End.
//
// Put x-data="gomixColorPicker({...})" on the root and x-bind="<part>" on
// the parts; sliders, inputs and groups carry data-channel or data-format,
// swatches data-value. Parts that need this script carry the hidden
// attribute until it runs. The root gets data-enhanced and dispatches
// "color-change" with the value.
function gomixColorPicker(options) {
  const o = Object.assign({ value: "#000000", format: "hex", alpha: true }, options || {});
  const clamp = (number, low, high) => Math.min(high, Math.max(low, number));
  const round = (number, places = 0) => Number(number.toFixed(places));

  // Colour conversions; hue in degrees, everything else from 0 to 1.
  const hsvToRgb = (h, s, v) => {
    const f = (n) => {
      const k = (n + h / 60) % 6;
      return v - v * s * Math.max(0, Math.min(k, 4 - k, 1));
    };
    return [f(5), f(3), f(1)].map((channel) => Math.round(channel * 255));
  };
  const rgbToHsv = (r, g, b) => {
    [r, g, b] = [r, g, b].map((channel) => channel / 255);
    const max = Math.max(r, g, b);
    const range = max - Math.min(r, g, b);
    let h = 0;
    if (range) {
      if (max === r) h = ((g - b) / range) % 6;
      else if (max === g) h = (b - r) / range + 2;
      else h = (r - g) / range + 4;
    }
    return [(h * 60 + 360) % 360, max ? range / max : 0, max];
  };
  const hsvToHsl = (h, s, v) => {
    const l = v * (1 - s / 2);
    return [h, l === 0 || l === 1 ? 0 : (v - l) / Math.min(l, 1 - l), l];
  };
  const hslToHsv = (h, s, l) => {
    const v = l + s * Math.min(l, 1 - l);
    return [h, v ? 2 * (1 - l / v) : 0, v];
  };

  // parse reads a hex, rgb() or hsl() colour into [h, s, v, a], or null.
  const parse = (text) => {
    text = String(text).trim().toLowerCase();
    let match = text.match(/^#?([0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$/);
    if (match) {
      let digits = match[1];
      if (digits.length <= 4) digits = [...digits].map((digit) => digit + digit).join("");
      const channels = digits.match(/../g).map((pair) => parseInt(pair, 16));
      return [...rgbToHsv(channels[0], channels[1], channels[2]), channels.length > 3 ? channels[3] / 255 : 1];
    }
    match = text.match(/^(rgba?|hsla?)\(([^)]*)\)$/);
    if (!match) return null;
    const parts = match[2].split(/[\s,/]+/).filter(Boolean);
    if (parts.length < 3) return null;
    const number = (part, scale) => (part.endsWith("%") ? (parseFloat(part) / 100) * scale : parseFloat(part));
    const alpha = parts[3] === undefined ? 1 : clamp(number(parts[3], 1), 0, 1);
    if (match[1].startsWith("rgb")) {
      const [r, g, b] = parts.slice(0, 3).map((part) => clamp(number(part, 255), 0, 255));
      if ([r, g, b].some(Number.isNaN)) return null;
      return [...rgbToHsv(r, g, b), alpha];
    }
    const h = parseFloat(parts[0]);
    const [s, l] = parts.slice(1, 3).map((part) => clamp(parseFloat(part) / 100, 0, 1));
    if ([h, s, l].some(Number.isNaN)) return null;
    return [...hslToHsv(((h % 360) + 360) % 360, s, l), alpha];
  };

  const hex = (channel) => channel.toString(16).padStart(2, "0");

  return {
    h: 0,
    s: 0,
    v: 0,
    a: 1,
    format: o.format,
    dragging: "",
    eyeDropper: typeof window.EyeDropper === "function",

    init() {
      const native = this.$root.querySelector("[data-part=native-input]");
      this.apply(parse(o.value) || parse(native ? native.value : "") || [0, 0, 0, 1]);
      if (native && native.name) {
        const hidden = document.createElement("input");
        hidden.type = "hidden";
        hidden.name = native.name;
        native.removeAttribute("name");
        native.after(hidden);
        hidden.value = this.value;
        this.$watch("value", (value) => {
          hidden.value = value;
        });
      }
      this.$watch("value", (value) => {
        this.$root.dispatchEvent(new CustomEvent("color-change", { detail: { value }, bubbles: true }));
      });
      this.$root.setAttribute("data-enhanced", "");
    },

    // Derived colours.
    get rgb() {
      return hsvToRgb(this.h, this.s, this.v);
    },
    get hsl() {
      return hsvToHsl(this.h, this.s, this.v);
    },
    get opaque() {
      return `rgb(${this.rgb.join(" ")})`;
    },
    get css() {
      return `rgb(${this.rgb.join(" ")} / ${round(this.a, 3)})`;
    },
    get value() {
      const alpha = o.alpha && this.a < 1;
      const [r, g, b] = this.rgb;
      if (this.format === "rgb") return `rgb(${r} ${g} ${b}${alpha ? ` / ${round(this.a, 2)}` : ""})`;
      if (this.format === "hsl") {
        const [h, s, l] = this.hsl;
        return `hsl(${Math.round(h)} ${Math.round(s * 100)}% ${Math.round(l * 100)}%${alpha ? ` / ${round(this.a, 2)}` : ""})`;
      }
      return `#${hex(r)}${hex(g)}${hex(b)}${alpha ? hex(Math.round(this.a * 255)) : ""}`;
    },

    apply([h, s, v, a]) {
      // A grey has no hue of its own: keep the current one.
      if (s > 0 && v > 0) this.h = h;
      this.s = s;
      this.v = v;
      this.a = o.alpha ? a : 1;
    },

    locked() {
      return this.$root.hasAttribute("data-disabled") || this.$root.hasAttribute("data-readonly");
    },

    nativeInput: {
      ":hidden"() { return true; },
    },

    trigger: {
      ":hidden"() { return false; },
    },

    triggerSwatch: {
      ":style"() { return { color: this.css }; },
    },

    valueText: {
      "x-text"() { return this.value; },
    },

    content: {
      ":hidden"() { return false; },
    },

    area: {
      ":style"() {
        return { backgroundImage: `linear-gradient(to top, #000, transparent), linear-gradient(to right, #fff, transparent), linear-gradient(hsl(${this.h} 100% 50%), hsl(${this.h} 100% 50%))` };
      },
      "@pointerdown"(event) { this.grab(event, "area"); },
      "@pointermove"(event) { this.drag(event, "area"); },
      "@pointerup"() { this.dragging = ""; },
      "@lostpointercapture"() { this.dragging = ""; },
    },

    areaThumb: {
      ":style"() { return { left: `${this.s * 100}%`, top: `${(1 - this.v) * 100}%`, color: this.opaque }; },
      ":aria-valuetext"() { return this.$gomixSay("saturation-and-brightness-value", { saturation: Math.round(this.s * 100), brightness: Math.round(this.v * 100) }); },
      ":aria-valuenow"() { return Math.round(this.s * 100); },
      "@keydown"(event) {
        const step = event.shiftKey ? 0.1 : 0.01;
        const moves = {
          ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, step], ArrowDown: [0, -step],
          PageUp: [0, 0.1], PageDown: [0, -0.1], Home: [-1, 0], End: [1, 0],
        };
        const move = moves[event.key];
        if (!move || this.locked()) return;
        event.preventDefault();
        this.s = clamp(this.s + move[0], 0, 1);
        this.v = clamp(this.v + move[1], 0, 1);
      },
    },

    channelSlider: {
      ":hidden"() { return this.$el.dataset.channel === "alpha" && !o.alpha; },
      "@pointerdown"(event) { this.grab(event, this.$el.dataset.channel); },
      "@pointermove"(event) { this.drag(event, this.$el.dataset.channel); },
      "@pointerup"() { this.dragging = ""; },
      "@lostpointercapture"() { this.dragging = ""; },
    },

    channelTrack: {
      ":style"() {
        if (this.$el.dataset.channel === "alpha") return { backgroundImage: `linear-gradient(to right, transparent, ${this.opaque})` };
        return { backgroundImage: "linear-gradient(to right, #f00, #ff0, #0f0, #0ff, #00f, #f0f, #f00)" };
      },
    },

    channelThumb: {
      ":style"() {
        const alpha = this.$el.dataset.channel === "alpha";
        return { left: `${alpha ? this.a * 100 : (this.h / 360) * 100}%`, color: alpha ? this.css : `hsl(${this.h} 100% 50%)` };
      },
      ":aria-valuenow"() { return this.$el.dataset.channel === "alpha" ? Math.round(this.a * 100) : Math.round(this.h); },
      "@keydown"(event) {
        const alpha = this.$el.dataset.channel === "alpha";
        const max = alpha ? 1 : 360;
        const step = (event.shiftKey ? 10 : 1) * (alpha ? 0.01 : 1);
        const current = alpha ? this.a : this.h;
        const moves = {
          ArrowLeft: current - step, ArrowDown: current - step, ArrowRight: current + step, ArrowUp: current + step,
          PageDown: current - max / 10, PageUp: current + max / 10, Home: 0, End: max,
        };
        if (!(event.key in moves) || this.locked()) return;
        event.preventDefault();
        if (alpha) this.a = clamp(moves[event.key], 0, 1);
        else this.h = clamp(moves[event.key], 0, 360);
      },
    },

    channelGroup: {
      ":hidden"() { return this.$el.dataset.format !== this.format; },
    },

    channelField: {
      ":hidden"() { return this.$el.dataset.channel === "alpha" && !o.alpha; },
    },

    channelInput: {
      ":value"() { return this.channel(this.$el.dataset.channel); },
      "@change"(event) { this.setChannel(event.target.dataset.channel, event.target.value); },
      "@keydown"(event) {
        if (event.key === "Enter") this.setChannel(event.target.dataset.channel, event.target.value);
      },
    },

    formatSelect: {
      ":value"() { return this.format; },
      "@change"(event) { this.format = event.target.value; },
    },

    eyeDropperTrigger: {
      ":hidden"() { return !this.eyeDropper; },
      async "@click"() {
        if (this.locked()) return;
        try {
          const result = await new window.EyeDropper().open();
          const parsed = parse(result.sRGBHex);
          if (parsed) this.apply([...parsed.slice(0, 3), this.a]);
        } catch (error) {
          // The reader cancelled the eyedropper.
        }
      },
    },

    swatchTrigger: {
      ":aria-pressed"() {
        const parsed = parse(this.$el.dataset.value);
        if (!parsed) return "false";
        const [r, g, b] = hsvToRgb(parsed[0], parsed[1], parsed[2]);
        const same = [r, g, b].every((channel, index) => channel === this.rgb[index]) && Math.abs(parsed[3] - this.a) < 0.01;
        return same ? "true" : "false";
      },
      "@click"() {
        const parsed = parse(this.$el.dataset.value);
        if (parsed && !this.locked()) this.apply(parsed);
      },
    },

    // channel reads one channel of the colour as its input shows it.
    channel(name) {
      const [r, g, b] = this.rgb;
      const [h, s, l] = this.hsl;
      switch (name) {
        case "hex": return `#${hex(r)}${hex(g)}${hex(b)}`;
        case "red": return r;
        case "green": return g;
        case "blue": return b;
        case "hue": return Math.round(h);
        case "saturation": return Math.round(s * 100);
        case "lightness": return Math.round(l * 100);
        case "alpha": return Math.round(this.a * 100);
        default: return "";
      }
    },

    // setChannel writes one channel typed into its input.
    setChannel(name, text) {
      if (this.locked()) return;
      const number = parseFloat(text);
      if (name === "hex") {
        const parsed = parse(text);
        if (parsed) this.apply(text.replace("#", "").length > 6 ? parsed : [...parsed.slice(0, 3), this.a]);
        return;
      }
      if (Number.isNaN(number)) return;
      if (name === "alpha") {
        this.a = o.alpha ? clamp(number / 100, 0, 1) : 1;
        return;
      }
      if (["red", "green", "blue"].includes(name)) {
        const rgb = [...this.rgb];
        rgb[["red", "green", "blue"].indexOf(name)] = clamp(Math.round(number), 0, 255);
        this.apply([...rgbToHsv(...rgb), this.a]);
        return;
      }
      const hsl = [...this.hsl];
      const index = ["hue", "saturation", "lightness"].indexOf(name);
      hsl[index] = index === 0 ? clamp(number, 0, 360) : clamp(number / 100, 0, 1);
      const [h, s, v] = hslToHsv(...hsl);
      this.h = index === 0 ? hsl[0] : this.h;
      this.apply([h, s, v, this.a]);
    },

    grab(event, part) {
      if (this.locked() || event.button !== 0) return;
      event.preventDefault();
      this.dragging = part;
      this.$el.setPointerCapture(event.pointerId);
      this.drag(event, part);
      const thumb = this.$el.querySelector("[role=slider]");
      if (thumb) thumb.focus();
    },

    // drag moves the area thumb or a slider thumb under the pointer.
    drag(event, part) {
      if (this.dragging !== part) return;
      const box = this.$el.getBoundingClientRect();
      const x = clamp((event.clientX - box.left) / box.width, 0, 1);
      if (part === "area") {
        this.s = x;
        this.v = 1 - clamp((event.clientY - box.top) / box.height, 0, 1);
      } else if (part === "alpha") {
        this.a = round(x, 2);
      } else {
        this.h = round(x * 360);
      }
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixColorPicker", gomixColorPicker));
