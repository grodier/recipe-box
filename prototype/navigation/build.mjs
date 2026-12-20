// Prototype for #85. Throwaway.
// Run: node prototype/navigation/build.mjs [variant ...]
// Writes pages/<variant>/<page>.html and shots/<variant>-<page>-<width>.png.
// Each variants/<id>.mjs exports { id, name, pages: { name: html } }.
import { createServer } from "node:http";
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join, extname } from "node:path";
import { createRequire } from "node:module";
const { chromium } = createRequire(import.meta.url)("playwright");

const dir = import.meta.dirname;
const only = process.argv.slice(2);
const files = readdirSync(join(dir, "variants")).filter((f) => f.endsWith(".mjs"));
const variants = [];
for (const f of files) {
  const v = await import(join(dir, "variants", f));
  if (!only.length || only.includes(v.id)) variants.push(v);
}

for (const v of variants) {
  mkdirSync(join(dir, "pages", v.id), { recursive: true });
  for (const [name, html] of Object.entries(v.pages)) writeFileSync(join(dir, "pages", v.id, `${name}.html`), html);
}
mkdirSync(join(dir, "shots"), { recursive: true });

const types = { ".css": "text/css", ".woff2": "font/woff2", ".html": "text/html", ".png": "image/png" };
const server = createServer((req, res) => {
  const url = decodeURIComponent(req.url.split("?")[0]);
  const p = url.startsWith("/static/assets/")
    ? join(dir, "assets", url.slice("/static/assets/".length))
    : join(dir, url.startsWith("/shots/") ? "" : "pages", url.slice(1));
  try {
    const body = readFileSync(p);
    res.writeHead(200, { "content-type": types[extname(p)] ?? "text/plain" });
    res.end(body);
  } catch {
    res.writeHead(404).end();
  }
}).listen(0);
const port = server.address().port;

const browser = await chromium.launch();
for (const [width, height] of [
  [390, 844],
  [1280, 800],
]) {
  const pg = await browser.newPage({ viewport: { width, height }, deviceScaleFactor: 2 });
  for (const v of variants) {
    for (const name of Object.keys(v.pages)) {
      await pg.goto(`http://localhost:${port}/${v.id}/${name}.html`);
      await pg.evaluate(() => document.fonts.ready);
      await pg.screenshot({ path: join(dir, "shots", `${v.id}-${name}-${width}.png`) });
    }
  }
  await pg.close();
}
await browser.close();
server.close();
console.log("done:", variants.map((v) => v.id).join(", "));
