// Carousel (WAI-ARIA carousel pattern) over a scroll-snap container. The
// position is read from the scroll, so swiping and scrolling keep the
// indicators right; the buttons and indicators scroll to a slide. Autoplay
// moves on every delay, pauses while the pointer or focus is inside the
// carousel, stops for good with the pause button, and is off when the
// reader prefers reduced motion.
//
// Put x-data="gomixCarousel({...})" on the root, x-bind="itemGroup" on the
// scroll container, x-bind="previous", x-bind="next" and
// x-bind="autoplayTrigger" on the buttons, and x-bind="indicator" with
// data-index on each indicator.
function gomixCarousel(options) {
  const o = Object.assign({ count: 0, slidesPerPage: 1, loop: false, autoplay: 0 }, options || {});
  const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let group = null;
  let timer = null;
  return {
    index: 0,
    playing: o.autoplay > 0 && !reducedMotion,
    paused: false,

    itemGroup: {
      ":aria-live"() { return this.playing ? "off" : "polite"; },
      "@scroll.passive"() { this.track(); },
      "@scrollend"() { this.track(); },
    },

    previous: {
      ":disabled"() { return !o.loop && this.index <= 0; },
      "@click"() { this.goTo(this.index - 1); },
    },

    next: {
      ":disabled"() { return !o.loop && this.index >= this.last(); },
      "@click"() { this.goTo(this.index + 1); },
    },

    indicator: {
      ":hidden"() { return Number(this.$el.dataset.index) > this.last(); },
      ":aria-current"() { return Number(this.$el.dataset.index) === this.index ? "true" : null; },
      ":data-current"() { return Number(this.$el.dataset.index) === this.index ? "" : null; },
      "@click"() { this.goTo(Number(this.$el.dataset.index)); },
    },

    autoplayTrigger: {
      ":aria-label"() { return this.playing ? this.$gomixSay("stop-slide-rotation") : this.$gomixSay("start-slide-rotation"); },
      ":data-pressed"() { return this.playing ? "" : null; },
      "@click"() { this.playing = !this.playing; },
    },

    autoplayGlyph: {
      ":hidden"() { return this.$el.dataset.glyph === "pause" ? !this.playing : this.playing; },
    },

    init() {
      group = this.$el.querySelector("[data-scope=carousel][data-part=item-group]");
      const root = this.$el;
      root.addEventListener("mouseenter", () => { this.paused = true; });
      root.addEventListener("mouseleave", () => { this.paused = false; });
      root.addEventListener("focusin", () => { this.paused = true; });
      root.addEventListener("focusout", (event) => { if (!root.contains(event.relatedTarget)) this.paused = false; });
      if (o.autoplay > 0) {
        timer = setInterval(() => {
          if (this.playing && !this.paused && !document.hidden) this.goTo(this.index + 1);
        }, o.autoplay);
      }
    },

    destroy() { clearInterval(timer); },

    // last is the index of the last position: the slide that fills the
    // final page.
    last() { return Math.max(0, o.count - o.slidesPerPage); },

    items() { return [...group.children].filter((e) => e.dataset.part === "item"); },

    vertical() { return this.$el.dataset.orientation === "vertical"; },

    // offset is how far the container scrolls to bring a slide to its
    // start, negative in right-to-left text as scrollLeft is.
    offset(item) {
      const first = this.items()[0];
      return this.vertical() ? item.offsetTop - first.offsetTop : item.offsetLeft - first.offsetLeft;
    },

    track() {
      const position = this.vertical() ? group.scrollTop : group.scrollLeft;
      let nearest = 0;
      this.items().forEach((item, i) => {
        if (Math.abs(this.offset(item) - position) < Math.abs(this.offset(this.items()[nearest]) - position)) nearest = i;
      });
      this.index = Math.min(nearest, this.last());
    },

    goTo(target) {
      const last = this.last();
      let index = target;
      if (o.loop) index = index > last ? 0 : index < 0 ? last : index;
      index = Math.max(0, Math.min(last, index));
      const item = this.items()[index];
      if (!item) return;
      this.index = index;
      const distance = this.offset(item);
      group.scrollTo({
        [this.vertical() ? "top" : "left"]: distance,
        behavior: reducedMotion ? "auto" : "smooth",
      });
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixCarousel", gomixCarousel));
