// Formats the date of a time element again with Intl.
//
// A date is written with Intl.DateTimeFormat and the options' dateStyle,
// timeStyle and timeZone, in the Gregorian calendar the server writes,
// even where a language's own default is another, as Thai's and
// Persian's are. A relative time is written with
// Intl.RelativeTimeFormat, counted from options.base or from now, and
// written again every minute so it stays current. options.locale is a
// language tag, or undefined for the reader's own language.
function gomixFormatDate(options) {
  const units = [
    ["second", 1, 60],
    ["minute", 60, 3600],
    ["hour", 3600, 86400],
    ["day", 86400, 604800],
    ["week", 604800, 2629743],
    ["month", 2629743, 31556952],
    ["year", 31556952, Infinity],
  ];

  return {
    timer: null,
    init() {
      this.write();
      if (options.relative && !options.base) {
        this.timer = setInterval(() => this.write(), 60000);
      }
    },
    destroy() {
      clearInterval(this.timer);
    },
    write() {
      const moment = new Date(this.$el.dateTime);
      const locale = options.locale || undefined;
      if (!options.relative) {
        const format = { dateStyle: options.dateStyle, timeStyle: options.timeStyle, timeZone: options.timeZone, calendar: "gregory" };
        this.$el.textContent = new Intl.DateTimeFormat(locale, format).format(moment);
        return;
      }
      const base = options.base ? new Date(options.base) : new Date();
      const seconds = (moment - base) / 1000;
      let [unit, length] = units.find(([, , limit]) => Math.abs(seconds) < limit);
      if (unit === "month" && Math.abs(Math.round(seconds / length)) >= 12) {
        [unit, length] = units[units.length - 1];
      }
      const formatter = new Intl.RelativeTimeFormat(locale, { numeric: options.numeric });
      this.$el.textContent = formatter.format(Math.round(seconds / length), unit);
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixFormatDate", gomixFormatDate));
