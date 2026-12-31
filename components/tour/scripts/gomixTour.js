// Guided tour: one step at a time, each a popover dialog placed next to
// its target while a spotlight popover dims the rest of the page. A step
// without a target is centred. Next and Back, or the arrow keys, move
// between steps; Skip, Escape or Finish end the tour and return focus to
// where it was. With a storage key the current step, and whether the tour
// is done, are kept in localStorage: a done tour does not start by itself
// again, and a started one resumes where it was left.
//
// Put x-data="gomixTour({...})" on the root, x-bind="step" with data-index
// on each step, and x-bind="previous", x-bind="next" and x-bind="close" on
// its buttons. A button with commandfor set to the root's id and command
// "--start" starts the tour.
function gomixTour(options) {
  const o = Object.assign({ steps: [], storageKey: "", autoStart: false }, options || {});
  const gap = 12;
  const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let root = null;
  let returnFocus = null;

  const load = () => {
    if (!o.storageKey) return {};
    try { return JSON.parse(localStorage.getItem(o.storageKey)) || {}; } catch { return {}; }
  };
  const save = (progress) => {
    if (o.storageKey) localStorage.setItem(o.storageKey, JSON.stringify(progress));
  };
  const typing = (el) => el && (el.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName));

  return {
    index: -1,

    step: {
      "@keydown"(event) {
        if (event.key === "Escape") { event.preventDefault(); this.end(); }
        if (typing(event.target)) return;
        if (event.key === "ArrowRight") { event.preventDefault(); this.goTo(this.index + 1); }
        if (event.key === "ArrowLeft") { event.preventDefault(); this.goTo(this.index - 1); }
      },
    },

    previous: { "@click"() { this.goTo(this.index - 1); } },
    next: { "@click"() { this.goTo(this.index + 1); } },
    close: { "@click"() { this.end(); } },

    init() {
      root = this.$el;
      root.addEventListener("command", (event) => { if (event.command === "--start") this.start(); });
      if (!("command" in HTMLButtonElement.prototype)) {
        this.started = (event) => {
          if (!root.isConnected) {
            this.destroy();
            return;
          }
          const button = event.target.closest(`[commandfor="${root.id}"][command="--start"]`);
          if (button) this.start();
        };
        document.addEventListener("click", this.started);
      }
      this.reposition = () => {
        if (!root.isConnected) this.destroy();
        else if (this.index >= 0) this.place(true);
      };
      addEventListener("resize", this.reposition);
      addEventListener("scroll", this.reposition, true);
      const progress = load();
      if (o.autoStart && !progress.done) this.$nextTick(() => this.start(progress.step || 0));
    },

    // destroy stops listening once the tour leaves the page, as when a
    // playground swaps in another version of it: Alpine calls it, and so
    // does the next event after the tour has gone.
    destroy() {
      if (this.started) document.removeEventListener("click", this.started);
      removeEventListener("resize", this.reposition);
      removeEventListener("scroll", this.reposition, true);
    },

    part(name) {
      return [...root.querySelectorAll(`[data-scope=tour][data-part=${name}]`)]
        .filter((e) => e.closest("[data-scope=tour][data-part=root]") === root);
    },

    start(at = 0) {
      if (this.index < 0) returnFocus = document.activeElement;
      this.goTo(Math.max(0, Math.min(at, o.steps.length - 1)));
    },

    goTo(index) {
      if (index >= o.steps.length) { this.end(); return; }
      if (index < 0) return;
      const panels = this.part("content");
      panels.forEach((panel) => { if (panel.matches(":popover-open")) panel.hidePopover(); });
      this.index = index;
      save({ step: index, done: false });

      const target = this.target();
      if (target) target.scrollIntoView({ block: "center", inline: "nearest", behavior: reducedMotion ? "auto" : "smooth" });
      const spotlight = this.part("spotlight")[0];
      if (!spotlight.matches(":popover-open")) spotlight.showPopover();
      const panel = panels[index];
      panel.showPopover();
      this.place();
      panel.focus();
    },

    end() {
      this.part("content").forEach((panel) => { if (panel.matches(":popover-open")) panel.hidePopover(); });
      const spotlight = this.part("spotlight")[0];
      if (spotlight.matches(":popover-open")) spotlight.hidePopover();
      this.index = -1;
      save({ done: true });
      if (returnFocus && returnFocus.focus) returnFocus.focus();
      root.dispatchEvent(new CustomEvent("tour-end", { bubbles: true }));
    },

    target() {
      const selector = o.steps[this.index] && o.steps[this.index].target;
      return selector ? document.querySelector(selector) : null;
    },

    // place puts the spotlight over the target and the step beside it, on
    // the side its placement asks for, kept within the viewport. Without
    // a target the spotlight shrinks to nothing, dimming the whole page,
    // and the step is centred. The spotlight glides from step to step, but
    // follows scrolling and resizing at once.
    place(instant = false) {
      const spotlight = this.part("spotlight")[0];
      spotlight.style.transitionDuration = instant ? "0s" : "";
      const panel = this.part("content")[this.index];
      if (!panel) return;
      const target = this.target();
      if (!target) {
        Object.assign(spotlight.style, { top: "50%", left: "50%", width: "0px", height: "0px" });
        Object.assign(panel.style, { inset: "", margin: "", top: "", left: "" });
        return;
      }
      const a = target.getBoundingClientRect();
      const padding = 4;
      Object.assign(spotlight.style, {
        top: `${a.top - padding}px`, left: `${a.left - padding}px`,
        width: `${a.width + 2 * padding}px`, height: `${a.height + 2 * padding}px`,
      });

      const c = panel.getBoundingClientRect();
      const [side, align] = (o.steps[this.index].placement || "bottom").split("-");
      let x;
      let y;
      if (side === "top" || side === "bottom") {
        y = side === "top" ? a.top - c.height - gap : a.bottom + gap;
        x = align === "start" ? a.left : align === "end" ? a.right - c.width : a.left + (a.width - c.width) / 2;
      } else {
        x = side === "left" ? a.left - c.width - gap : a.right + gap;
        y = align === "start" ? a.top : align === "end" ? a.bottom - c.height : a.top + (a.height - c.height) / 2;
      }
      x = Math.max(gap, Math.min(x, innerWidth - c.width - gap));
      y = Math.max(gap, Math.min(y, innerHeight - c.height - gap));
      Object.assign(panel.style, { inset: "auto", margin: "0", left: `${x}px`, top: `${y}px` });
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixTour", gomixTour));
