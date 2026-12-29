// Formats a size again with Intl.NumberFormat.
//
// options.value is the size already scaled to its unit; options.unit is
// the Intl unit (such as "kilobyte"), or options.label is written after
// the number for units Intl lacks (such as "KiB"). options.locale is a
// language tag, or undefined for the reader's own language.
function gomixFormatByte(options) {
  return {
    init() {
      const format = { maximumFractionDigits: options.maximumFractionDigits };
      if (options.unit) {
        Object.assign(format, { style: "unit", unit: options.unit, unitDisplay: options.unitDisplay });
      }
      const number = new Intl.NumberFormat(options.locale || undefined, format).format(options.value);
      this.$el.textContent = options.unit ? number : number + (options.separator || "") + options.label;
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixFormatByte", gomixFormatByte));
