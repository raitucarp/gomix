// Resizable panels (WAI-ARIA window splitter). The root lays its panels
// out in a row or a column, each growing in proportion to its size, a
// percentage held in data-size. A resize trigger between two panels moves
// size from one to the other, within each panel's data-min-size and
// data-max-size: dragged with the pointer, or while focused with the arrow
// keys (by options.step), Home and End (to the limits) and Enter (collapse
// the panel before it, and restore it).
//
// Put x-data="gomixSplitter({...})" on the root and x-bind="resizeTrigger"
// on each resize trigger.
function gomixSplitter(options) {
  const o = Object.assign({ orientation: "horizontal", step: 5 }, options || {});
  return {
    resizeTrigger: {
      "@keydown"(event) { this.onKeydown(event); },
      "@pointerdown"(event) { this.onPointerdown(event); },
    },

    horizontal() { return o.orientation !== "vertical"; },

    // reversed reports whether the inline axis runs right to left.
    reversed() { return this.horizontal() && getComputedStyle(this.$root).direction === "rtl"; },

    size(panel) { return Number(panel.dataset.size); },

    // range returns the sizes the panel before trigger can take, and the
    // size it shares with the panel after it.
    range(trigger) {
      const before = trigger.previousElementSibling;
      const after = trigger.nextElementSibling;
      const total = this.size(before) + this.size(after);
      const low = Math.max(Number(before.dataset.minSize || 0), total - Number(after.dataset.maxSize || 100));
      const high = Math.min(Number(before.dataset.maxSize || 100), total - Number(after.dataset.minSize || 0));
      return { before, after, total, low, high };
    },

    // resize gives the panel before trigger the size wanted, as near as
    // both panels' limits allow, and the panel after it the rest.
    resize(trigger, wanted) {
      const { before, after, total, low, high } = this.range(trigger);
      const size = Math.min(high, Math.max(low, wanted));
      this.apply(before, size);
      this.apply(after, total - size);
      this.$root.querySelectorAll(":scope > [data-part=resize-trigger]").forEach((each) => this.describe(each));
    },

    apply(panel, size) {
      panel.dataset.size = size;
      panel.style.flexGrow = size;
    },

    // describe tells assistive technology the size of the panel before
    // trigger, and its limits.
    describe(trigger) {
      const { before, low, high } = this.range(trigger);
      trigger.setAttribute("aria-valuenow", Math.round(this.size(before)));
      trigger.setAttribute("aria-valuemin", Math.round(low));
      trigger.setAttribute("aria-valuemax", Math.round(high));
    },

    disabled(trigger) { return trigger.matches("[data-disabled]"); },

    onKeydown(event) {
      const trigger = event.currentTarget;
      if (this.disabled(trigger)) return;
      const { before, low, high } = this.range(trigger);
      const current = this.size(before);
      const forward = this.reversed() ? -o.step : o.step;
      let wanted = null;
      switch (event.key) {
        case "ArrowLeft": if (this.horizontal()) wanted = current - forward; break;
        case "ArrowRight": if (this.horizontal()) wanted = current + forward; break;
        case "ArrowUp": if (!this.horizontal()) wanted = current - o.step; break;
        case "ArrowDown": if (!this.horizontal()) wanted = current + o.step; break;
        case "Home": wanted = low; break;
        case "End": wanted = high; break;
        case "Enter":
          if (current > low) {
            trigger.dataset.restoreSize = current;
            wanted = low;
          } else {
            wanted = Number(trigger.dataset.restoreSize || high);
          }
          break;
      }
      if (wanted === null) return;
      event.preventDefault();
      this.resize(trigger, wanted);
    },

    onPointerdown(event) {
      const trigger = event.currentTarget;
      if (event.button !== 0 || this.disabled(trigger)) return;
      event.preventDefault();
      trigger.focus();
      trigger.setPointerCapture(event.pointerId);

      const { before, after, total } = this.range(trigger);
      const horizontal = this.horizontal();
      const pixels = horizontal ? before.offsetWidth + after.offsetWidth : before.offsetHeight + after.offsetHeight;
      const origin = horizontal ? event.clientX : event.clientY;
      const initial = this.size(before);
      const sign = this.reversed() ? -1 : 1;
      this.$root.dataset.dragging = "";

      const move = (moved) => {
        const travelled = ((horizontal ? moved.clientX : moved.clientY) - origin) * sign;
        this.resize(trigger, initial + (travelled * total) / pixels);
      };
      const end = () => {
        delete this.$root.dataset.dragging;
        trigger.removeEventListener("pointermove", move);
        trigger.removeEventListener("pointerup", end);
        trigger.removeEventListener("pointercancel", end);
      };
      trigger.addEventListener("pointermove", move);
      trigger.addEventListener("pointerup", end);
      trigger.addEventListener("pointercancel", end);
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixSplitter", gomixSplitter));
