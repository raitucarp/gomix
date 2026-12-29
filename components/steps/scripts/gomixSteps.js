// Steps: the current step of a multi-step process, counted from zero; the
// step after the last one means the process is complete. Every part tied
// to a step carries its data-index and shows whether that step is
// complete, current or still to come. Each change is dispatched as a
// step-change event and can be bound with x-model, since the root is
// x-modelable on step.
//
// Put x-data="gomixSteps({...})" on the root, x-bind="stepState" on each
// item, trigger, indicator and separator, x-bind="trigger" on clickable
// triggers, x-bind="content" on each panel, x-bind="completedContent" on
// the panel shown at the end, and x-bind="previous" and x-bind="next" on
// the triggers that move between steps.
function gomixSteps(options) {
  const o = Object.assign({ step: 0, count: 0 }, options || {});
  let root = null;
  const index = (el) => Number(el.dataset.index);
  return {
    step: o.step,

    stepState: {
      ":data-complete"() { return index(this.$el) < this.step ? "" : null; },
      ":data-current"() { return index(this.$el) === this.step ? "" : null; },
      ":data-incomplete"() { return index(this.$el) > this.step ? "" : null; },
      ":aria-current"() {
        return this.$el.dataset.part === "trigger" && index(this.$el) === this.step ? "step" : null;
      },
    },

    trigger: {
      "@click"() { this.goTo(index(this.$el)); },
    },

    content: {
      ":hidden"() { return index(this.$el) !== this.step; },
    },

    completedContent: {
      ":hidden"() { return this.step < o.count; },
    },

    previous: {
      ":disabled"() { return this.step <= 0; },
      "@click"() { this.goTo(this.step - 1); },
    },

    next: {
      ":disabled"() { return this.step >= o.count; },
      "@click"() { this.goTo(this.step + 1); },
    },

    init() { root = this.$el; },

    goTo(step) {
      const target = Math.max(0, Math.min(o.count, step));
      if (target === this.step) return;
      this.step = target;
      root.dispatchEvent(new CustomEvent("step-change", { detail: { step: target }, bubbles: true }));
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixSteps", gomixSteps));
