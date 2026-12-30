// Positions an element next to its anchor where CSS anchor positioning is
// not supported, with fixed coordinates that follow scrolling, resizing and
// popover toggling. Where it is supported, CSS places the element and this
// does nothing.
//
// Use as x-init="$gomixAnchor('bottom-start', 'anchor-id')".
function gomixAnchor(el) {
  return (placement, anchorId) => {
    if (CSS.supports("position-area", "top")) return;
    const anchor = document.getElementById(anchorId);
    if (!anchor) return;

    const place = () => {
      const a = anchor.getBoundingClientRect();
      const c = el.getBoundingClientRect();
      const [side, align] = placement.split("-");
      let x;
      let y;
      if (side === "top" || side === "bottom") {
        y = side === "top" ? a.top - c.height : a.bottom;
        x = align === "start" ? a.left : align === "end" ? a.right - c.width : a.left + (a.width - c.width) / 2;
      } else {
        x = side === "left" ? a.left - c.width : a.right;
        y = align === "start" ? a.top : align === "end" ? a.bottom - c.height : a.top + (a.height - c.height) / 2;
      }
      Object.assign(el.style, { position: "fixed", margin: "0", inset: "auto", left: `${x}px`, top: `${y}px` });
    };

    place();
    addEventListener("resize", place);
    addEventListener("scroll", place, true);
    el.addEventListener("toggle", place);
  };
}

document.addEventListener("alpine:init", () => Alpine.magic("gomixAnchor", gomixAnchor));
