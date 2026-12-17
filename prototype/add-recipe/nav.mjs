// Prototype for #10: where the "Add recipe" form lives. Throwaway.
// Run: node prototype/add-recipe/build.mjs  (writes pages/ and shots/)
import { createServer } from "node:http";
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join, extname } from "node:path";
import { chromium } from "playwright";

const dir = join(import.meta.dirname);
const css = readdirSync(join(dir, "assets")).find((f) => f.endsWith(".css"));

const extra = `
<style>
  .topbar__nav { display:flex; gap: var(--space-xs); margin-right:auto; }
  .topbar__nav a { padding: .35rem .8rem; border-radius: var(--radius-pill); color: var(--text); text-decoration:none; font-family: var(--font-round); font-weight:700; }
  .topbar__nav a[aria-current="page"] { background: var(--success); color: var(--surface); }
  .page-head { display:flex; align-items:center; justify-content:space-between; gap: var(--space-s); margin-bottom: var(--space-m); }
  .page-head h1 { margin:0; }
  main.stack > .back { align-self: flex-start; }
  .proto-tag { position:fixed; bottom:90px; right:8px; background:#1f2731; color:#fffcf5; font: 12px/1.2 sans-serif; padding:4px 8px; border-radius:6px; z-index:99; }
  details.add > summary { list-style:none; cursor:pointer; display:inline-flex; }
  details.add > summary::-webkit-details-marker { display:none; }
  details.add[open] > summary { display:none; }
</style>`;

const head = (title) => `<!doctype html><html lang="en"><head><meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>${title} - Recipe box</title><link rel="stylesheet" href="/static/assets/${css}" />${extra}${extraNav}</head>`;


const bar = (nav = "") => `
<header class="topbar">
  <a class="topbar__space" href="#">Rodier kitchen <span aria-hidden="true">▾</span></a>
  ${nav}
  <a class="topbar__account" href="#" style="margin-left:auto"><span class="avatar" aria-hidden="true">G</span><span class="topbar__name">George</span></a>
</header>`;

const rows = [
  ["Chicken thighs with lemon", "bonappetit.com", "4.5", "cooked 3 times · last 12 March"],
  ["Miso butter noodles", "instagram.com", "3", "cooked once · 2 March"],
  ["Sheet-pan gnocchi with peppers", "smittenkitchen.com", "5", "cooked twice · 24 February"],
  ["Crispy tofu tacos", "nytimes.com", "", "not cooked yet"],
];
const list = `<ul class="list">${rows.map(([t, s, st, c]) => `
<li><a class="list__link" href="#"><span class="photo photo--thumb photo--none" aria-hidden="true"></span>
<span class="list__title">${t}</span>
${st ? `<span class="list__stars stars"><span class="stars__value">${st}</span> ★</span>` : `<span class="list__stars stars stars--none">No stars</span>`}
<span class="list__meta"><span class="list__source">${s}</span><span class="list__cooks"><span class="list__count">${c}</span></span></span></a></li>`).join("")}</ul>`;

const head1 = `<div class="page-head"><h1>Recipes</h1><a class="btn" href="#">Add recipe</a></div>`;

const tray = `<nav class="tray" aria-label="Rodier kitchen"><a href="#" aria-current="page">Recipes</a><a href="#">Calendar</a></nav>`;
const tabbar = `<nav class="tabbar" aria-label="Rodier kitchen"><a href="#" aria-current="page"><span aria-hidden="true">☰</span>Recipes</a><a href="#"><span aria-hidden="true">▦</span>Calendar</a></nav>`;
const inbar = `<nav class="topbar__nav" aria-label="Rodier kitchen"><a href="#" aria-current="page">Recipes</a><a href="#">Calendar</a></nav>`;

const page = (tag, top, body, after = "") =>
  `${head("Recipes")}<body class="page--app">${top}<main>${body}</main>${after}<span class="proto-tag">${tag}</span></body></html>`;

const extraNav = `<style>
  .tray { display:flex; gap:4px; padding:4px; margin: 0 0 var(--space-l); background: var(--wall); border: var(--rim); border-radius: var(--radius-pill); }
  .tray a { flex:1; text-align:center; padding:.55rem 0; border-radius: var(--radius-pill); font-family: var(--font-round); font-weight:800; color: var(--text); text-decoration:none; }
  .tray a[aria-current="page"] { background: var(--surface); border: var(--rim); }
  .tabbar { position:fixed; left:0; right:0; bottom:0; display:flex; background: var(--surface); border-top: var(--rim); padding: 6px 0 calc(6px + env(safe-area-inset-bottom)); z-index:20; }
  .tabbar a { flex:1; display:flex; flex-direction:column; align-items:center; gap:2px; font-family: var(--font-round); font-weight:800; font-size:.8rem; color: var(--muted); text-decoration:none; }
  .tabbar a span { font-size:1.4rem; line-height:1; }
  .tabbar a[aria-current="page"] { color: var(--success); }
  .has-tabbar main { padding-bottom: 6rem; }
  .topbar__nav { margin-right:0 !important; }
</style>`;

const pages = {
  "nav-1-tray": page("1 · tabs on the page", bar(), `${tray}${head1}${list}`),
  "nav-2-tabbar": page("2 · tab bar at the bottom", bar(), `${head1}${list}`, tabbar),
  "nav-3-inbar": page("3 · links in the top bar", bar(inbar), `${head1}${list}`),
};
mkdirSync(join(dir, "pages"), { recursive: true });
mkdirSync(join(dir, "shots"), { recursive: true });
for (const [name, html] of Object.entries(pages)) writeFileSync(join(dir, "pages", `${name}.html`), html);

const types = { ".css": "text/css", ".woff2": "font/woff2", ".html": "text/html" };
const server = createServer((req, res) => {
  const p = req.url.startsWith("/static/assets/")
    ? join(dir, "assets", req.url.slice("/static/assets/".length))
    : join(dir, "pages", req.url.slice(1));
  try {
    const body = readFileSync(p);
    res.writeHead(200, { "content-type": types[extname(p)] ?? "text/plain" });
    res.end(body);
  } catch {
    res.writeHead(404).end();
  }
}).listen(0);
const port = server.address().port;

const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
for (const width of [390, 1280]) {
  const pg = await browser.newPage({ viewport: { width, height: 844 }, deviceScaleFactor: 2 });
  for (const name of Object.keys(pages)) {
    await pg.goto(`http://localhost:${port}/${name}.html`);
    await pg.evaluate(() => document.fonts.ready);
    await pg.screenshot({ path: join(dir, "shots", `${name}-${width}.png`), fullPage: width === 390 });
  }
  await pg.close();
}
await browser.close();
server.close();
console.log("done");
