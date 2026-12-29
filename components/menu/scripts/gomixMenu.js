// A menu button (WAI-ARIA menu button pattern) on top of native popovers.
// The trigger and submenu items open their lists through popovertarget;
// each list is a gomixRovingFocus group for the arrow keys, Home, End and
// typeahead. This adds the rest: opening with the arrow keys, focusing the
// first or last item on open, keeping aria-expanded current, checking
// checkbox and radio items, opening and closing submenus with the right
// and left arrow keys and by hovering, and closing the whole menu when an
// item is chosen or Tab leaves it.
//
// Put x-data="gomixMenu" on the menu's root.
function gomixMenu() {
  return {
    focusOnOpen: "first",

    init() {
      const root = this.$root;
      root.addEventListener("toggle", (event) => this.toggled(event), true);
      root.addEventListener("keydown", (event) => this.keydown(event));
      root.addEventListener("click", (event) => this.click(event));
      root.addEventListener("pointermove", (event) => this.hover(event));
    },

    // trigger is the button that opens the top list.
    trigger() {
      return [...this.$root.querySelectorAll("[data-part=trigger]")]
        .find((element) => element.closest("[x-data]") === this.$root);
    },

    // topList is the list the trigger opens.
    topList() {
      const trigger = this.trigger();
      return trigger && document.getElementById(trigger.getAttribute("popovertarget"));
    },

    // invokerOf is the button that opens list.
    invokerOf(list) {
      return this.$root.querySelector(`[popovertarget="${CSS.escape(list.id)}"]`);
    },

    // itemsOf are the items of list that can take focus, without those of
    // its submenus.
    itemsOf(list) {
      return [...list.querySelectorAll("[role^=menuitem]")].filter((item) =>
        item.closest("[role=menu]") === list && !item.matches(":disabled, [aria-disabled=true]"));
    },

    open(list) {
      return list.matches(":popover-open");
    },

    toggled(event) {
      const list = event.target;
      if (list.getAttribute("role") !== "menu") return;
      const invoker = this.invokerOf(list);
      const opened = event.newState === "open";
      if (invoker) invoker.setAttribute("aria-expanded", opened ? "true" : "false");
      if (opened) {
        const items = this.itemsOf(list);
        const item = { first: items[0], last: items.at(-1) }[this.focusOnOpen];
        this.focusOnOpen = "first";
        if (item) item.focus();
      } else if (invoker && (!document.activeElement || document.activeElement === document.body)) {
        invoker.focus();
      }
    },

    keydown(event) {
      const trigger = this.trigger();
      const rtl = getComputedStyle(this.$root).direction === "rtl";
      const forward = rtl ? "ArrowLeft" : "ArrowRight";
      const back = rtl ? "ArrowRight" : "ArrowLeft";

      if (event.target === trigger && (event.key === "ArrowDown" || event.key === "ArrowUp")) {
        event.preventDefault();
        const list = this.topList();
        if (!list) return;
        this.focusOnOpen = event.key === "ArrowUp" ? "last" : "first";
        if (this.open(list)) {
          const items = this.itemsOf(list);
          (this.focusOnOpen === "last" ? items.at(-1) : items[0])?.focus();
          this.focusOnOpen = "first";
        } else {
          list.showPopover();
        }
        return;
      }

      const list = event.target.closest("[role=menu]");
      if (!list) return;
      const item = event.target.closest("[role^=menuitem]");
      if (event.key === forward && item && item.getAttribute("aria-haspopup") === "menu") {
        event.preventDefault();
        const submenu = document.getElementById(item.getAttribute("popovertarget"));
        if (submenu && !this.open(submenu)) submenu.showPopover();
        else if (submenu) this.itemsOf(submenu)[0]?.focus();
      } else if (event.key === back && list !== this.topList()) {
        event.preventDefault();
        const invoker = this.invokerOf(list);
        list.hidePopover();
        invoker?.focus();
      } else if (event.key === "Tab") {
        const top = this.topList();
        if (top && this.open(top)) top.hidePopover();
      }
    },

    click(event) {
      const item = event.target.closest("[role^=menuitem]");
      if (!item || item.matches(":disabled, [aria-disabled=true]")) return;
      const role = item.getAttribute("role");
      if (item.getAttribute("aria-haspopup") === "menu") return;
      if (role === "menuitemcheckbox") {
        item.setAttribute("aria-checked", item.getAttribute("aria-checked") === "true" ? "false" : "true");
        return;
      }
      if (role === "menuitemradio") {
        const group = item.closest("[role=group], [role=menu]");
        group.querySelectorAll("[role=menuitemradio]").forEach((radio) => {
          if (radio.closest("[role=group], [role=menu]") === group) radio.setAttribute("aria-checked", radio === item ? "true" : "false");
        });
        return;
      }
      const top = this.topList();
      if (top && this.open(top)) top.hidePopover();
    },

    hover(event) {
      const item = event.target.closest("[role^=menuitem]");
      if (!item || item === document.activeElement || item.matches(":disabled, [aria-disabled=true]")) return;
      const list = item.closest("[role=menu]");
      item.focus({ preventScroll: true });
      list.querySelectorAll("[role=menu]").forEach((submenu) => {
        if (this.open(submenu) && submenu.parentElement.closest("[role=menu]") === list && this.invokerOf(submenu) !== item) {
          submenu.hidePopover();
        }
      });
      if (item.getAttribute("aria-haspopup") === "menu") {
        const submenu = document.getElementById(item.getAttribute("popovertarget"));
        if (submenu && !this.open(submenu)) {
          this.focusOnOpen = "none";
          submenu.showPopover();
        }
      }
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixMenu", gomixMenu));
