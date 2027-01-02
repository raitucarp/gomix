// A file field with a drop zone and a list of the chosen files. The
// native file input stays the source of truth for the form: every change,
// whether picked, dropped or removed, is written back to its files through
// a DataTransfer, so the form submits exactly the listed files.
//
// Files are checked against the accepted types, the maximum count and the
// size limits; rejected ones are announced in the live region and mark the
// root data-invalid. With more than one file allowed, new files add to the
// list instead of replacing it.
//
// Put x-data="gomixFileUpload({...})" on the root and x-bind="<part>" on
// the input, the drop zone, the item group, each item's delete button and
// the clear button. The root gets data-enhanced once the script runs, and
// dispatches "files-change" with the files and "files-reject" with the
// rejected ones.
//
// With a progress address, the upload names itself in its progress-name
// field as its form submits, follows the server's report at that address
// as an event stream, and fills its progress bar.
function gomixFileUpload(options) {
  const o = Object.assign({ accept: [], maxFiles: 1, maxFileSize: 0, minFileSize: 0, progress: "" }, options || {});

  // root is the component's root element. Alpine finds $root from the
  // element a handler runs on, so once a delete button has removed its own
  // item, $root is gone; this keeps the root for the rest of that handler.
  let root;

  return {
    files: [],
    dragging: false,
    previews: [],

    init() {
      root = this.$root;
      root.setAttribute("data-enhanced", "");
      this.files = [...this.inputElement().files];
      this.render();
      const form = root.closest("form");
      if (o.progress && form) form.addEventListener("submit", () => this.follow());
    },

    // follow names the upload and fills the progress bar as the server
    // reports what has arrived, until the upload ends.
    follow() {
      const bar = root.querySelector("[data-part=progress]");
      const field = root.querySelector("[data-part=progress-name]");
      if (!this.files.length || !bar || !field) return;
      field.value = this.uploadName();
      bar.value = 0;
      bar.hidden = false;
      const source = new EventSource(o.progress + "?upload=" + encodeURIComponent(field.value));
      source.onmessage = (event) => {
        const report = JSON.parse(event.data);
        if (report.total) {
          bar.max = report.total;
          bar.value = report.received;
        }
        if (report.done) source.close();
      };
      source.onerror = () => source.close();
    },

    // uploadName is a name no other upload has.
    uploadName() {
      if (crypto.randomUUID) return crypto.randomUUID();
      return [...crypto.getRandomValues(new Uint8Array(16))].map((byte) => byte.toString(16).padStart(2, "0")).join("");
    },

    inputElement() {
      return root.querySelector("[data-part=input]");
    },

    locked() {
      return this.inputElement().disabled;
    },

    input: {
      "@change"(event) {
        const picked = [...event.target.files];
        // The native picker replaced the input's files: a cancelled pick
        // restores the list, otherwise the picked files are added to it.
        if (!picked.length) return this.sync();
        this.add(picked, o.maxFiles === 1);
      },
    },

    dropzone: {
      ":data-dragging"() { return this.dragging ? "" : null; },
      "@dragenter"(event) { this.over(event); },
      "@dragover"(event) { this.over(event); },
      "@dragleave"(event) {
        if (!this.$el.contains(event.relatedTarget)) this.dragging = false;
      },
      "@drop"(event) {
        event.preventDefault();
        this.dragging = false;
        if (this.locked()) return;
        this.add([...event.dataTransfer.files], o.maxFiles === 1);
      },
    },

    itemGroup: {
      ":hidden"() { return this.files.length === 0; },
    },

    itemDeleteTrigger: {
      ":hidden"() { return false; },
      ":disabled"() { return this.locked(); },
      "@click"() {
        const item = this.$el.closest("[data-part=item]");
        this.remove(Number(item.dataset.index));
      },
    },

    clearTrigger: {
      ":hidden"() { return this.files.length === 0; },
      ":disabled"() { return this.locked(); },
      "@click"() { this.clear(); },
    },

    over(event) {
      if (this.locked() || !event.dataTransfer || ![...event.dataTransfer.types].includes("Files")) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = "copy";
      this.dragging = true;
    },

    // add checks files and adds the accepted ones, replacing the list when
    // only one file is allowed.
    add(files, replace) {
      const kept = replace ? [] : [...this.files];
      const rejected = [];
      for (const file of files) {
        const reason = this.reject(file, kept);
        if (reason) rejected.push({ file, reason });
        else kept.push(file);
      }
      this.files = kept;
      this.sync();
      root.toggleAttribute("data-invalid", rejected.length > 0);
      if (rejected.length) {
        this.announce(rejected.map(({ file, reason }) => this.$gomixSay("file-rejected", { name: file.name, reason })).join(" "));
        root.dispatchEvent(new CustomEvent("files-reject", { detail: { files: rejected }, bubbles: true }));
      } else {
        this.announce(this.$gomixSay("files-chosen", { count: kept.length }));
      }
    },

    // reject says why a file cannot be added, or nothing when it can.
    reject(file, kept) {
      if (o.maxFiles && kept.length >= o.maxFiles) return this.$gomixSay("at-most-files", { count: o.maxFiles });
      if (o.accept.length && !o.accept.some((type) => this.matches(file, type))) return this.$gomixSay("type-not-accepted");
      if (o.maxFileSize && file.size > o.maxFileSize) return this.$gomixSay("larger-than", { size: this.size(o.maxFileSize) });
      if (o.minFileSize && file.size < o.minFileSize) return this.$gomixSay("smaller-than", { size: this.size(o.minFileSize) });
      if (kept.some((other) => other.name === file.name && other.size === file.size && other.lastModified === file.lastModified)) return this.$gomixSay("already-chosen");
      return "";
    },

    // matches reports whether a file has an accepted type: an extension
    // such as ".pdf", a type such as "image/png", or a family such as
    // "image/*".
    matches(file, type) {
      type = type.trim().toLowerCase();
      if (type.startsWith(".")) return file.name.toLowerCase().endsWith(type);
      if (type.endsWith("/*")) return file.type.toLowerCase().startsWith(type.slice(0, -1));
      return file.type.toLowerCase() === type;
    },

    remove(index) {
      const [file] = this.files.splice(index, 1);
      this.sync();
      root.removeAttribute("data-invalid");
      if (file) this.announce(this.$gomixSay("item-removed", { name: file.name }));
      this.inputElement().focus();
    },

    clear() {
      this.files = [];
      this.sync();
      root.removeAttribute("data-invalid");
      this.announce(this.$gomixSay("all-files-removed"));
      this.inputElement().focus();
    },

    // sync writes the list back to the native input and redraws it.
    sync() {
      const transfer = new DataTransfer();
      this.files.forEach((file) => transfer.items.add(file));
      this.inputElement().files = transfer.files;
      this.render();
      root.dispatchEvent(new CustomEvent("files-change", { detail: { files: [...this.files] }, bubbles: true }));
    },

    // render redraws the file list from the item template.
    render() {
      const group = root.querySelector("[data-part=item-group]");
      const template = root.querySelector("template[data-part=item-template]");
      this.previews.forEach((url) => URL.revokeObjectURL(url));
      this.previews = [];
      if (!group || !template) return;
      group.querySelectorAll("[data-part=item]").forEach((item) => item.remove());
      this.files.forEach((file, index) => {
        const item = template.content.firstElementChild.cloneNode(true);
        item.dataset.index = index;
        item.querySelector("[data-part=item-name]").textContent = file.name;
        item.querySelector("[data-part=item-size-text]").textContent = this.size(file.size);
        const remove = item.querySelector("[data-part=item-delete-trigger]");
        remove.setAttribute("aria-label", this.$gomixSay("remove-item", { name: file.name }));
        const image = item.querySelector("[data-part=item-preview-image]");
        if (image && file.type.startsWith("image/")) {
          const url = URL.createObjectURL(file);
          this.previews.push(url);
          image.src = url;
          image.hidden = false;
          item.querySelector("[data-part=item-preview]").setAttribute("data-image", "");
        }
        group.append(item);
      });
    },

    // size formats a byte count in the page's language, e.g. "1.5 MB".
    size(bytes) {
      const units = ["byte", "kilobyte", "megabyte", "gigabyte"];
      let unit = 0;
      while (bytes >= 1000 && unit < units.length - 1) {
        bytes /= 1000;
        unit++;
      }
      const language = root.closest("[lang]")?.lang || undefined;
      return new Intl.NumberFormat(language, { style: "unit", unit: units[unit], unitDisplay: "short", maximumFractionDigits: 1 }).format(bytes);
    },

    announce(message) {
      const region = root.querySelector("[data-part=live-region]");
      if (region) region.textContent = message;
    },
  };
}

document.addEventListener("alpine:init", () => Alpine.data("gomixFileUpload", gomixFileUpload));
