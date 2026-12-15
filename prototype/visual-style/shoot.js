// Screenshots each built page: node shoot.js <variant>. Writes shots/<variant>/<page>-<phone|desktop>-<light|dark>.png
const { chromium } = require("playwright");
const fs = require("fs"), path = require("path");
const v = process.argv[2];
const pages = ["specimen", "login", "box", "recipe", "cook-form", "calendar"];
(async () => {
  const browser = await chromium.launch();
  const dir = path.join(__dirname, "shots", v);
  fs.mkdirSync(dir, { recursive: true });
  const sizes = [["phone", { width: 390, height: 844 }, 2], ["desktop", { width: 1280, height: 900 }, 1]];
  for (const [name, viewport, dpr] of sizes)
    for (const scheme of ["light", "dark"]) {
      const ctx = await browser.newContext({ viewport, deviceScaleFactor: dpr, colorScheme: scheme });
      const page = await ctx.newPage();
      for (const p of pages) {
        await page.goto("file://" + path.join(__dirname, "out", v, p + ".html"));
        await page.evaluate(() => document.getElementById("proto")?.remove());
        await page.screenshot({ path: path.join(dir, `${p}-${name}-${scheme}.png`), fullPage: true });
        if (p === "box" && (await page.$("#view-grid"))) {
          await page.click("label[for=view-grid]");
          await page.waitForTimeout(100);
          await page.screenshot({ path: path.join(dir, `box-grid-${name}-${scheme}.png`), fullPage: true });
        }
      }
      await ctx.close();
    }
  await browser.close();
  console.log("shots in", dir);
})();
