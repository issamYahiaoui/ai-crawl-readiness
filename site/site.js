// The home page's demo: a GIF that plays unless the visitor asked for reduced
// motion, with a button to pause and resume it. Without this script the GIF
// simply plays.
"use strict";

(() => {
  const demo = document.getElementById("demo");
  const toggle = document.getElementById("demo-toggle");
  if (!demo || !toggle) return;
  const show = (moving) => {
    demo.src = moving ? demo.dataset.moving : demo.dataset.still;
    toggle.className = `icon ${moving ? "pause" : "play"}`;
    toggle.setAttribute("aria-label", moving ? "Pause the demo" : "Play the demo");
    toggle.dataset.moving = String(moving);
  };
  toggle.addEventListener("click", () => show(toggle.dataset.moving !== "true"));
  show(!window.matchMedia("(prefers-reduced-motion: reduce)").matches);
  toggle.hidden = false;
})();
