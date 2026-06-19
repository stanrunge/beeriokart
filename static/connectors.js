// Draws the bracket feeder lines as an SVG overlay. Slots that are fed by an
// earlier heat in the same bracket carry data-from="<heat id>"; a destination
// heat usually has two slots from the same source, so we collapse them into a
// single heat-to-heat line. We draw one curve from the right edge of each
// source heat to the left edge of each destination heat, recomputed from live
// DOM positions so it stays correct across any layout/resize. Coordinates are
// measured relative to .board-inner, which is the SVG's own coordinate space,
// so no scroll math is needed.

(function () {
  "use strict";

  const inner = document.querySelector(".board-inner");
  const svg = inner && inner.querySelector(".connectors");
  if (!inner || !svg) return;

  const SVGNS = "http://www.w3.org/2000/svg";

  function draw() {
    const w = inner.scrollWidth;
    const h = inner.scrollHeight;
    svg.setAttribute("width", w);
    svg.setAttribute("height", h);
    svg.setAttribute("viewBox", `0 0 ${w} ${h}`);
    while (svg.firstChild) svg.removeChild(svg.firstChild);

    const base = inner.getBoundingClientRect();

    // Collapse the per-slot feeds into distinct source-heat -> destination-heat
    // pairs, so two slots fed by the same heat share one line.
    const seen = new Set();
    document.querySelectorAll(".slot[data-from]").forEach((slot) => {
      const dest = slot.closest(".heat");
      const src = document.getElementById("heat-" + slot.getAttribute("data-from"));
      if (!dest || !src) return;
      const key = src.id + ">" + dest.id;
      if (seen.has(key)) return;
      seen.add(key);

      const s = src.getBoundingClientRect();
      const d = dest.getBoundingClientRect();

      const x1 = s.right - base.left;
      const y1 = s.top - base.top + s.height / 2;
      const x2 = d.left - base.left;
      const y2 = d.top - base.top + d.height / 2;

      // Horizontal-tangent cubic bezier: an S-curve that leaves the source
      // heading right and enters the destination heading right.
      const dx = Math.max(28, Math.abs(x2 - x1) * 0.4);
      const path = document.createElementNS(SVGNS, "path");
      path.setAttribute("d", `M ${x1} ${y1} C ${x1 + dx} ${y1}, ${x2 - dx} ${y2}, ${x2} ${y2}`);

      path.setAttribute("class", src.classList.contains("heat-played") ? "live" : "link");

      svg.appendChild(path);
    });
  }

  // Redraw on anything that can move the cards around.
  let queued = false;
  function schedule() {
    if (queued) return;
    queued = true;
    requestAnimationFrame(() => {
      queued = false;
      draw();
    });
  }

  schedule();
  window.addEventListener("resize", schedule);
  window.addEventListener("load", schedule); // fonts can shift heights
  if (window.ResizeObserver) new ResizeObserver(schedule).observe(inner);
})();
