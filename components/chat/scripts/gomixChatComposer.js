// Lets a chat composer send its message on Enter, keeping Shift+Enter for
// a new line, and empties it for the next message once htmx has sent it.
(() => {
  const composerOf = (target) =>
    target instanceof Element ? target.closest('form[data-scope="chat-composer"][data-part="root"]') : null;

  document.addEventListener("keydown", (event) => {
    const field = event.target;
    if (event.key !== "Enter" || event.shiftKey || event.isComposing) return;
    if (!(field instanceof HTMLTextAreaElement) || !field.hasAttribute("data-submit-on-enter")) return;
    const composer = composerOf(field);
    if (!composer) return;
    event.preventDefault();
    if (field.value.trim() !== "") composer.requestSubmit();
  });

  document.addEventListener("htmx:afterRequest", (event) => {
    const composer = composerOf(event.target);
    if (!composer || composer !== event.target || !event.detail.successful) return;
    composer.reset();
    const field = composer.querySelector("textarea[data-submit-on-enter]");
    if (!field) return;
    // The field shrinks back to one line, and is ready for the next message.
    field.dispatchEvent(new Event("input", { bubbles: true }));
    field.focus();
  });
})();
