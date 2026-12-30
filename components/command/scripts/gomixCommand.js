// A command palette: a search input over a list of commands, grouped,
// filtered by every typed word as the user types. Focus stays in the
// input; the arrow keys move the highlight, announced through
// aria-activedescendant, and Enter runs the highlighted command: it
// follows the command's link, if it has one, and dispatches a
// gomix-command event with the command's value. Inside a dialog, running
// a command closes the dialog.
//
// Put x-data="gomixCommand({...})" and x-bind="root" on the root and
// x-bind="input", "option" and "empty" on the parts.
function gomixCommand(options) {
  const o = Object.assign({ filter: "words", loop: true }, options || {});
  return Object.assign(gomixListbox(Object.assign({}, o, { typeahead: false, multiple: false })), {
    text: "",

    init() {
      this.initListbox();
      this.$nextTick(() => this.first());
    },

    input: {
      ":aria-activedescendant"() { return this.activeDescendant(); },
      "@input"(event) {
        this.text = event.target.value;
        this.filter(this.text);
        this.first();
      },
      "@keydown"(event) { this.onInputKeydown(event); },
    },

    // In a command palette the highlighted command is the selected one.
    option: {
      ":aria-selected"() { return this.highlighted === this.$el.dataset.value ? "true" : "false"; },
      ":data-highlighted"() { return this.highlighted === this.$el.dataset.value ? "" : null; },
      "@mousedown"(event) { event.preventDefault(); },
      "@pointermove"() { if (this.enabled(this.$el)) this.highlighted = this.$el.dataset.value; },
      "@click"() { this.choose(this.$el); },
    },

    empty: {
      ":hidden"() { return this.matches !== 0; },
    },

    root: {
      ":data-filtering"() { return this.text ? "" : null; },
      "@gomix-command-reset"() { this.reset(); },
      // Commands htmx loads later are filtered by what is already typed.
      "@htmx:after-settle"() {
        this.filter(this.text);
        this.first();
      },
    },

    // reset empties the input and shows every command again.
    reset() {
      const input = this.$root.querySelector("[data-part=input]");
      input.value = "";
      this.text = "";
      this.filter("");
      this.first();
    },

    onChoose(e) {
      this.$dispatch("gomix-command", { value: e.dataset.value });
      if (e.dataset.href) this.follow(e.dataset.href);
      const dialog = this.$root.closest("dialog");
      if (dialog) dialog.close();
    },

    // follow goes to address as a click on a link to it would, so a script
    // that handles links, such as the router, handles it too.
    follow(address) {
      const link = document.createElement("a");
      link.href = address;
      link.hidden = true;
      document.body.append(link);
      link.click();
      link.remove();
    },

    onInputKeydown(event) {
      const key = event.key;
      if (key === "ArrowDown" || key === "ArrowUp") {
        event.preventDefault();
        this.move(key === "ArrowDown" ? 1 : -1);
      } else if ((key === "Home" || key === "End") && (event.ctrlKey || event.metaKey)) {
        event.preventDefault();
        key === "Home" ? this.first() : this.last();
      } else if (key === "Enter") {
        event.preventDefault();
        this.choose(this.highlightedOption());
      } else if (key === "Escape" && this.text) {
        event.preventDefault();
        event.stopPropagation();
        this.reset();
      }
    },
  });
}

document.addEventListener("alpine:init", () => Alpine.data("gomixCommand", gomixCommand));
