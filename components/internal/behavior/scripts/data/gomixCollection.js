// A selection model: one selected value or, with multiple, a list of them.
//
// Put x-data="gomixCollection({...})" on the root, and x-bind="item" with
// data-value on each selectable item.
function gomixCollection(options) {
  const o = options || {};
  const multiple = !!o.multiple;
  return {
    value: multiple ? [].concat(o.value ?? []) : (o.value ?? null),

    item: {
      ":aria-selected"() { return this.isSelected(this.$el.dataset.value) ? "true" : "false"; },
      ":data-selected"() { return this.isSelected(this.$el.dataset.value) ? "" : null; },
      "@click"() { this.toggle(this.$el.dataset.value); },
    },

    isSelected(v) {
      return multiple ? this.value.includes(v) : this.value === v;
    },

    select(v) {
      if (!multiple) { this.value = v; return; }
      if (!this.value.includes(v)) this.value = [...this.value, v];
    },

    deselect(v) {
      if (multiple) this.value = this.value.filter((x) => x !== v);
      else if (this.value === v) this.value = null;
    },

    toggle(v) {
      if (this.isSelected(v)) this.deselect(v);
      else this.select(v);
    },

    clear() {
      this.value = multiple ? [] : null;
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixCollection", gomixCollection));
