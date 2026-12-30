// Copies a clipboard's value when its trigger is pressed. The root and
// its parts are marked with data-copied for the root's data-timeout
// milliseconds, its status announces the copied message, and the root
// dispatches a bubbling "clipboard-copy" event with the value in detail.
(() => {
  const clipboardTimers = new WeakMap();

  const writeClipboardText = async (text) => {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text);
      return;
    }
    const field = document.createElement("textarea");
    field.value = text;
    field.setAttribute("readonly", "");
    field.style.position = "fixed";
    field.style.opacity = "0";
    document.body.append(field);
    field.select();
    const copied = document.execCommand("copy");
    field.remove();
    if (!copied) throw new Error("copy was refused");
  };

  const markClipboard = (root, copied) => {
    for (const element of [root, ...root.querySelectorAll('[data-scope="clipboard"]')]) {
      if (element.closest('[data-scope="clipboard"][data-part="root"]') !== root) continue;
      element.toggleAttribute("data-copied", copied);
    }
    const status = root.querySelector('[data-scope="clipboard"][data-part="status"]');
    if (status) status.textContent = copied ? status.dataset.message : "";
  };

  document.addEventListener("click", async (event) => {
    const trigger = event.target.closest('[data-scope="clipboard"][data-part="trigger"]');
    if (!trigger || trigger.disabled) return;
    const root = trigger.closest('[data-scope="clipboard"][data-part="root"]');
    if (!root) return;

    const value = root.dataset.value ?? "";
    try {
      await writeClipboardText(value);
    } catch {
      return;
    }
    clearTimeout(clipboardTimers.get(root));
    markClipboard(root, true);
    root.dispatchEvent(new CustomEvent("clipboard-copy", { bubbles: true, detail: { value } }));
    const timeout = Number(root.dataset.timeout ?? 2000);
    clipboardTimers.set(root, setTimeout(() => markClipboard(root, false), timeout));
  });
})();
