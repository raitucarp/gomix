// Shows a popover while the user shows interest in its trigger, as Open
// UI's interest invokers do: hovering the trigger (after a delay) or
// focusing it. The popover stays while the pointer is over it and hides
// once interest ends, or on Escape. With native, the browser's interest
// invokers (interestfor) do this where supported, and this only passes on
// the delays.
//
// Put x-data="gomixInterest({...})" on the trigger.
function gomixInterest(options) {
  const settings = Object.assign({ openDelay: 400, closeDelay: 150, native: false, disabled: false }, options || {});
  return {
    timer: null,

    init() {
      const trigger = this.$el;
      if (settings.disabled) return;
      if (settings.native && "interestForElement" in HTMLButtonElement.prototype) {
        trigger.style.setProperty("interest-delay-start", `${settings.openDelay}ms`);
        trigger.style.setProperty("interest-delay-end", `${settings.closeDelay}ms`);
        return;
      }
      const target = document.getElementById(settings.target);
      if (!target) return;

      const showing = () => target.matches(":popover-open");
      const show = () => { if (!showing()) target.showPopover(); };
      const hide = () => { if (showing()) target.hidePopover(); };
      const later = (action, delay) => {
        clearTimeout(this.timer);
        this.timer = setTimeout(action, delay);
      };
      const cancel = () => clearTimeout(this.timer);

      trigger.addEventListener("pointerenter", () => later(show, settings.openDelay));
      trigger.addEventListener("pointerleave", () => later(hide, settings.closeDelay));
      trigger.addEventListener("focusin", () => { cancel(); show(); });
      const leaving = (event) => !trigger.contains(event.relatedTarget) && !target.contains(event.relatedTarget);
      trigger.addEventListener("focusout", (event) => { if (leaving(event)) { cancel(); hide(); } });
      target.addEventListener("focusout", (event) => { if (leaving(event)) { cancel(); hide(); } });
      trigger.addEventListener("pointerdown", () => { cancel(); hide(); });
      target.addEventListener("pointerenter", cancel);
      target.addEventListener("pointerleave", () => later(hide, settings.closeDelay));
      document.addEventListener("keydown", (event) => {
        if (event.key === "Escape" && showing()) { cancel(); hide(); }
      });
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixInterest", gomixInterest));
