// Runs the invoker commands of buttons (the commandfor and command
// attributes) in browsers that do not support them yet, so a dialog or
// popover trigger works everywhere. Where the browser supports them, this
// does nothing.
(() => {
  if ("command" in HTMLButtonElement.prototype) return;

  const commands = {
    "show-modal": (target) => { if (!target.open) target.showModal(); },
    "close": (target) => { if (target.open) target.close(); },
    "request-close": (target) => {
      if (!target.open) return;
      if (target.requestClose) target.requestClose();
      else target.close();
    },
    "toggle-popover": (target) => target.togglePopover(),
    "show-popover": (target) => { if (!target.matches(":popover-open")) target.showPopover(); },
    "hide-popover": (target) => { if (target.matches(":popover-open")) target.hidePopover(); },
  };

  document.addEventListener("click", (event) => {
    const button = event.target.closest("button[commandfor][command]");
    if (!button || button.disabled) return;
    const run = commands[button.getAttribute("command")];
    const target = document.getElementById(button.getAttribute("commandfor"));
    if (run && target) run(target);
  });
})();
