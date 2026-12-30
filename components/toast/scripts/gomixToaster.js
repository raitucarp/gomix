// Toasts (Open UI toast): brief messages in a region at a corner of the
// page, which leave after their duration. Timers pause while the pointer
// or focus is in the region, or the page is hidden.
//
// Put x-data="gomixToaster({max: 5})" and x-bind="region" on the region.
// It holds toasts rendered by the server and a template that new toasts
// are copied from. Create a toast from anywhere with
//   window.dispatchEvent(new CustomEvent("gomix-toast", {detail: {...}}))
// ($dispatch("gomix-toast", {...}) in Alpine, an HX-Trigger header with
// htmx), with Alpine.store("gomixToasts").create({...}), or by clicking an
// element whose data-toast holds the toast. A toast is
//   {title, description, type, duration, closable, action: {label, event}}
// with type info, success, warning, error or loading, and duration in
// milliseconds, 0 to stay until closed.
const gomixToast = '[data-scope="toast"][data-part="root"]';

function gomixToaster(options) {
  const o = Object.assign({ max: 5 }, options || {});
  return {
    timers: new Map(),
    paused: false,

    region: {
      "@mouseenter"() { this.pause(); },
      "@mouseleave"() { this.resume(); },
      "@focusin"() { this.pause(); },
      "@focusout"(event) { if (!this.$root.contains(event.relatedTarget)) this.resume(); },
    },

    init() {
      Alpine.store("gomixToasts").regions.push(this);
      this.toasts().forEach((toast) => this.track(toast));
      this.trim();
    },

    destroy() {
      const regions = Alpine.store("gomixToasts").regions;
      regions.splice(regions.indexOf(this), 1);
    },

    toasts() {
      return [...this.$root.children].filter((e) => e.matches(gomixToast) && e.dataset.state !== "closed");
    },

    create(detail) {
      const template = this.$root.querySelector(":scope > template");
      const toast = template.content.firstElementChild.cloneNode(true);
      gomixFillToast(toast, detail || {});
      this.$root.append(toast);
      this.track(toast);
      this.trim();
      return toast;
    },

    track(toast) {
      const duration = Number(toast.dataset.duration || 0);
      if (duration <= 0) return;
      this.timers.set(toast, { remaining: duration, started: 0, timer: null });
      if (!this.paused) this.start(toast);
    },

    start(toast) {
      const t = this.timers.get(toast);
      t.started = Date.now();
      t.timer = setTimeout(() => gomixDismissToast(toast), t.remaining);
    },

    forget(toast) {
      const t = this.timers.get(toast);
      if (t) clearTimeout(t.timer);
      this.timers.delete(toast);
    },

    pause() {
      if (this.paused) return;
      this.paused = true;
      for (const t of this.timers.values()) {
        clearTimeout(t.timer);
        t.remaining -= Date.now() - t.started;
      }
    },

    resume() {
      if (!this.paused) return;
      this.paused = false;
      for (const toast of this.timers.keys()) this.start(toast);
    },

    trim() {
      const open = this.toasts();
      open.slice(0, Math.max(0, open.length - o.max)).forEach(gomixDismissToast);
    },
  };
}

// gomixFillToast turns a copy of the template into the toast d describes.
function gomixFillToast(toast, d) {
  const type = d.type || "info";
  toast.dataset.type = type;
  toast.dataset.duration = String(d.duration ?? (type === "loading" ? 0 : 5000));
  toast.setAttribute("role", type === "error" ? "alert" : "status");
  toast.querySelectorAll("[data-toast-type]").forEach((e) => { if (e.dataset.toastType !== type) e.remove(); });
  toast.querySelector('[data-part="title"]').textContent = d.title || "";
  const description = toast.querySelector('[data-part="description"]');
  if (d.description) description.textContent = d.description;
  else description.remove();
  const action = toast.querySelector("[data-toast-action]");
  if (d.action && d.action.label) {
    action.textContent = d.action.label;
    action.dataset.toastAction = d.action.event || "";
  } else {
    action.remove();
  }
  if (!d.closable) toast.querySelector("[data-toast-close]").remove();
}

// gomixDismissToast fades a toast out and removes it.
function gomixDismissToast(toast) {
  if (!toast || toast.dataset.state === "closed") return;
  const region = toast.parentElement && toast.parentElement.closest("[x-data]");
  if (region && region._x_dataStack) Alpine.$data(region).forget?.(toast);
  toast.dataset.state = "closed";
  setTimeout(() => toast.remove(), 200);
}

document.addEventListener("alpine:init", () => {
  Alpine.store("gomixToasts", {
    regions: [],
    create(detail) { return this.regions[0] ? this.regions[0].create(detail) : null; },
    dismiss(toast) { gomixDismissToast(toast); },
  });
  Alpine.data("gomixToaster", gomixToaster);
});

addEventListener("gomix-toast", (event) => {
  if (window.Alpine) Alpine.store("gomixToasts").create(event.detail);
});

document.addEventListener("click", (event) => {
  const trigger = event.target.closest("[data-toast]");
  if (trigger && window.Alpine) Alpine.store("gomixToasts").create(JSON.parse(trigger.dataset.toast));

  const action = event.target.closest("[data-toast-action]");
  if (action) {
    const toast = action.closest(gomixToast);
    if (action.dataset.toastAction) dispatchEvent(new CustomEvent(action.dataset.toastAction, { detail: { toast } }));
    gomixDismissToast(toast);
  }

  const close = event.target.closest("[data-toast-close]");
  if (close) gomixDismissToast(close.closest(gomixToast));
});

document.addEventListener("keydown", (event) => {
  if (event.key === "F8" && window.Alpine) {
    const region = Alpine.store("gomixToasts").regions[0];
    if (region) region.$root.focus();
  }
  if (event.key === "Escape") {
    const toast = event.target.closest && event.target.closest(gomixToast);
    if (toast) gomixDismissToast(toast);
  }
});

document.addEventListener("visibilitychange", () => {
  if (!window.Alpine) return;
  for (const region of Alpine.store("gomixToasts").regions) {
    if (document.hidden) region.pause();
    else region.resume();
  }
});
