// Every page this project serves or writes is black, white and grey: no colour
// with a hue in the stylesheets, the pages, the HTML report, the logos or the
// terminal theme the demo is recorded with.
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";

const repo = join(import.meta.dirname, "..", "..");
const files = [
  ...["site.css", "ink.css", "index.html", "playground.html", "404.html"].map((f) => join("site", f)),
  join("internal", "report", "report.html.tmpl"),
  ...readdirSync(join(repo, "assets"))
    .filter((f) => f.endsWith(".svg"))
    .map((f) => join("assets", f)),
  // The terminal theme of the recorded demo and walkthrough.
  join("demo", "demo.tape"),
  join("demo", "walkthrough.tape"),
];

// Hex colours, plain or URL-encoded inside a data URI, and rgb() or hsl() calls.
const HEX = /(?:#|%23)([0-9a-f]{6}|[0-9a-f]{3})\b/gi;
const FUNCTION = /\b(rgba?|hsla?)\(([^)]*)\)/gi;

// The design system's one accent (violet: primary button, current nav item, focus ring) is the only hue allowed.
const ACCENT = new Set(["a78bfa", "c4b5fd", "6d28d9", "5b21b6"]);

function hexIsGrey(hex: string): boolean {
  const full = hex.length === 3 ? [...hex].map((c) => c + c).join("") : hex;
  if (ACCENT.has(full.toLowerCase())) return true;
  const [r, g, b] = [0, 2, 4].map((i) => full.slice(i, i + 2));
  return r === g && g === b;
}

function functionIsGrey(name: string, args: string): boolean {
  const parts = args.split(/[\s,/]+/).filter(Boolean);
  if (name.toLowerCase().startsWith("hsl")) return parseFloat(parts[1] ?? "0") === 0;
  return parts[0] === parts[1] && parts[1] === parts[2];
}

function huedColours(source: string): string[] {
  const found: string[] = [];
  for (const m of source.matchAll(HEX)) if (!hexIsGrey(m[1] ?? "")) found.push(m[0]);
  for (const m of source.matchAll(FUNCTION)) if (!functionIsGrey(m[1] ?? "", m[2] ?? "")) found.push(m[0]);
  return found;
}

describe("palette", () => {
  it("finds a hue when there is one", () => {
    expect(huedColours("a { color: #0f766e; background: rgb(10, 10, 10); border-color: hsl(200 50% 50%) }")).toEqual([
      "#0f766e",
      "hsl(200 50% 50%)",
    ]);
    expect(huedColours("stroke='%235eead4'")).toEqual(["%235eead4"]);
  });

  it.each(files)("%s has only black, white and grey", (file) => {
    expect(huedColours(readFileSync(join(repo, file), "utf8"))).toEqual([]);
  });
});
