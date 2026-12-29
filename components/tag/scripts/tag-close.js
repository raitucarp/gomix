// Removes a tag when its close trigger is pressed. The tag first
// dispatches a bubbling, cancelable "tag-close" event; a listener that
// keeps the tag, or removes it on the server, calls preventDefault. Focus
// moves to the close trigger of the next tag in the same container, or the
// previous one's, so that keyboard users stay in the list.
document.addEventListener("click", (event) => {
  const trigger = event.target.closest('[data-scope="tag"][data-part="close-trigger"]');
  if (!trigger || trigger.disabled) return;
  const tag = trigger.closest('[data-scope="tag"][data-part="root"]');
  if (!tag) return;

  const close = new CustomEvent("tag-close", { bubbles: true, cancelable: true });
  if (!tag.dispatchEvent(close)) return;

  const container = tag.parentElement || document;
  const triggers = [...container.querySelectorAll('[data-scope="tag"][data-part="close-trigger"]')]
    .filter((other) => other === trigger || (!other.disabled && !other.closest("[hidden]")));
  const index = triggers.indexOf(trigger);
  const next = triggers[index + 1] || triggers[index - 1];
  tag.hidden = true;
  if (next && trigger.contains(document.activeElement)) next.focus();
});
