// An action bar that shows while items are selected. With a selection
// name it follows the checkboxes of that name anywhere on the page: it
// shows while any is checked, writes how many into its selection count
// parts, and its close trigger or Escape unchecks them all. Without one,
// the page opens and closes it, or it opens on load.
//
// Put x-data="gomixActionBar(options)" on the bar's popover element.
function gomixActionBar(options) {
  return {
    init() {
      const bar = this.$root;
      bar.addEventListener("click", (event) => {
        if (event.target.closest("[data-part=close-trigger]")) this.clear();
      });
      bar.addEventListener("keydown", (event) => {
        if (event.key === "Escape") {
          event.preventDefault();
          this.clear();
        }
      });
      if (options.selection) {
        this.followed = (event) => {
          if (!bar.isConnected) {
            this.destroy();
            return;
          }
          if (event.target.matches(this.selector())) this.update();
        };
        document.addEventListener("change", this.followed);
        this.update();
      } else if (options.open) {
        this.show();
      }
    },

    // destroy stops following the checkboxes once the bar leaves the
    // page, as when a playground swaps in another version of it: Alpine
    // calls it, and so does the next change after the bar has gone.
    destroy() {
      if (this.followed) document.removeEventListener("change", this.followed);
    },

    selector() {
      return `input[type=checkbox][name="${CSS.escape(options.selection)}"]`;
    },

    checked() {
      return [...document.querySelectorAll(this.selector())].filter((box) => box.checked);
    },

    update() {
      const count = this.checked().length;
      this.$root.querySelectorAll("[data-part=selection-count]").forEach((part) => {
        part.textContent = String(count);
      });
      if (count > 0) this.show();
      else this.hide();
    },

    show() {
      if (!this.$root.matches(":popover-open")) this.$root.showPopover();
    },

    hide() {
      if (this.$root.matches(":popover-open")) this.$root.hidePopover();
    },

    // clear unchecks the followed checkboxes and hides the bar, returning
    // focus to the last checkbox when focus was in the bar.
    clear() {
      const boxes = options.selection ? this.checked() : [];
      const hadFocus = this.$root.contains(document.activeElement);
      boxes.forEach((box) => {
        box.checked = false;
        box.dispatchEvent(new Event("change", { bubbles: true }));
      });
      this.hide();
      if (hadFocus && boxes.length > 0) boxes.at(-1).focus();
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixActionBar", gomixActionBar));
