// Slides a segmented control's highlight to the chosen option. The options
// are radio buttons, so choosing, the keyboard and the submitted value are
// the browser's; without this script CSS shades the chosen option instead.
//
// Put x-data="gomixSegmentedControl()" on the root and x-bind="indicator"
// on the highlight, which carries the hidden attribute until placed. The
// root gets data-animated once the highlight takes over.
function gomixSegmentedControl() {
  return {
    placed: false,
    animate: false,

    init() {
      this.$root.setAttribute("data-animated", "");
      this.place();
      this.$root.addEventListener("change", () => {
        this.animate = true;
        this.place();
      });
      if (typeof ResizeObserver === "function") {
        new ResizeObserver(() => {
          this.animate = false;
          this.place();
        }).observe(this.$root);
      }
    },

    indicator: {
      ":hidden"() { return !this.placed; },
    },

    // place moves the highlight over the label of the checked radio.
    place() {
      const highlight = this.$root.querySelector("[data-part=indicator]");
      const checked = this.$root.querySelector("[data-part=input]:checked");
      const item = checked ? checked.closest("[data-part=item]") : null;
      this.placed = !!item;
      if (!highlight || !item) return;
      Object.assign(highlight.style, {
        transitionDuration: this.animate ? "" : "0s",
        width: `${item.offsetWidth}px`,
        height: `${item.offsetHeight}px`,
        transform: `translate(${item.offsetLeft}px, ${item.offsetTop}px)`,
      });
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixSegmentedControl", gomixSegmentedControl));
