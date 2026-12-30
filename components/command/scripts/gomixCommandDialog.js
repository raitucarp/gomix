// The dialog holding a command palette. It opens with a keyboard shortcut
// (Control or Command with a key), closes when the user clicks outside it
// where closedby="any" is not supported, opens from buttons with
// commandfor where invoker commands are not supported, and resets the
// palette whenever it closes.
//
// Put x-data="gomixCommandDialog({...})" and x-bind="dialog" on the
// dialog element.
function gomixCommandDialog(options) {
  const o = Object.assign({ hotkey: "" }, options || {});
  return {
    init() {
      if (!("command" in HTMLButtonElement.prototype)) {
        document.addEventListener("click", (event) => {
          const trigger = event.target.closest("[commandfor]");
          if (trigger && trigger.getAttribute("commandfor") === this.$el.id) this.$el.showModal();
        });
      }
    },

    dialog: {
      "@keydown.window"(event) {
        if (!o.hotkey || !(event.ctrlKey || event.metaKey) || event.key.toLocaleLowerCase() !== o.hotkey) return;
        event.preventDefault();
        this.$el.open ? this.$el.close() : this.$el.showModal();
      },
      "@click"(event) {
        if (event.target === this.$el && !("closedBy" in HTMLDialogElement.prototype)) this.$el.close();
      },
      "@close"() {
        this.$el.querySelector("[data-scope=command][data-part=root]")
          ?.dispatchEvent(new CustomEvent("gomix-command-reset"));
      },
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixCommandDialog", gomixCommandDialog));
