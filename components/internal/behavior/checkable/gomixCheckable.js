// Native checkboxes and radio buttons have no read-only state and no
// indeterminate attribute. A checkable input with data-readonly keeps its
// state when clicked or toggled with Space, and a checkbox with
// data-indeterminate shows as mixed until the user changes it. Both still
// submit like any other input; without this script they render the same
// and only lose the guard.
(() => {
  const isInput = (target, selector) => target instanceof HTMLInputElement && target.matches(selector);

  document.addEventListener("click", (event) => {
    if (isInput(event.target, "[type=checkbox][data-readonly], [type=radio][data-readonly]")) {
      event.preventDefault();
    }
  });

  document.addEventListener("change", (event) => {
    if (isInput(event.target, "[data-indeterminate]")) {
      event.target.removeAttribute("data-indeterminate");
    }
  });

  const markIndeterminate = () => {
    document.querySelectorAll("input[type=checkbox][data-indeterminate]").forEach((input) => {
      input.indeterminate = true;
    });
  };
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", markIndeterminate);
  } else {
    markIndeterminate();
  }
  // A page the router swapped in has checkboxes of its own to mark.
  document.addEventListener("gomix:navigated", markIndeterminate);
})();
