// A kanban board whose cards move by dragging or by keyboard. Space or
// Enter picks a card up, the arrow keys move it within its column and to
// the columns beside it, Space or Enter drops it and Escape puts it back.
// Each move is announced in the board's live region. A drop fills the
// board's save form with the card, its column and its place, and submits
// it: htmx sends it in the background when it is on the page, and the
// page posts it otherwise. A save that fails puts the card back.
//
// Put x-data="gomixKanban()" on the root, x-bind="card" on each card,
// x-bind="list" on each column's list of cards, and x-bind="moveForm" on
// each card's form for pages without JavaScript, which it hides.
function gomixKanban() {
  let root;
  // The card picked up, and where it came from.
  let grabbed = null;
  let origin = null;
  // The last saved move, to undo when the server refuses it.
  let saved = null;

  const cardsOf = (list) => Array.from(list.querySelectorAll(":scope > [data-part=card]"));
  const lists = () => Array.from(root.querySelectorAll("[data-part=list]"));
  const columnOf = (card) => card.closest("[data-part=column]");
  const nameOf = (card) => (card.querySelector("[data-part=card-title]") || card).textContent.trim();
  const columnNameOf = (column) => (column.querySelector("[data-part=column-title]") || column).textContent.trim();
  const placeOf = (card) => ({ list: card.parentElement, next: card.nextElementSibling });
  const putBack = (card, place) => place.list.insertBefore(card, place.next && place.next.parentElement === place.list ? place.next : null);
  const rightToLeft = () => getComputedStyle(root).direction === "rtl";

  return {
    init() {
      root = this.$root;
      const form = root.querySelector("[data-part=save]");
      if (form) {
        // A move the server refuses, or never hears of, is put back.
        const cancel = () => {
          if (!saved) return;
          putBack(saved.card, saved.origin);
          this.announce(this.$gomixSay("move-cancelled", { card: nameOf(saved.card) }));
          saved = null;
        };
        form.addEventListener("htmx:after:request", (event) => {
          const response = event.detail.ctx.response;
          if (!response || response.status < 200 || response.status >= 300) cancel();
        });
        form.addEventListener("htmx:error", cancel);
      }
    },

    card: {
      "@keydown"(event) { this.key(event, this.$el); },
      "@dragstart"(event) {
        grabbed = this.$el;
        origin = placeOf(grabbed);
        grabbed.setAttribute("data-dragging", "");
        event.dataTransfer.effectAllowed = "move";
        event.dataTransfer.setData("text/plain", grabbed.dataset.card);
      },
      "@dragend"(event) {
        const card = this.$el;
        card.removeAttribute("data-dragging");
        if (grabbed && event.dataTransfer.dropEffect === "none") putBack(card, origin);
        grabbed = null;
      },
    },

    list: {
      "@dragover"(event) {
        if (!grabbed) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = "move";
        const list = this.$el;
        const after = cardsOf(list).find((card) => {
          if (card === grabbed) return false;
          const box = card.getBoundingClientRect();
          return event.clientY < box.top + box.height / 2;
        });
        if (after !== grabbed.nextElementSibling || grabbed.parentElement !== list) list.insertBefore(grabbed, after || null);
      },
      "@drop"(event) {
        if (!grabbed) return;
        event.preventDefault();
        this.drop(grabbed);
      },
    },

    moveForm: {
      ":hidden"() { return true; },
    },

    key(event, card) {
      if (event.target !== card) return;
      const held = grabbed === card;
      if (event.key === " " || event.key === "Enter") {
        event.preventDefault();
        if (held) {
          this.drop(card);
        } else {
          grabbed = card;
          origin = placeOf(card);
          card.setAttribute("data-grabbed", "");
          this.announce(this.$gomixSay("card-picked-up", { card: nameOf(card) }));
        }
        return;
      }
      if (!held) return;
      if (event.key === "Escape") {
        event.preventDefault();
        putBack(card, origin);
        this.release(card);
        this.announce(this.$gomixSay("move-cancelled", { card: nameOf(card) }));
        return;
      }
      const backward = rightToLeft() ? "ArrowRight" : "ArrowLeft";
      const forward = rightToLeft() ? "ArrowLeft" : "ArrowRight";
      const list = card.parentElement;
      if (event.key === "ArrowUp" && card.previousElementSibling) {
        list.insertBefore(card, card.previousElementSibling);
      } else if (event.key === "ArrowDown" && card.nextElementSibling) {
        list.insertBefore(card, card.nextElementSibling.nextElementSibling);
      } else if (event.key === backward || event.key === forward) {
        const all = lists();
        const target = all[all.indexOf(list) + (event.key === forward ? 1 : -1)];
        if (!target) return;
        const index = cardsOf(list).indexOf(card);
        target.insertBefore(card, cardsOf(target)[index] || null);
      } else {
        return;
      }
      event.preventDefault();
      card.focus();
      this.announceMove(card);
    },

    drop(card) {
      const moved = card.parentElement !== origin.list || card.nextElementSibling !== origin.next;
      const from = origin;
      this.release(card);
      this.announceMove(card);
      if (moved) this.save(card, from);
    },

    release(card) {
      card.removeAttribute("data-grabbed");
      card.removeAttribute("data-dragging");
      grabbed = null;
      card.focus();
    },

    announceMove(card) {
      const cards = cardsOf(card.parentElement);
      this.announce(this.$gomixSay("card-moved", {
        card: nameOf(card),
        column: columnNameOf(columnOf(card)),
        position: cards.indexOf(card) + 1,
        total: cards.length,
      }));
    },

    save(card, from) {
      const form = root.querySelector("[data-part=save]");
      if (!form) return;
      form.elements.card.value = card.dataset.card;
      form.elements.column.value = columnOf(card).dataset.column;
      form.elements.position.value = cardsOf(card.parentElement).indexOf(card);
      saved = { card, origin: from };
      form.requestSubmit();
    },

    announce(message) {
      const region = root.querySelector("[data-part=status]");
      if (region) region.textContent = message;
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixKanban", gomixKanban));
