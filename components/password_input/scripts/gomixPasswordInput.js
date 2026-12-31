// A password field whose toggle button shows or hides what was typed, and
// whose optional meter rates the password from 0 (too weak) to 4 (strong).
//
// Put x-data="gomixPasswordInput({...})" on the root and x-bind="<part>"
// on each part. The toggle and the meter carry the hidden attribute until
// this script runs.
function gomixPasswordInput(options) {
  const o = Object.assign({ visible: false, labels: [] }, options || {});
  // strengthMessages word the ratings, weakest first, unless labels do.
  const strengthMessages = ["too-weak", "weak", "fair", "good", "strong"];
  return {
    visible: o.visible,
    score: 0,

    init() {
      const field = this.$root.querySelector("input");
      if (field) this.measure(field.value);
    },

    input: {
      ":type"() { return this.visible ? "text" : "password"; },
      "@input"(event) { this.measure(event.target.value); },
    },

    toggle: {
      ":hidden"() { return false; },
      ":aria-pressed"() { return this.visible ? "true" : "false"; },
      "@click"() { this.visible = !this.visible; },
    },

    showGlyph: {
      "x-show"() { return !this.visible; },
    },

    hideGlyph: {
      "x-show"() { return this.visible; },
    },

    strength: {
      ":hidden"() { return false; },
      ":data-score"() { return this.score; },
    },

    meter: {
      ":value"() { return this.score; },
    },

    strengthText: {
      "x-text"() { return o.labels[this.score] || this.$gomixSay(strengthMessages[this.score]); },
    },

    // measure scores a password: one point for each of length 8, length
    // 12, mixed case, digits and symbols, at most 4; an empty one scores 0.
    measure(password) {
      if (!password) { this.score = 0; return; }
      const points = [
        password.length >= 8,
        password.length >= 12,
        /[a-z]/.test(password) && /[A-Z]/.test(password),
        /\d/.test(password),
        /[^A-Za-z0-9]/.test(password),
      ].filter(Boolean).length;
      this.score = Math.min(4, points);
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixPasswordInput", gomixPasswordInput));
