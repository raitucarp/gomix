// A floating panel: a manual popover that people move by its header,
// resize by its edges and corners, and minimize, maximize or restore with
// its stage triggers. The arrow keys move it while its header has focus,
// by 10 pixels or by 50 with Shift; Escape inside it closes it unless
// keepOnEscape is set. Position and size are inline styles on the
// popover element, kept inside the window.
//
// Put x-data="gomixFloatingPanel(options)" on the popover element.
function gomixFloatingPanel(options) {
  return {
    stage: "default",
    placed: false,
    box: { x: options.x || 0, y: options.y || 0, width: options.width, height: options.height },

    init() {
      const panel = this.$root;
      panel.addEventListener("toggle", (event) => {
        if (event.newState === "open" && !this.placed) this.place();
      });
      panel.addEventListener("click", (event) => {
        const trigger = event.target.closest("[data-part=stage-trigger]");
        if (trigger) this.setStage(trigger.dataset.stage);
      });
      panel.addEventListener("keydown", (event) => this.keydown(event));
      const header = panel.querySelector("[data-part=header]");
      if (header && !options.disableDrag) {
        this.drag(header, (box, deltaX, deltaY) => ({ ...box, x: box.x + deltaX, y: box.y + deltaY }));
      }
      if (!options.disableResize) {
        panel.querySelectorAll("[data-part=resize-trigger]").forEach((handle) => {
          this.drag(handle, (box, deltaX, deltaY) => this.resized(box, handle.dataset.axis, deltaX, deltaY));
        });
      }
      window.addEventListener("resize", () => this.placed && this.apply());
      this.showStageTriggers();
      if (options.open) this.$nextTick(() => panel.showPopover());
    },

    // place centres the panel the first time it opens, unless it has a
    // position.
    place() {
      if (!options.x && !options.y) {
        this.box.x = Math.max(0, (window.innerWidth - this.box.width) / 2);
        this.box.y = Math.max(0, (window.innerHeight - this.box.height) / 3);
      }
      this.placed = true;
      this.apply();
    },

    // apply writes the box into the popover's inline style, kept inside
    // the window. A maximized panel fills the window instead.
    apply() {
      const style = this.$root.style;
      if (this.stage === "maximized") {
        style.left = "0px";
        style.top = "0px";
        style.width = "100vw";
        style.height = "100vh";
        return;
      }
      const width = Math.min(this.box.width, window.innerWidth);
      const height = Math.min(this.box.height, window.innerHeight);
      this.box.x = Math.min(Math.max(0, this.box.x), window.innerWidth - width);
      this.box.y = Math.min(Math.max(0, this.box.y), window.innerHeight - (this.stage === "minimized" ? 48 : height));
      style.left = `${this.box.x}px`;
      style.top = `${this.box.y}px`;
      style.width = `${width}px`;
      style.height = this.stage === "minimized" ? "auto" : `${height}px`;
    },

    // drag follows the pointer from handle, changing the box with change.
    drag(handle, change) {
      handle.addEventListener("pointerdown", (event) => {
        if (event.button !== 0 || event.target.closest("button") || this.stage === "maximized") return;
        if (handle.dataset.part === "resize-trigger" && this.stage === "minimized") return;
        event.preventDefault();
        handle.setPointerCapture(event.pointerId);
        const start = { ...this.box };
        const startX = event.clientX;
        const startY = event.clientY;
        this.$root.dataset.dragging = "";
        const move = (moveEvent) => {
          this.box = change(start, moveEvent.clientX - startX, moveEvent.clientY - startY);
          this.apply();
        };
        const end = () => {
          handle.removeEventListener("pointermove", move);
          delete this.$root.dataset.dragging;
        };
        handle.addEventListener("pointermove", move);
        handle.addEventListener("pointerup", end, { once: true });
        handle.addEventListener("pointercancel", end, { once: true });
      });
    },

    // resized is box with the edges of axis moved, never smaller than the
    // minimum size. In right-to-left pages start and end swap sides.
    resized(box, axis, deltaX, deltaY) {
      const rtl = getComputedStyle(this.$root).direction === "rtl";
      const next = { ...box };
      const left = axis.includes(rtl ? "end" : "start");
      const right = axis.includes(rtl ? "start" : "end");
      if (right) next.width = Math.max(options.minimumWidth, box.width + deltaX);
      if (left) {
        next.width = Math.max(options.minimumWidth, box.width - deltaX);
        next.x = box.x + box.width - next.width;
      }
      if (axis.startsWith("bottom")) next.height = Math.max(options.minimumHeight, box.height + deltaY);
      if (axis.startsWith("top")) {
        next.height = Math.max(options.minimumHeight, box.height - deltaY);
        next.y = box.y + box.height - next.height;
      }
      return next;
    },

    // setStage moves the panel to stage. When the focused stage trigger
    // hides, focus moves to the first stage trigger still shown.
    setStage(stage) {
      const active = document.activeElement;
      this.stage = stage;
      if (stage === "default") delete this.$root.dataset.stage;
      else this.$root.dataset.stage = stage;
      this.showStageTriggers();
      this.apply();
      if (active && active.dataset.part === "stage-trigger" && active.hidden) {
        [...this.$root.querySelectorAll("[data-part=stage-trigger]")].find((trigger) => !trigger.hidden)?.focus();
      }
    },

    // showStageTriggers hides the trigger of the current stage and shows
    // restore only when the panel is not at its default stage.
    showStageTriggers() {
      this.$root.querySelectorAll("[data-part=stage-trigger]").forEach((trigger) => {
        const stage = trigger.dataset.stage;
        trigger.hidden = stage === "default" ? this.stage === "default" : stage === this.stage;
      });
    },

    keydown(event) {
      if (event.key === "Escape" && !options.keepOnEscape) {
        event.preventDefault();
        this.$root.hidePopover();
        return;
      }
      if (!event.target.matches("[data-part=header]") || options.disableDrag || this.stage === "maximized") return;
      const step = event.shiftKey ? 50 : 10;
      const moves = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, -step], ArrowDown: [0, step] };
      const move = moves[event.key];
      if (!move) return;
      event.preventDefault();
      this.box.x += move[0];
      this.box.y += move[1];
      this.apply();
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixFloatingPanel", gomixFloatingPanel));
