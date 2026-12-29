// Hides a closable alert when its close button is clicked. The listener is
// on the document, so alerts added later, such as by htmx, work too.
document.addEventListener("click", (event) => {
  const close = event.target.closest("[data-alert-close]");
  const alert = close && close.closest('[data-scope="alert"][data-part="root"]');
  if (alert) alert.hidden = true;
});
