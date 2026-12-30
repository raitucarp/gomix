// Navigation menu: each panel is a popover, opened by its trigger's
// popovertarget, so clicking, Escape and clicking elsewhere already work.
// This adds opening on hover after a delay, closing once the pointer has
// left both the trigger and the panel, ArrowDown on a trigger to open its
// panel and focus its first link, and aria-expanded on the triggers. With
// a viewport, the panels sit in one shared popover that is resized to the
// open panel.
//
// Put x-data="gomixNavigationMenu({...})" on the root, x-bind="trigger"
// and x-bind="content" with data-value on each trigger and panel, and
// x-bind="viewport" on the shared popover.
function gomixNavigationMenu(options) {
  const o = Object.assign({ openDelay: 200, closeDelay: 300, hover: true, viewport: false }, options || {});
  let root = null;
  let timer = null;
  const schedule = (action, delay) => {
    clearTimeout(timer);
    timer = setTimeout(action, delay);
  };
  return {
    value: null,

    trigger: {
      ":aria-expanded"() { return this.value === this.$el.dataset.value ? "true" : "false"; },
      ":data-state"() { return this.value === this.$el.dataset.value ? "open" : "closed"; },
      "@click"() {
        if (!o.viewport) return;
        const value = this.$el.dataset.value;
        if (this.value === value) this.close();
        else this.open(value, this.$el);
      },
      "@mouseenter"() {
        if (!o.hover) return;
        const value = this.$el.dataset.value;
        const trigger = this.$el;
        schedule(() => this.open(value, trigger), this.value ? 0 : o.openDelay);
      },
      "@mouseleave"() { if (o.hover) schedule(() => this.close(), o.closeDelay); },
      "@keydown.down.prevent"() {
        const value = this.$el.dataset.value;
        this.open(value, this.$el);
        this.$nextTick(() => {
          const link = this.panel(value)?.querySelector("a[href], button:not(:disabled)");
          if (link) link.focus();
        });
      },
    },

    content: {
      ":data-state"() { return this.value === this.$el.dataset.value ? "open" : "closed"; },
      ":hidden"() { return o.viewport && this.value !== this.$el.dataset.value; },
      "@mouseenter"() { clearTimeout(timer); },
      "@mouseleave"() { if (o.hover) schedule(() => this.close(), o.closeDelay); },
      "@toggle"(event) {
        const value = this.$el.dataset.value;
        if (event.newState === "open") this.value = value;
        else if (this.value === value) this.value = null;
      },
    },

    viewport: {
      ":data-state"() { return this.value ? "open" : "closed"; },
      "@mouseenter"() { clearTimeout(timer); },
      "@mouseleave"() { if (o.hover) schedule(() => this.close(), o.closeDelay); },
      "@toggle"(event) { if (event.newState === "closed") this.value = null; },
    },

    init() { root = this.$el; },

    part(name) {
      return [...root.querySelectorAll(`[data-scope=navigation-menu][data-part=${name}]`)]
        .filter((e) => e.closest("[data-scope=navigation-menu][data-part=root]") === root);
    },

    panel(value) { return this.part("content").find((e) => e.dataset.value === value); },

    open(value, trigger) {
      clearTimeout(timer);
      const popover = o.viewport ? this.part("viewport")[0] : this.panel(value);
      if (!popover) return;
      this.value = value;
      if (!popover.matches(":popover-open")) {
        try { popover.showPopover({ source: trigger }); } catch { popover.showPopover(); }
      }
      if (o.viewport) this.$nextTick(() => this.resize(popover, this.panel(value)));
    },

    close() {
      clearTimeout(timer);
      const popover = o.viewport ? this.part("viewport")[0] : this.panel(this.value);
      if (popover && popover.matches(":popover-open")) popover.hidePopover();
      this.value = null;
    },

    // resize sets the viewport to the open panel's size, so it transitions
    // from one panel's size to the next.
    resize(viewport, panel) {
      if (!panel) return;
      Object.assign(viewport.style, { width: `${panel.offsetWidth}px`, height: `${panel.offsetHeight}px` });
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixNavigationMenu", gomixNavigationMenu));
