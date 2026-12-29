// Formats the number of a data element again with Intl.NumberFormat.
//
// options.locale is a language tag, or undefined for the reader's own
// language; options.format holds Intl.NumberFormat options.
function gomixFormatNumber(options) {
  return {
    init() {
      const number = Number(this.$el.value);
      const formatter = new Intl.NumberFormat(options.locale || undefined, options.format);
      this.$el.textContent = formatter.format(number);
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixFormatNumber", gomixFormatNumber));
