// Tabs (WAI-ARIA tabs pattern): exactly one tab is selected and only its
// panel is shown. Focus moves between the tabs through gomixRovingFocus on
// the list; a focused tab is selected at once unless activation is manual,
// in which case Enter or Space selects it.
//
// Put x-data="gomixTabs({...})" on the root, x-bind="trigger" on each tab
// and x-bind="content" on each panel, each with data-value.
function gomixTabs(options) {
  const o = Object.assign({ value: null, manual: false }, options || {});
  let root = null;
  return {
    value: o.value,

    trigger: {
      ":aria-selected"() { return this.value === this.$el.dataset.value ? "true" : "false"; },
      ":data-selected"() { return this.value === this.$el.dataset.value ? "" : null; },
      ":tabindex"() { return this.value === this.$el.dataset.value ? 0 : -1; },
      "@click"() { this.select(this.$el.dataset.value); },
      "@focus"() { if (!o.manual) this.select(this.$el.dataset.value); },
    },

    content: {
      ":hidden"() { return this.value !== this.$el.dataset.value; },
      ":data-selected"() { return this.value === this.$el.dataset.value ? "" : null; },
    },

    init() {
      root = this.$el;
      this.$nextTick(() => this.placeIndicator());
      if (window.ResizeObserver) new ResizeObserver(() => this.placeIndicator()).observe(root);
    },

    select(value) {
      if (value === this.value) return;
      this.value = value;
      root.dispatchEvent(new CustomEvent("value-change", { detail: { value }, bubbles: true }));
      this.$nextTick(() => this.placeIndicator());
    },

    // Moves the indicator of this tabs (not of tabs nested in a panel)
    // over the selected tab.
    placeIndicator() {
      const indicator = [...root.querySelectorAll("[data-scope=tabs][data-part=indicator]")]
        .find((e) => e.closest("[data-scope=tabs][data-part=root]") === root);
      if (!indicator) return;
      const tab = [...indicator.parentElement.querySelectorAll("[data-scope=tabs][data-part=trigger]")]
        .find((e) => e.dataset.value === this.value);
      if (!tab) return;
      Object.assign(indicator.style, {
        width: `${tab.offsetWidth}px`,
        height: `${tab.offsetHeight}px`,
        translate: `${tab.offsetLeft}px ${tab.offsetTop}px`,
      });
      indicator.dataset.ready = "";
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixTabs", gomixTabs));
