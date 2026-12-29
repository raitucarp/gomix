// The directives of a toggle button: its type, a click handler that flips
// the pressed state of the data object around it, and aria-pressed.
function addonPressable() {
  return {
    type: "button",
    "@click"() {
      this.pressed = !this.pressed;
    },
    ":aria-pressed"() {
      return String(this.pressed);
    },
  };
}
