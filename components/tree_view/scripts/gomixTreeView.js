// A tree of nested items (the WAI-ARIA tree pattern). One item at a time
// is in the tab order and the arrow keys move between the visible items:
// Right opens a branch or enters it, Left closes it or goes to its parent,
// Home and End go to the first and last items, * opens every sibling
// branch and typing finds an item by its label. Enter and Space select,
// with Shift and Control+A extending a multiple selection; with
// checkboxes, Space checks an item, and checking a branch checks every
// item inside it.
//
// Put x-data="gomixTreeView({...})" on the root, x-bind="tree" on the
// role=tree list, x-bind="item" on each treeitem, x-bind="row" on each
// item's row, x-bind="branchIndicator" and x-bind="checkbox" on its
// indicators, x-bind="group" on each nested list and x-bind="hiddenInputs"
// on the element holding the hidden form inputs.
function gomixTreeView(options) {
  const o = Object.assign({ multiple: false, checkboxes: false }, options || {});
  return {
    value: [].concat(o.value ?? []),
    expanded: [].concat(o.expanded ?? []),
    checked: [].concat(o.checked ?? []),
    focused: "",
    hasFocus: false,
    query: "",
    queryTimer: null,

    init() {
      const first = this.visible().find((e) => this.isSelected(e.dataset.value) || this.isChecked(e.dataset.value)) || this.visible()[0];
      this.focused = first ? first.dataset.value : "";
      this.$watch("value", () => this.$dispatch("gomix-value-change", { value: this.value }));
      this.$watch("checked", () => this.$dispatch("gomix-checked-change", { checked: this.checked }));
      this.$watch("expanded", () => this.$dispatch("gomix-expanded-change", { expanded: this.expanded }));
    },

    tree: {
      "@keydown"(event) { this.onKeydown(event); },
      "@focusin"(event) {
        this.hasFocus = true;
        const item = event.target.closest("[role=treeitem]");
        if (item) this.focused = item.dataset.value;
      },
      "@focusout"(event) { if (!this.$el.contains(event.relatedTarget)) this.hasFocus = false; },
    },

    item: {
      ":tabindex"() { return this.focused === this.$el.dataset.value ? "0" : "-1"; },
      ":aria-expanded"() { return this.isBranch(this.$el) ? String(this.isExpanded(this.$el.dataset.value)) : null; },
      ":aria-selected"() { return o.checkboxes ? null : String(this.isSelected(this.$el.dataset.value)); },
      ":aria-checked"() { return o.checkboxes ? this.checkState(this.$el) : null; },
    },

    row: {
      ":data-selected"() { return this.isSelected(this.itemOf(this.$el).dataset.value) ? "" : null; },
      ":data-highlighted"() { return this.hasFocus && this.focused === this.itemOf(this.$el).dataset.value ? "" : null; },
      ":data-state"() {
        const item = this.itemOf(this.$el);
        return this.isBranch(item) ? (this.isExpanded(item.dataset.value) ? "open" : "closed") : null;
      },
      "@click"(event) {
        const item = this.itemOf(this.$el);
        this.focusItem(item);
        if (!this.enabled(item)) return;
        if (event.target.closest("[data-part=item-checkbox]")) { this.toggleCheck(item); return; }
        if (this.isBranch(item) && (event.target.closest("[data-part=branch-indicator]") || o.checkboxes)) {
          this.toggleExpanded(item.dataset.value);
          return;
        }
        if (o.checkboxes) this.toggleCheck(item);
        else this.activate(item, event.shiftKey || event.ctrlKey || event.metaKey);
        if (this.isBranch(item) && !o.checkboxes) this.toggleExpanded(item.dataset.value);
      },
    },

    branchIndicator: {
      ":data-state"() { return this.isExpanded(this.itemOf(this.$el).dataset.value) ? "open" : "closed"; },
    },

    checkbox: {
      ":data-state"() {
        return { true: "checked", mixed: "indeterminate", false: "unchecked" }[this.checkState(this.itemOf(this.$el))];
      },
    },

    group: {
      ":hidden"() { return !this.isExpanded(this.itemOf(this.$el).dataset.value); },
    },

    hiddenInputs: {
      "x-init"() {
        const sync = () => this.syncInputs(this.$el);
        this.$watch("value", sync);
        this.$watch("checked", sync);
      },
    },

    itemOf(e) { return e.closest("[role=treeitem]"); },

    items() {
      return [...this.$root.querySelectorAll("[role=treeitem]")]
        .filter((e) => e.closest("[data-part=root]") === this.$root);
    },

    itemByValue(v) { return this.items().find((e) => e.dataset.value === v) || null; },

    // visible are the items not inside a closed branch, in order.
    visible() { return this.items().filter((e) => !e.parentElement.closest("[hidden]")); },

    childrenOf(item) {
      const group = item.querySelector(":scope > [role=group]");
      return group ? [...group.querySelectorAll(":scope > [role=treeitem]")] : [];
    },

    parentOf(item) {
      const group = item.parentElement.closest("[role=group]");
      return group ? this.itemOf(group) : null;
    },

    // leavesOf are the enabled items without children under item, or item
    // itself when it is one.
    leavesOf(item) {
      if (!this.isBranch(item)) return this.enabled(item) ? [item] : [];
      return [...item.querySelectorAll("[role=treeitem]")].filter((e) => !this.isBranch(e) && this.enabled(e));
    },

    isBranch(item) { return item.hasAttribute("data-branch"); },

    enabled(item) { return !!item && !item.matches("[aria-disabled=true]"); },

    isExpanded(v) { return this.expanded.includes(v); },

    isSelected(v) { return !o.checkboxes && this.value.includes(v); },

    isChecked(v) { return o.checkboxes && this.checked.includes(v); },

    checkState(item) {
      const leaves = this.leavesOf(item);
      const count = leaves.filter((e) => this.checked.includes(e.dataset.value)).length;
      if (!this.isBranch(item)) return String(this.checked.includes(item.dataset.value));
      return count === 0 ? "false" : count === leaves.length ? "true" : "mixed";
    },

    focusItem(item) {
      if (!item) return;
      this.focused = item.dataset.value;
      item.focus();
    },

    expand(v) { if (!this.isExpanded(v)) this.expanded = [...this.expanded, v]; },

    collapse(v) { this.expanded = this.expanded.filter((x) => x !== v); },

    toggleExpanded(v) { this.isExpanded(v) ? this.collapse(v) : this.expand(v); },

    // activate selects item; extend adds it to, or removes it from, a
    // multiple selection instead of replacing it.
    activate(item, extend) {
      if (!this.enabled(item)) return;
      const v = item.dataset.value;
      if (o.multiple && extend) this.value = this.isSelected(v) ? this.value.filter((x) => x !== v) : [...this.value, v];
      else this.value = [v];
    },

    toggleCheck(item) {
      const leaves = this.leavesOf(item).map((e) => e.dataset.value);
      const all = leaves.every((v) => this.checked.includes(v));
      this.checked = all ? this.checked.filter((v) => !leaves.includes(v))
        : [...this.checked, ...leaves.filter((v) => !this.checked.includes(v))];
    },

    onKeydown(event) {
      const item = this.itemOf(event.target);
      if (!item) return;
      const rtl = getComputedStyle(this.$root).direction === "rtl";
      const key = rtl ? { ArrowRight: "ArrowLeft", ArrowLeft: "ArrowRight" }[event.key] || event.key : event.key;
      const visible = this.visible();
      const index = visible.indexOf(item);
      const v = item.dataset.value;
      const handled = () => { event.preventDefault(); event.stopPropagation(); };

      if (key === "ArrowDown" || key === "ArrowUp") {
        handled();
        const next = visible[index + (key === "ArrowDown" ? 1 : -1)];
        this.focusItem(next);
        if (next && event.shiftKey && o.multiple && !o.checkboxes) this.activate(next, true);
      } else if (key === "ArrowRight") {
        handled();
        if (!this.isBranch(item)) return;
        if (!this.isExpanded(v)) this.expand(v);
        else this.focusItem(this.childrenOf(item)[0]);
      } else if (key === "ArrowLeft") {
        handled();
        if (this.isBranch(item) && this.isExpanded(v)) this.collapse(v);
        else this.focusItem(this.parentOf(item));
      } else if (key === "Home" || key === "End") {
        handled();
        this.focusItem(key === "Home" ? visible[0] : visible.at(-1));
      } else if (key === "Enter" || key === " ") {
        handled();
        if (o.checkboxes) { if (this.enabled(item)) this.toggleCheck(item); return; }
        this.activate(item, key === " " && o.multiple);
      } else if (key === "*") {
        handled();
        const siblings = this.parentOf(item) ? this.childrenOf(this.parentOf(item)) : [...item.parentElement.querySelectorAll(":scope > [role=treeitem]")];
        siblings.filter((e) => this.isBranch(e)).forEach((e) => this.expand(e.dataset.value));
      } else if (key === "a" && (event.ctrlKey || event.metaKey) && o.multiple && !o.checkboxes) {
        handled();
        const all = visible.filter((e) => this.enabled(e)).map((e) => e.dataset.value);
        this.value = all.every((x) => this.value.includes(x)) ? [] : all;
      } else if (event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
        this.typeahead(event.key, visible, index);
      }
    },

    typeahead(key, visible, index) {
      clearTimeout(this.queryTimer);
      this.query += key.toLocaleLowerCase();
      this.queryTimer = setTimeout(() => { this.query = ""; }, 500);
      const from = index + (this.query.length > 1 ? 0 : 1);
      const found = visible.slice(from).concat(visible.slice(0, from))
        .find((e) => (e.dataset.label || "").toLocaleLowerCase().startsWith(this.query));
      this.focusItem(found);
    },

    // syncInputs keeps one hidden input per selected, or checked, value in
    // box, so forms submit it.
    syncInputs(box) {
      const values = o.checkboxes ? this.checked : this.value;
      box.replaceChildren(...values.map((v) => {
        const input = document.createElement("input");
        input.type = "hidden";
        input.name = box.dataset.name;
        input.value = v;
        return input;
      }));
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixTreeView", gomixTreeView));
