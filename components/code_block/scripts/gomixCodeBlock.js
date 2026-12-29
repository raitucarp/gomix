// Copies a code block's code when its copy button is pressed: the text of
// every line, without its line number, joined by newlines. For two seconds
// the button shows a check mark and the block's status region announces
// the button's data-copied-label.
function gomixCodeBlock() {
  const block = '[data-scope="code-block"]';

  const lineText = (line) => [...line.childNodes]
    .filter((node) => !(node.nodeType === Node.ELEMENT_NODE && node.getAttribute("aria-hidden") === "true"))
    .map((node) => node.textContent)
    .join("");

  document.addEventListener("click", async (event) => {
    const trigger = event.target.closest(block + '[data-part="copy-trigger"]');
    if (!trigger || !navigator.clipboard) return;
    const root = trigger.closest(block + '[data-part="root"]');
    const code = [...root.querySelectorAll("[data-line]")].map(lineText).join("\n");
    try {
      await navigator.clipboard.writeText(code);
    } catch (error) {
      return;
    }

    const status = root.querySelector(block + '[data-part="copy-status"]');
    trigger.setAttribute("data-copied", "");
    if (status) status.textContent = trigger.dataset.copiedLabel || "";
    clearTimeout(trigger.gomixCopiedTimer);
    trigger.gomixCopiedTimer = setTimeout(() => {
      trigger.removeAttribute("data-copied");
      if (status) status.textContent = "";
    }, 2000);
  });
}

gomixCodeBlock();
