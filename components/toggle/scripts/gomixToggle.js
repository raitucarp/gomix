// A press button (Open UI press button, WAI-ARIA toggle button): clicking
// it flips pressed, which aria-pressed reflects. A disabled button gets no
// clicks, so it keeps its state.
//
// Put x-data="gomixToggle({pressed: false})" and x-bind="root" on the
// button. x-modelable="pressed" lets a parent scope bind the state.
function gomixToggle(options) {
  return {
    pressed: !!(options && options.pressed),

    root: {
      ":aria-pressed"() { return this.pressed ? "true" : "false"; },
      "@click"() { this.pressed = !this.pressed; },
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixToggle", gomixToggle));
