// Playground glue: loads the audit (Go compiled to WebAssembly), fills the
// presets, and renders the JSON report. The audit itself is the same code as
// the crawl-ready binary.
"use strict";

const $ = (id) => document.getElementById(id);
const form = $("audit");
const run = $("run");
const state = $("state");
const result = $("result");
let presets = {};

// openDoorFetch is how the WebAssembly audit reads a live URL: through this
// site's guarded endpoint. It resolves to the endpoint's JSON as text.
globalThis.openDoorFetch = async (url) => {
  const res = await fetch("/api/fetch", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ url }),
  });
  const text = await res.text();
  if (!res.headers.get("content-type")?.includes("application/json")) {
    return JSON.stringify({ error: `the fetch endpoint answered ${res.status}` });
  }
  return text;
};

function mode() {
  return form.elements.mode.value;
}

function setMode(m) {
  form.elements.mode.value = m;
  $("paste-fields").hidden = m !== "paste";
  $("url-fields").hidden = m !== "url";
}

function choosePreset(name) {
  for (const b of document.querySelectorAll("[data-preset]")) {
    b.setAttribute("aria-pressed", String(b.dataset.preset === name));
  }
  const p = presets[name];
  if (!p) return;
  if (p.url !== undefined && p.html === undefined) {
    setMode("url");
    $("url").value = p.url;
  } else {
    setMode("paste");
    $("page-url").value = p.url ?? "";
    $("html").value = p.html ?? "";
    $("robots").value = p.robots ?? "";
  }
}

function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
  for (const c of children) node.append(c);
  return node;
}

// A state is a shape and a word; the word is the audit's own status.
const STATE = { pass: "ok", warn: "warn", fail: "fail" };

function heading(title, ...intro) {
  return el("div", { class: "head" }, el("h2", {}, title), ...intro);
}

function block(caption, ...children) {
  return el("figure", { class: "block" }, el("figcaption", {}, caption), ...children);
}

function checksTable(checks) {
  const tbody = el("tbody");
  for (const c of checks) {
    const evidence = el("ul");
    for (const e of c.evidence) evidence.append(el("li", {}, e));
    tbody.append(
      el(
        "tr",
        { "data-check": c.id },
        el("td", {}, el("span", { class: `state ${STATE[c.status]}` }, c.status)),
        el("td", {}, el("strong", {}, c.title), el("div", {}, c.summary), evidence),
        el("td", { class: "num" }, String(c.weight)),
      ),
    );
  }
  const head = el(
    "tr",
    {},
    el("th", { scope: "col" }, "Status"),
    el("th", { scope: "col" }, "Check and evidence"),
    el("th", { scope: "col", class: "num" }, "Weight"),
  );
  const table = el("table", { class: "data" }, el("thead", {}, head), tbody);
  return { table, figure: block("Checks", el("div", { class: "scroll full" }, table)) };
}

function render(out) {
  result.hidden = false;
  result.replaceChildren();
  if (out.error) {
    result.append(heading("Could not audit"), el("p", { class: "out error", role: "alert" }, out.error));
    return;
  }
  const r = out.report;
  const counts = { pass: 0, warn: 0, fail: 0 };
  for (const c of r.checks) counts[c.status]++;
  const states = el("p", { class: "states" });
  for (const status of ["pass", "warn", "fail"]) {
    states.append(el("span", { class: `state ${STATE[status]}` }, `${counts[status]} ${status}`));
  }
  const checks = checksTable(r.checks);
  const json = el("pre", {});
  result.append(
    heading(
      "Result",
      el("p", { class: "score" }, el("strong", { id: "score" }, String(r.score)), el("span", {}, "out of 100")),
    ),
    states,
    el("p", { class: "meta" }, `${r.final_url} · ${r.tool} · ${r.duration_ms} ms`),
    checks.figure,
    block("report.json", json),
  );
  // ink.js adds sorting to the table and turns the report into a folding tree.
  globalThis.ink?.table(checks.table);
  if (globalThis.ink) globalThis.ink.json(json, r);
  else json.textContent = JSON.stringify(r, null, 2);
}

async function audit() {
  run.disabled = true;
  state.textContent = "Auditing…";
  try {
    const raw =
      mode() === "url"
        ? await globalThis.openDoor.auditURL($("url").value)
        : await globalThis.openDoor.auditPasted(
            JSON.stringify({ url: $("page-url").value, html: $("html").value, robots: $("robots").value }),
          );
    render(JSON.parse(raw));
    state.textContent = "";
  } catch (err) {
    render({ error: `The audit stopped: ${err}` });
    state.textContent = "";
  } finally {
    run.disabled = false;
  }
}

async function start() {
  for (const b of document.querySelectorAll("[data-preset]")) {
    b.addEventListener("click", () => {
      choosePreset(b.dataset.preset);
      if (b.dataset.preset !== "live") audit();
    });
  }
  for (const r of form.elements.mode) r.addEventListener("change", () => setMode(mode()));
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    audit();
  });
  try {
    const [presetRes, wasm] = await Promise.all([
      fetch("/playground/presets.json"),
      fetch("/playground/crawl-ready.wasm"),
    ]);
    presets = await presetRes.json();
    choosePreset("good");
    const go = new Go();
    const { instance } = await WebAssembly.instantiate(await wasm.arrayBuffer(), go.importObject);
    go.run(instance);
    $("engine").textContent = `Audit engine ${globalThis.openDoor.version}, running in your browser.`;
    run.disabled = false;
    await audit();
  } catch (err) {
    $("engine").textContent = "The audit could not load.";
    render({ error: `The audit could not load in this browser: ${err}` });
  }
}

start();
