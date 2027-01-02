// A long list that keeps only the rows in view in the page. Every row is
// the same height, so the rows above and below the window become padding
// of that height. The rows the server rendered are the first page; as
// the reader nears the end, the next page is fetched from the address,
// with offset and limit added, as rows the server renders the same way.
// A page with fewer rows than asked for is the last.
//
// Put x-data="gomixVirtualList({...})" on the root, x-bind="viewport" on
// the scrolling element, x-bind="list" on the list inside it, and
// x-bind="more" on the link to the next page, which it hides.
function gomixVirtualList(options) {
  const o = Object.assign({ address: "", rowHeight: 48, pageSize: 50, total: -1, overscan: 5 }, options || {});
  // Every row fetched so far, as markup; only a window of them is in the page.
  const rows = [];
  let list;
  let viewport;
  let fetching = false;
  let ended = false;

  return {
    first: 0,
    last: 0,

    init() {
      list = this.$root.querySelector("[data-part=list]");
      viewport = this.$root.querySelector("[data-part=viewport]");
      for (const row of list.children) rows.push(row.outerHTML);
      ended = !o.address || (o.total >= 0 && rows.length >= o.total);
      this.draw();
    },

    viewport: {
      "@scroll.passive"() { this.draw(); },
    },

    list: {
      ":style"() {
        const count = o.total >= 0 ? o.total : rows.length;
        return {
          paddingBlockStart: this.first * o.rowHeight + "px",
          paddingBlockEnd: Math.max(0, count - this.last) * o.rowHeight + "px",
        };
      },
    },

    more: {
      ":hidden"() { return true; },
    },

    // draw puts the rows in view, and a few either side, in the list.
    draw() {
      const top = Math.floor(viewport.scrollTop / o.rowHeight);
      const shown = Math.ceil(viewport.clientHeight / o.rowHeight);
      const first = Math.max(0, top - o.overscan);
      const last = Math.min(rows.length, top + shown + o.overscan);
      if (first !== this.first || last !== this.last || list.children.length !== last - first) {
        const focused = list.contains(document.activeElement) ? document.activeElement.getAttribute("aria-posinset") : null;
        list.innerHTML = rows.slice(first, last).join("");
        for (const row of list.children) row.style.blockSize = o.rowHeight + "px";
        this.first = first;
        this.last = last;
        if (focused) {
          const again = list.querySelector('[aria-posinset="' + focused + '"]');
          if (again) again.focus();
        }
      }
      if (!ended && !fetching && top + shown + o.overscan >= rows.length) this.fetch();
    },

    async fetch() {
      fetching = true;
      this.announce(this.$gomixSay("loading-more", {}));
      try {
        const address = new URL(o.address, document.baseURI);
        address.searchParams.set("offset", rows.length);
        address.searchParams.set("limit", o.pageSize);
        const answer = await fetch(address, { headers: { Accept: "text/html" } });
        if (!answer.ok) throw new Error(answer.statusText);
        const page = document.createElement("template");
        page.innerHTML = await answer.text();
        const fetched = Array.from(page.content.querySelectorAll("[data-part=row]"));
        for (const row of fetched) rows.push(row.outerHTML);
        if (fetched.length < o.pageSize || (o.total >= 0 && rows.length >= o.total)) ended = true;
        this.announce(this.$gomixSay("rows-loaded", { count: fetched.length }));
      } catch (error) {
        ended = true;
        this.announce("");
      } finally {
        fetching = false;
      }
      this.draw();
    },

    announce(message) {
      const region = this.$root.querySelector("[data-part=status]");
      if (region) region.textContent = message;
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixVirtualList", gomixVirtualList));
