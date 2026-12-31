// Pagination without links: the page changes in place. The server renders
// one slot per entry of the page range; each slot holds a page button and
// an ellipsis, and shows one of them for the entry the range puts there.
// Each change of page is dispatched as a page-change event and can be
// bound with x-model, since the root is x-modelable on page.
//
// Put x-data="gomixPagination({...})" on the root, x-bind="pageItem" and
// x-bind="ellipsis" with data-slot on each slot's button and ellipsis,
// x-bind="previous" and x-bind="next" on the triggers, and
// x-bind="pageText" on the page text.
function gomixPagination(options) {
  const o = Object.assign({ page: 1, totalPages: 1, siblingCount: 1, boundaryCount: 1 }, options || {});
  const numbers = (first, last) => Array.from({ length: Math.max(0, last - first + 1) }, (_, i) => first + i);

  // The same range as pageRange in pages.go; 0 is an ellipsis.
  const pageRange = (page) => {
    const total = o.totalPages;
    const sibling = o.siblingCount;
    const boundary = o.boundaryCount;
    if (total <= 2 * boundary + 2 * sibling + 3) return numbers(1, total);
    const startPages = numbers(1, Math.min(boundary, total));
    const endPages = numbers(Math.max(total - boundary + 1, boundary + 1), total);
    const siblingsStart = Math.max(Math.min(page - sibling, total - boundary - 2 * sibling - 1), boundary + 2);
    const siblingsEnd = Math.min(Math.max(page + sibling, boundary + 2 * sibling + 2), total - boundary - 1);
    const pages = [...startPages];
    if (siblingsStart > boundary + 2) pages.push(0);
    else if (boundary + 1 < total - boundary) pages.push(boundary + 1);
    pages.push(...numbers(siblingsStart, siblingsEnd));
    if (siblingsEnd < total - boundary - 1) pages.push(0);
    else if (total - boundary > boundary) pages.push(total - boundary);
    return pages.concat(endPages);
  };

  return {
    page: o.page,

    entry(el) { return pageRange(this.page)[Number(el.dataset.slot)]; },

    pageItem: {
      ":hidden"() { return this.entry(this.$el) === 0; },
      ":aria-current"() { return this.entry(this.$el) === this.page ? "page" : null; },
      ":aria-label"() { return this.$gomixSay("page-number", { page: this.entry(this.$el) }); },
      "x-text"() { return this.entry(this.$el); },
      "@click"() { this.goTo(this.entry(this.$el)); },
    },

    ellipsis: {
      ":hidden"() { return this.entry(this.$el) !== 0; },
    },

    previous: {
      ":disabled"() { return this.page <= 1; },
      "@click"() { this.goTo(this.page - 1); },
    },

    next: {
      ":disabled"() { return this.page >= o.totalPages; },
      "@click"() { this.goTo(this.page + 1); },
    },

    pageText: {
      "x-text"() { return this.$gomixSay("page-of", { page: this.page, total: o.totalPages }); },
    },

    goTo(page) {
      const target = Math.max(1, Math.min(o.totalPages, page));
      if (!target || target === this.page) return;
      this.page = target;
      this.$root.dispatchEvent(new CustomEvent("page-change", { detail: { page: target }, bubbles: true }));
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixPagination", gomixPagination));
