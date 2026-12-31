// Says a message the server wrote on the element, or on one around it, as
// data-message-<name>: a template in the page's language, with the number
// that picks its plural form. The form follows the plural rules of the
// language around the element, and every {name} takes its value; {{ and }}
// are braces.
//
// Use as this.$gomixSay("files-chosen", { count: 3 }) in a data object.
function gomixSay(el) {
  return (name, values = {}) => {
    const attribute = "data-message-" + name;
    const holder = el.closest("[" + attribute + "]");
    if (!holder) return "";
    const { selector, forms } = JSON.parse(holder.getAttribute(attribute));
    let form = forms.other || "";
    if (selector) {
      const language = holder.closest("[lang]")?.lang || undefined;
      form = forms[new Intl.PluralRules(language).select(values[selector])] ?? form;
    }
    return form.replace(/\{\{|\}\}|\{(\w+)\}/g, (match, key) => (key === undefined ? match[0] : String(values[key] ?? "")));
  };
}

document.addEventListener("alpine:init", () => Alpine.magic("gomixSay", gomixSay));
