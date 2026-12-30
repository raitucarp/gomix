// What a modal dialog element needs beyond showModal: clicking the
// backdrop closes it where the browser lacks the closedby attribute, or
// where the dialog fills the viewport and so is its own backdrop; the page
// behind it stops scrolling while it is open; and it can open on load.
//
// Put x-data="gomixModal({...})" on the dialog element.
function gomixModal(options) {
  const settings = Object.assign({ lightDismiss: true, preventScroll: true, open: false }, options || {});
  return {
    init() {
      const dialog = this.$el;

      dialog.addEventListener("click", (event) => {
        if (settings.lightDismiss && event.target === dialog && gomixModalOutsidePanel(dialog, event)) {
          dialog.close();
        }
      });

      if (settings.preventScroll) {
        const update = () => gomixModalLockScroll(dialog, dialog.open && dialog.matches(":modal"));
        new MutationObserver(update).observe(dialog, { attributes: true, attributeFilter: ["open"] });
        dialog.addEventListener("close", update);
      }

      if (settings.open) this.$nextTick(() => { if (!dialog.open) dialog.showModal(); });
    },
  };
}

// gomixModalOutsidePanel reports whether a click on the dialog element
// itself landed outside its visible panel: the content part when the
// dialog fills the viewport, the dialog box otherwise.
function gomixModalOutsidePanel(dialog, event) {
  const content = dialog.querySelector(":scope > [data-part=content]");
  const panel = content && content.getBoundingClientRect().width > 0 ? content : dialog;
  const box = panel.getBoundingClientRect();
  return event.clientX < box.left || event.clientX > box.right || event.clientY < box.top || event.clientY > box.bottom;
}

// gomixModalLockedBy holds the open dialogs that keep the page from
// scrolling.
const gomixModalLockedBy = new Set();

function gomixModalLockScroll(dialog, locked) {
  if (locked) gomixModalLockedBy.add(dialog);
  else gomixModalLockedBy.delete(dialog);
  document.documentElement.style.overflow = gomixModalLockedBy.size ? "hidden" : "";
}

document.addEventListener("alpine:init", () => Alpine.data("gomixModal", gomixModal));
