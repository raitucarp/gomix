// A month calendar (the WAI-ARIA date picker grid). The server renders the
// first month; moving to another month re-labels the same six weeks of
// day buttons. One day is in the tab order: the arrow keys move a day or a
// week, Home and End go to the start and end of the week, Page Up and Page
// Down change the month (with Shift, the year), and Enter or Space choose
// the day. In range mode the first choice starts the range and the second
// ends it. Days before min, after max, on disabled weekdays or listed as
// disabled cannot be chosen.
//
// Dates are ISO strings (2026-03-05) and computed in UTC, so no time zone
// or daylight saving shift moves a day.
//
// Put x-data="gomixCalendar({...})" and x-bind="root" on the root,
// x-bind="previous", "next" and "heading" on the header parts,
// x-bind="cell" on each grid cell, x-bind="day" (with data-index) on each
// day button and x-bind="hiddenInputs" on the hidden inputs' holder.
function gomixCalendar(options) {
  const o = Object.assign({
    range: false, firstDay: 0, months: [], monthsInDates: [], weekdays: [],
    monthPattern: "{month} {year}", dayPattern: "{weekday}, {day} {month} {year}", digits: "0123456789",
    min: "", max: "", disabledDates: [], disabledWeekdays: [],
  }, options || {});

  const parse = (iso) => {
    const [y, m, d] = iso.split("-").map(Number);
    return new Date(Date.UTC(y, m - 1, d));
  };
  const format = (date) => date.toISOString().slice(0, 10);
  // numeral writes a number in the locale's digits, such as ২০২৬ in
  // Bengali.
  const digits = [...o.digits];
  const numeral = (number) => String(number).replace(/[0-9]/g, (digit) => digits[digit]);
  // fill writes a pattern of the locale, such as "{month} {year}", with
  // the values of its placeholders.
  const fill = (pattern, values) => pattern.replace(/\{(weekday|day|month|year)\}/g, (_, name) => values[name]);
  const addDays = (iso, days) => {
    const date = parse(iso);
    date.setUTCDate(date.getUTCDate() + days);
    return format(date);
  };
  // addMonths keeps the day of the month where it can, else the month's
  // last day: 31 January plus one month is 28 or 29 February.
  const addMonths = (iso, months) => {
    const date = parse(iso);
    const day = date.getUTCDate();
    date.setUTCDate(1);
    date.setUTCMonth(date.getUTCMonth() + months);
    const last = new Date(Date.UTC(date.getUTCFullYear(), date.getUTCMonth() + 1, 0)).getUTCDate();
    date.setUTCDate(Math.min(day, last));
    return format(date);
  };

  return {
    value: o.range ? [].concat(o.value ?? []) : (o.value ?? ""),
    month: o.month,
    focused: o.focused,
    hovered: "",

    init() {
      this.$watch("value", () => this.$dispatch("gomix-value-change", { value: this.serialized() }));
    },

    root: {
      "@gomix-calendar-set"(event) { this.setValue(event.detail.value); },
      "@gomix-calendar-focus"() { this.focusDay(this.focused); },
    },

    previous: {
      ":disabled"() { return !!o.min && addDays(this.month + "-01", -1) < o.min; },
      "@click"() { this.showMonth(addMonths(this.focused, -1)); },
    },

    next: {
      ":disabled"() { return !!o.max && addMonths(this.month + "-01", 1) > o.max; },
      "@click"() { this.showMonth(addMonths(this.focused, 1)); },
    },

    heading: {
      "x-text"() {
        const date = parse(this.month + "-01");
        return fill(o.monthPattern, { month: o.months[date.getUTCMonth()], year: numeral(date.getUTCFullYear()) });
      },
    },

    cell: {
      ":aria-selected"() { return String(this.isSelected(this.dateAt(this.$el.dataset.index))); },
    },

    day: {
      "x-text"() { return numeral(Number(this.dateAt(this.$el.dataset.index).slice(8))); },
      ":data-date"() { return this.dateAt(this.$el.dataset.index); },
      ":aria-label"() { return this.labelOf(this.dateAt(this.$el.dataset.index)); },
      ":tabindex"() { return this.dateAt(this.$el.dataset.index) === this.focused ? "0" : "-1"; },
      ":aria-disabled"() { return this.isDisabled(this.dateAt(this.$el.dataset.index)) ? "true" : null; },
      ":data-disabled"() { return this.isDisabled(this.dateAt(this.$el.dataset.index)) ? "" : null; },
      ":aria-current"() { return this.dateAt(this.$el.dataset.index) === o.today ? "date" : null; },
      ":data-today"() { return this.dateAt(this.$el.dataset.index) === o.today ? "" : null; },
      ":data-outside-month"() { return this.dateAt(this.$el.dataset.index).slice(0, 7) !== this.month ? "" : null; },
      ":data-selected"() { return this.isSelected(this.dateAt(this.$el.dataset.index)) ? "" : null; },
      ":data-range-start"() { return this.rangeEdge(this.dateAt(this.$el.dataset.index), 0) ? "" : null; },
      ":data-range-end"() { return this.rangeEdge(this.dateAt(this.$el.dataset.index), 1) ? "" : null; },
      ":data-in-range"() { return this.inRange(this.dateAt(this.$el.dataset.index)) ? "" : null; },
      "@click"() { this.choose(this.dateAt(this.$el.dataset.index)); },
      "@pointerenter"() { this.hovered = this.dateAt(this.$el.dataset.index); },
      "@keydown"(event) { this.onKeydown(event); },
    },

    hiddenInputs: {
      "x-init"() { this.$watch("value", () => this.syncInputs(this.$el)); },
    },

    // dateAt is the date of the day button at index, counted from the
    // first cell of the visible month's six weeks.
    dateAt(index) {
      const first = parse(this.month + "-01");
      const offset = (first.getUTCDay() - o.firstDay + 7) % 7;
      return addDays(this.month + "-01", Number(index) - offset);
    },

    labelOf(iso) {
      const date = parse(iso);
      return fill(o.dayPattern, {
        weekday: o.weekdays[date.getUTCDay()], day: numeral(date.getUTCDate()),
        month: (o.monthsInDates[0] ? o.monthsInDates : o.months)[date.getUTCMonth()], year: numeral(date.getUTCFullYear()),
      });
    },

    isDisabled(iso) {
      return (!!o.min && iso < o.min) || (!!o.max && iso > o.max) ||
        o.disabledDates.includes(iso) || o.disabledWeekdays.includes(parse(iso).getUTCDay());
    },

    isSelected(iso) {
      if (!o.range) return this.value === iso;
      return this.value.includes(iso);
    },

    rangeEdge(iso, edge) {
      if (!o.range || !this.value[0]) return false;
      const end = this.value[1] || (this.hovered > this.value[0] ? this.hovered : this.value[0]);
      return edge === 0 ? iso === this.value[0] : iso === end;
    },

    inRange(iso) {
      if (!o.range || !this.value[0]) return false;
      const end = this.value[1] || this.hovered;
      if (!end) return false;
      const [from, to] = this.value[0] <= end ? [this.value[0], end] : [end, this.value[0]];
      return iso >= from && iso <= to;
    },

    // choose picks a day: the value, or in range mode the start and then
    // the end of the range, in whichever order the user picked them.
    choose(iso) {
      if (this.isDisabled(iso)) return;
      this.focused = iso;
      if (iso.slice(0, 7) !== this.month) this.month = iso.slice(0, 7);
      if (!o.range) { this.value = iso; return; }
      if (this.value.length !== 1) { this.value = [iso]; return; }
      this.value = this.value[0] <= iso ? [this.value[0], iso] : [iso, this.value[0]];
    },

    // setValue takes a value from outside, such as a date picker's input,
    // and shows its month.
    setValue(value) {
      this.value = o.range ? [].concat(value ?? []).filter((v) => v) : (value ?? "");
      const first = [].concat(this.value)[0];
      if (first) {
        this.focused = first;
        this.month = first.slice(0, 7);
      }
    },

    // serialized is the value forms submit: a date, or a complete range as
    // an ISO 8601 interval (2026-03-05/2026-03-09).
    serialized() { return o.range ? (this.value.length === 2 ? this.value.join("/") : "") : this.value; },

    showMonth(iso) {
      this.focused = iso;
      this.month = iso.slice(0, 7);
    },

    focusDay(iso) {
      this.focused = iso;
      if (iso.slice(0, 7) !== this.month) this.month = iso.slice(0, 7);
      this.$nextTick(() => this.$root.querySelector(`[data-part=day][data-date="${iso}"]`)?.focus());
    },

    onKeydown(event) {
      const rtl = getComputedStyle(this.$root).direction === "rtl";
      const iso = this.focused;
      const weekday = (parse(iso).getUTCDay() - o.firstDay + 7) % 7;
      const moves = {
        ArrowLeft: () => addDays(iso, rtl ? 1 : -1),
        ArrowRight: () => addDays(iso, rtl ? -1 : 1),
        ArrowUp: () => addDays(iso, -7),
        ArrowDown: () => addDays(iso, 7),
        Home: () => addDays(iso, -weekday),
        End: () => addDays(iso, 6 - weekday),
        PageUp: () => addMonths(iso, event.shiftKey ? -12 : -1),
        PageDown: () => addMonths(iso, event.shiftKey ? 12 : 1),
      };
      if (moves[event.key]) {
        event.preventDefault();
        let next = moves[event.key]();
        if (o.min && next < o.min) next = o.min;
        if (o.max && next > o.max) next = o.max;
        this.hovered = next;
        this.focusDay(next);
      } else if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        this.choose(iso);
      }
    },

    syncInputs(box) {
      const value = this.serialized();
      box.replaceChildren(...(value ? [value] : []).map((v) => {
        const input = document.createElement("input");
        input.type = "hidden";
        input.name = box.dataset.name;
        input.value = v;
        return input;
      }));
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixCalendar", gomixCalendar));
