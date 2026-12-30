// A focus group (Open UI focusgroup): the group is one Tab stop, the arrow
// keys move between its items following the text direction, Home and End
// jump to the ends, and typing moves to the next item whose label starts
// with the typed text. Items of a nested group are left to that group.
//
// Put x-data="gomixRovingFocus({...})" and x-bind="group" on the group and
// data-roving-item on each item.
function gomixRovingFocus(options) {
  const o = Object.assign({ orientation: "both", loop: true, typeahead: true }, options || {});
  return {
    query: "",
    timer: null,

    group: {
      "@keydown"(event) { this.onKeydown(event); },
      "@focusin"(event) { this.onFocusin(event); },
    },

    init() {
      const items = this.items();
      const current = items.find((e) => e.matches(
        "[aria-selected=true], [aria-checked=true], [aria-current]:not([aria-current=false]), [data-selected]",
      )) || items[0];
      items.forEach((e) => { e.tabIndex = e === current ? 0 : -1; });
    },

    items() {
      return [...this.$root.querySelectorAll("[data-roving-item]")].filter((e) =>
        e.closest("[data-roving-group]") === this.$root &&
        !e.matches(":disabled, [data-disabled], [aria-disabled=true]"));
    },

    focusItem(el) {
      if (!el) return;
      this.items().forEach((e) => { e.tabIndex = e === el ? 0 : -1; });
      el.focus();
    },

    move(delta) {
      const items = this.items();
      if (!items.length) return;
      let i = items.indexOf(document.activeElement);
      if (i < 0) i = delta > 0 ? -1 : items.length;
      const next = i + delta;
      this.focusItem(items[o.loop
        ? (next + items.length) % items.length
        : Math.max(0, Math.min(items.length - 1, next))]);
    },

    onFocusin(event) {
      const item = event.target.closest("[data-roving-item]");
      if (item && this.items().includes(item)) {
        this.items().forEach((e) => { e.tabIndex = e === item ? 0 : -1; });
      }
    },

    onKeydown(event) {
      const horizontal = o.orientation !== "vertical";
      const vertical = o.orientation !== "horizontal";
      const rtl = getComputedStyle(this.$root).direction === "rtl";
      let delta = 0;
      switch (event.key) {
        case "ArrowRight": if (horizontal) delta = rtl ? -1 : 1; break;
        case "ArrowLeft": if (horizontal) delta = rtl ? 1 : -1; break;
        case "ArrowDown": if (vertical) delta = 1; break;
        case "ArrowUp": if (vertical) delta = -1; break;
        case "Home": event.preventDefault(); this.focusItem(this.items()[0]); return;
        case "End": event.preventDefault(); this.focusItem(this.items().at(-1)); return;
        default:
          if (o.typeahead && event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
            this.typeahead(event.key);
          }
          return;
      }
      if (delta) {
        event.preventDefault();
        this.move(delta);
      }
    },

    typeahead(key) {
      clearTimeout(this.timer);
      this.query += key.toLowerCase();
      this.timer = setTimeout(() => { this.query = ""; }, 500);
      const items = this.items();
      const from = items.indexOf(document.activeElement) + 1;
      this.focusItem(items.slice(from).concat(items.slice(0, from)).find((e) =>
        (e.dataset.label || e.textContent).trim().toLowerCase().startsWith(this.query)));
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixRovingFocus", gomixRovingFocus));
