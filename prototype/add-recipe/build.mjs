// Prototype for #10: where the "Add recipe" form lives. Throwaway.
// Run: node prototype/add-recipe/build.mjs  (writes pages/ and shots/)
import { createServer } from "node:http";
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join, extname } from "node:path";
import { chromium } from "playwright";

const dir = import.meta.dirname;
const css = readdirSync(join(dir, "assets")).find((f) => f.endsWith(".css"));

const extra = `
<style>
  .topbar__nav { display:flex; gap: var(--space-xs); margin-right:auto; }
  .topbar__nav a { padding: .35rem .8rem; border-radius: var(--radius-pill); color: var(--text); text-decoration:none; font-family: var(--font-round); font-weight:700; }
  .topbar__nav a[aria-current="page"] { background: var(--success); color: var(--surface); }
  .page-head { display:flex; align-items:center; justify-content:space-between; gap: var(--space-s); margin-bottom: var(--space-m); }
  .page-head h1 { margin:0; }
  main.stack > .back { align-self: flex-start; }
  .proto-tag { position:fixed; bottom:8px; right:8px; background:#1f2731; color:#fffcf5; font: 12px/1.2 sans-serif; padding:4px 8px; border-radius:6px; z-index:99; }
  details.add > summary { list-style:none; cursor:pointer; display:inline-flex; }
  details.add > summary::-webkit-details-marker { display:none; }
  details.add[open] > summary { display:none; }
</style>`;

const head = (title) => `<!doctype html><html lang="en"><head><meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>${title} - Recipe box</title><link rel="stylesheet" href="/static/assets/${css}" />${extra}</head>`;

const topbar = (current) => `
<header class="topbar">
  <a class="topbar__space" href="/">Personal</a>
  <nav class="topbar__nav" aria-label="Space">
    <a href="#"${current === "box" ? ' aria-current="page"' : ""}>Box</a>
  </nav>
  <a class="topbar__account" href="#"><span class="avatar" aria-hidden="true">G</span><span class="topbar__name">George</span></a>
</header>`;

const recipes = [
  ["Chicken thighs with lemon", "bonappetit.com"],
  ["Miso butter noodles", "instagram.com"],
  ["Sheet-pan gnocchi with peppers and a very long title that wraps", "smittenkitchen.com"],
  ["Grandma's dal", "No link"],
];

const row = ([title, site]) => `
<li><a class="list__link" href="#">
  <span class="photo photo--thumb photo--none" aria-hidden="true"></span>
  <span class="list__title">${title}</span>
  <span class="list__stars stars stars--none">No stars</span>
  <span class="list__meta"><span class="list__source">${site}</span>
  <span class="list__cooks"><span class="list__count">not cooked yet</span></span></span>
</a></li>`;

const list = (rs) => `<ul class="list">${rs.map(row).join("")}</ul>`;

const fields = ({ error = false, blue = true, label = "Save" } = {}) => `
  <div class="field"><label for="title">Title</label>
    <input id="title" name="title" type="text" value=""${error ? ' aria-invalid="true" aria-describedby="title-error"' : ""} />
    ${error ? '<span class="error" id="title-error">Give the recipe a title.</span>' : ""}</div>
  <div class="field"><label for="link">Link <span class="hint">(optional)</span></label>
    <input id="link" name="link" type="url" inputmode="url" autocapitalize="none" value="${error ? "https://www.bonappetit.com/recipe/lemon-chicken" : ""}" /></div>
  <p class="actions"><button class="btn${blue ? "" : " btn--secondary"}" type="submit">${label}</button></p>`;

const empty = `<div class="plate"><p>No recipes yet. Add the first one you want to remember.</p></div>`;
const privateNote = `<p class="alert">Only you can see this space.</p>`;

const page = (title, tag, body, current = "box") =>
  `${head(title)}<body class="page--app">${topbar(current)}<main>${body}</main><span class="proto-tag">${tag}</span></body></html>`;

const pages = {
  // A: own page, blue button on the box.
  "a-box": page("Recipe box", "A · box", `
    <div class="page-head"><h1>Recipe box</h1><a class="btn" href="#">Add recipe</a></div>
    ${list(recipes)}`),
  "a-box-empty": page("Recipe box", "A · empty box", `
    <div class="page-head"><h1>Recipe box</h1><a class="btn" href="#">Add recipe</a></div>
    ${empty}${privateNote}`),
  "a-add-error": page("Add recipe", "A · add page, title missing", `
    <p><a class="back" href="#">Recipe box</a></p>
    <h1>Add recipe</h1>
    <form class="plate form" novalidate>${fields({ error: true })}</form>`, ""),
  // B: form always on the box, above the list.
  "b-box": page("Recipe box", "B · box", `
    <h1>Recipe box</h1>
    <h2 class="section-label">Add a recipe</h2>
    <form class="plate form" novalidate>${fields({ label: "Add recipe" })}</form>
    ${list(recipes)}`),
  "b-box-error": page("Recipe box", "B · title missing", `
    <h1>Recipe box</h1>
    <h2 class="section-label">Add a recipe</h2>
    <form class="plate form" novalidate>${fields({ error: true, label: "Add recipe" })}</form>
    ${list(recipes)}`),
  // C: a pill on the box that opens the form in place (no JavaScript).
  "c-box": page("Recipe box", "C · box, closed", `
    <div class="page-head"><h1>Recipe box</h1>
    <details class="add"><summary class="btn">Add recipe</summary></details></div>
    ${list(recipes)}`),
  "c-box-open": page("Recipe box", "C · box, opened", `
    <h1>Recipe box</h1>
    <details class="add" open><summary class="btn">Add recipe</summary>
    <form class="plate form" novalidate>${fields({ label: "Add recipe" })}
      <p class="actions"><button class="btn btn--secondary" type="button">Cancel</button></p></form></details>
    ${list(recipes)}`),
  // Same in every variant: the recipe page right after saving.
  "recipe": page("Chicken thighs with lemon", "all · recipe page", `
    <p><a class="back" href="#">Recipe box</a></p>
    <h1>Chicken thighs with lemon</h1>
    <p class="list__meta"><a href="#">bonappetit.com</a> · added by George, 17 December</p>`, ""),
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
