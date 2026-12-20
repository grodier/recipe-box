// Prototype for #85. Throwaway. Run after build.mjs:
// node prototype/navigation/compare.mjs   (writes compare-*.png)
import { createServer } from "node:http";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { createRequire } from "node:module";
const { chromium } = createRequire(import.meta.url)("playwright");

const dir = import.meta.dirname;
const ROUND = Number(process.argv[2] || 2);
const V =
  ROUND === 1
    ? [
        ["a-tabbar-rail", "A · Tab bar, rail on desktop"],
        ["b-tray", "B · Tabs under the bar"],
        ["c-tabbar-action", "C · Tab bar with Log a cook"],
      ]
    : ROUND === 5
      ? [
          ["m-top", "M · Log a cook in the top bar"],
          ["n-page", "N · Each page keeps its own button"],
        ]
    : ROUND === 4
      ? [
          ["j-bar-end", "J · Log a cook ends the tab bar"],
          ["k-top", "K · Log a cook in the top bar"],
          ["l-page", "L · Each page keeps its own button"],
        ]
    : ROUND === 3
      ? [
          ["g-bar-end", "G · + at the end of the tab bar"],
          ["h-float", "H · + floating above the bar"],
          ["i-top", "I · + in the top bar"],
        ]
      : [
        ["d-tabbar-log", "D · Tab bar, Log a cook beside it"],
        ["e-toplinks", "E · Links in the top bar"],
        ["f-tabbar-you", "F · Tab bar with You"],
      ];
const MORE = ROUND === 5 ? ["log-cook-recipe", "log-cook-recipe"] : ROUND === 4 ? ["discover", "discover", "discover"] : ROUND === 1 ? ["all-recipes", "switcher-open", "log-cook"] : ROUND === 3 ? ["recipes-rodier", "recipes-rodier", "recipes-rodier"] : ["switcher-open", "switcher-open", "you"];

// Each grid: columns are variants, rows are [label, page per variant].
const grids = {
  "compare-phone": {
    width: 390,
    scale: 1,
    rows: [
      ["Recipes", V.map(() => "recipes")],
      ["Calendar", V.map(() => "calendar")],
    ],
  },
  "compare-phone-more": {
    width: 390,
    scale: 1,
    rows: [
      ["A recipe (a page below Recipes)", V.map(() => "recipe")],
      [ROUND === 5 ? "Log a cook, from that recipe" : ROUND === 4 ? "Discover" : ROUND === 3 ? "Recipes, filtered to one space" : "Where you switch spaces", MORE],
    ],
  },
};

const cell = (src, w, h) =>
  `<img src="/shots/${src}" style="width:${w}px;height:${h}px;display:block;border:2px solid #1f2731;border-radius:14px">`;

function phoneGrid({ width, rows }) {
  const h = Math.round((844 / 390) * width);
  return `<table style="border-spacing:20px 12px"><tr><td></td>${V.map(([, n]) => `<th style="font:800 22px sans-serif;text-align:left">${n}</th>`).join("")}</tr>
${rows.map(([label, ps]) => `<tr><td style="font:700 18px sans-serif;width:110px;vertical-align:top">${label}</td>${ps.map((p, i) => `<td>${cell(`${V[i][0]}-${p}-390.png`, width, h)}</td>`).join("")}</tr>`).join("")}</table>`;
}

// Desktop: one variant per row, the Calendar page, big enough to read on a phone.
function desktopGrid() {
  const w = 960,
    h = 600;
  return `<table style="border-spacing:20px 12px">${V.map(([id, n]) => `<tr><th style="font:800 26px sans-serif;text-align:left;padding-top:8px">${n}</th></tr><tr><td>${cell(`${id}-calendar-1280.png`, w, h)}</td></tr>`).join("")}</table>`;
}

const pages = Object.fromEntries(Object.entries(grids).map(([k, g]) => [k, phoneGrid(g)]));
pages["compare-desktop"] = desktopGrid();

const server = createServer((req, res) => {
  const url = decodeURIComponent(req.url);
  if (url.startsWith("/shots/")) {
    try {
      res.writeHead(200, { "content-type": "image/png" });
      return res.end(readFileSync(join(dir, url.slice(1))));
    } catch {
      return res.writeHead(404).end();
    }
  }
  const name = url.slice(1);
  res.writeHead(200, { "content-type": "text/html" });
  res.end(`<!doctype html><meta charset="utf-8"><body style="margin:0;background:#e2cfaf;color:#1f2731;display:inline-block">${pages[name]}</body>`);
}).listen(0);
const port = server.address().port;

const browser = await chromium.launch();
const pg = await browser.newPage({ viewport: { width: 800, height: 600 }, deviceScaleFactor: 1 });
for (const name of Object.keys(pages)) {
  await pg.goto(`http://localhost:${port}/${name}`);
  await pg.waitForLoadState("networkidle");
  const box = await pg.locator("table").boundingBox();
  await pg.setViewportSize({ width: Math.ceil(box.width), height: Math.ceil(box.height) });
  await pg.screenshot({ path: join(dir, ROUND === 1 ? `${name}.png` : `${name}-${ROUND}.png`), fullPage: true });
}
await browser.close();
server.close();
console.log("done");
