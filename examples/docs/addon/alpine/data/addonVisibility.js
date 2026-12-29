// Whether an element is in view, set by x-intersect:enter and :leave.
function addonVisibility() {
  return {
    visible: false,
    show() {
      this.visible = true;
    },
    hide() {
      this.visible = false;
    },
  };
}
