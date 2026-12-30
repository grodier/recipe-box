// Run it with make screenshots: run directly, it uses whatever bin/www was last built.
import { execFileSync, spawn, spawnSync } from "node:child_process";
import { existsSync, mkdirSync } from "node:fs";
import { createServer } from "node:net";
import { join } from "node:path";
import { chromium, type Browser, type Page, type Response } from "playwright";

// Every page, in one place: a new page adds one line here. Status guards
// against saving a rate-limited reply in the page's place.
const PAGES: { name: string; status: number; loggedIn: boolean; open: (page: Page) => Promise<unknown> }[] = [
  { name: "login", status: 200, loggedIn: false, open: (page) => page.goto("/login") },
  {
    name: "login-error",
    status: 422,
    loggedIn: false,
    open: (page) => submit(page, "/login", { email: SAMPLE.email, password: "not-the-password" }),
  },
  { name: "signup", status: 200, loggedIn: false, open: (page) => page.goto("/signup") },
  // The invited email, so the reply is the form with its field errors, not invite-only.
  {
    name: "signup-error",
    status: 422,
    loggedIn: false,
    open: (page) => submit(page, "/signup", { name: "", email: SAMPLE.email, password: "short" }),
  },
  // Invite-only has no address: it's the reply to signing up with an email not on the list.
  { name: "invite-only", status: 403, loggedIn: false, open: (page) => signUp(page, "outsider@example.com") },
  { name: "not-found-logged-out", status: 404, loggedIn: false, open: (page) => page.goto("/no-such-page") },
  { name: "parts", status: 200, loggedIn: false, open: (page) => page.goto("/dev/parts") },
  { name: "recipes", status: 200, loggedIn: true, open: (page) => page.goto("/recipes") },
  {
    name: "recipes-space-menu",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      const opened = await page.goto("/recipes");
      await page.locator("summary").click();
      return opened;
    },
  },
  {
    name: "recipes-one-space",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      await page.goto("/recipes");
      await page.locator("summary").click();
      await page.getByRole("navigation", { name: "Spaces" }).getByRole("link", { name: "Rodier kitchen" }).click();
      await page.waitForURL("**/recipes?space=*");
      await page.waitForLoadState("load");
    },
  },
  { name: "add-recipe", status: 200, loggedIn: true, open: (page) => page.goto("/recipes/new") },
  {
    name: "add-recipe-error",
    status: 422,
    loggedIn: true,
    open: (page) => submit(page, "/recipes/new", { title: "", link: "Grandma's dal" }),
  },
  {
    name: "add-recipe-unreadable-page",
    status: 422,
    loggedIn: true,
    open: async (page) => {
      await page.goto("/recipes/new");
      await page.getByLabel(/^Link/).fill("https://recipes.invalid/dal");
      await Promise.all([
        page.waitForResponse((r) => r.request().method() === "POST"),
        page.getByRole("button", { name: "Fetch details" }).click(),
      ]);
      await page.waitForLoadState("load");
    },
  },
  {
    name: "recipe",
    status: 200,
    loggedIn: true,
    open: openRecipe,
  },
  { name: "recipe-changed", status: 200, loggedIn: true, open: (page) => openRecipe(page, "Grandma's dal") },
  { name: "edit-recipe", status: 200, loggedIn: true, open: openEditRecipe },
  {
    name: "edit-recipe-changed-since",
    status: 409,
    loggedIn: true,
    open: async (page) => {
      await openEditRecipe(page, "Grandma's dal");
      // Why: a recipe's first version, which saveSampleEdit replaced, has the recipe's own TID.
      const first = new URL(page.url()).pathname.split("/").at(-2)!;
      await page
        .locator("input[name=opened_version]")
        .evaluate((opened, tid) => opened.setAttribute("value", tid), first);
      await page.getByLabel(/^Description/).fill("Red lentils, and more garlic than you'd think.");
      await Promise.all([
        page.waitForResponse((r) => r.request().method() === "POST"),
        page.getByRole("button", { name: "Save" }).click(),
      ]);
      await page.waitForLoadState("load");
    },
  },
  { name: "log-cook", status: 200, loggedIn: true, open: (page) => page.goto("/cooks/new?from=/spaces/self") },
  {
    name: "log-cook-older-day",
    status: 200,
    loggedIn: true,
    open: (page) => page.goto("/cooks/new?from=/calendar?day=2026-12-14&date=2026-12-14"),
  },
  {
    name: "log-cook-error",
    status: 422,
    loggedIn: true,
    open: (page) => submit(page, "/cooks/new", { title: "", link: "Grandma's dal", date: "" }),
  },
  {
    name: "log-cook-recipe",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      await openRecipe(page);
      await page.getByRole("link", { name: "Log a cook" }).click();
      await page.waitForURL("**/cooks/new?*");
      await page.waitForLoadState("load");
    },
  },
  {
    name: "cook",
    status: 200,
    loggedIn: true,
    open: openCook,
  },
  {
    name: "cook-from-calendar",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      await page.goto("/calendar?day=2026-12-14");
      await page.getByRole("link", { name: /^Weeknight dal/ }).click();
      await page.waitForURL("**/cooks/*");
      await page.waitForLoadState("load");
    },
  },
  { name: "edit-cook", status: 200, loggedIn: true, open: openEditCook },
  {
    name: "edit-cook-error",
    status: 422,
    loggedIn: true,
    open: async (page) => {
      await openEditCook(page);
      await submit(page, page.url(), { date: "" });
    },
  },
  {
    name: "delete-cook",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      await openCook(page);
      await page.goto(`${page.url()}/delete`);
    },
  },
  {
    name: "note",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      await openCook(page);
      await page.goto(`${page.url()}/note`);
    },
  },
  { name: "settings", status: 200, loggedIn: true, open: (page) => page.goto("/settings") },
  { name: "new-space", status: 200, loggedIn: true, open: (page) => page.goto("/spaces/new") },
  { name: "new-space-error", status: 422, loggedIn: true, open: (page) => submit(page, "/spaces/new", { name: "" }) },
  {
    name: "space",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      await page.goto("/settings");
      await page.getByRole("link", { name: /^Rodier kitchen/ }).click();
      await page.waitForLoadState("load");
    },
  },
  { name: "space-personal", status: 200, loggedIn: true, open: (page) => page.goto("/spaces/self") },
  { name: "calendar", status: 200, loggedIn: true, open: (page) => page.goto("/calendar") },
  { name: "calendar-day", status: 200, loggedIn: true, open: (page) => page.goto("/calendar?day=2026-12-14") },
  {
    name: "calendar-week",
    status: 200,
    loggedIn: true,
    open: (page) => page.goto("/calendar?day=2026-12-16&view=week"),
  },
  {
    name: "calendar-week-future-day",
    status: 200,
    loggedIn: true,
    open: (page) => {
      const inThreeDays = new Date(Date.now() + 3 * 24 * 60 * 60 * 1000).toISOString().slice(0, 10);
      return page.goto(`/calendar?day=${inThreeDays}&view=week`);
    },
  },
  {
    name: "calendar-one-space",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      await page.goto("/calendar?day=2026-12-14");
      await page.locator("summary").click();
      await page.getByRole("navigation", { name: "Spaces" }).getByRole("link", { name: "Rodier kitchen" }).click();
      await page.waitForURL("**/calendar?*space=*");
      await page.waitForLoadState("load");
    },
  },
  {
    name: "calendar-space-menu",
    status: 200,
    loggedIn: true,
    open: async (page) => {
      const opened = await page.goto("/calendar?day=2026-12-14");
      await page.locator("summary").click();
      return opened;
    },
  },
  {
    name: "calendar-year",
    status: 200,
    loggedIn: true,
    open: (page) => page.goto("/calendar?day=2026-11-30&year=2026"),
  },
  {
    name: "calendar-week-last-year",
    status: 200,
    loggedIn: true,
    open: (page) => page.goto("/calendar?day=2025-07-01&view=week"),
  },
  { name: "calendar-empty-day", status: 200, loggedIn: true, open: (page) => page.goto("/calendar?day=2026-12-16") },
  {
    name: "unreadable-form",
    status: 400,
    loggedIn: true,
    open: async (page) => {
      await page.goto("/recipes/new");
      await page.locator("input[name=tid]").evaluate((tid) => tid.setAttribute("value", "x"));
      await page.getByRole("button", { name: "Save" }).click({ noWaitAfter: true });
      await page.waitForURL("**/recipes/new");
      await page.getByRole("heading", { name: "That form couldn't be read" }).waitFor();
    },
  },
  { name: "not-found", status: 404, loggedIn: true, open: (page) => page.goto("/no-such-page") },
  { name: "discover", status: 200, loggedIn: true, open: (page) => page.goto("/discover") },
];

const WIDTHS = [390, 1280];
const HEIGHT = 844;

const SAMPLE = {
  name: "Sample Cook",
  email: "sample@example.com",
  password: "screenshots-sample-password",
};

const root = join(import.meta.dirname, "..", "..");
const outDir = join(root, "screenshots");
const binary = join(root, "bin", "www");

const dsn = process.env.RECIPEBOX_TEST_DB_DSN;
if (!dsn) {
  fail(
    "RECIPEBOX_TEST_DB_DSN is unset. Set it to a test database (see .env.example); screenshots sign up a sample account there.",
  );
}

if (!existsSync(binary)) fail("bin/www is missing; run make screenshots, which builds it.");
try {
  execFileSync(binary, ["migrate", "-db-dsn", dsn], { stdio: "inherit" });
} catch {
  fail("couldn't migrate the test database; see the error above.");
}

const port = await freePort();
const baseURL = `http://localhost:${port}`;
const app = spawn(
  binary,
  ["-env", "development", "-port", String(port), "-db-dsn", dsn, "-signup-emails", SAMPLE.email, "-proxy-hops", "0"],
  { stdio: ["ignore", "pipe", "pipe"] },
);
let appLog = "";
app.stdout.on("data", (d) => (appLog += d));
app.stderr.on("data", (d) => (appLog += d));

let browser: Browser | undefined;
try {
  await waitForApp();
  browser = await launchChromium();
  mkdirSync(outDir, { recursive: true });
  for (const width of WIDTHS) {
    const context = await browser.newContext({
      baseURL,
      viewport: { width, height: HEIGHT },
      colorScheme: "light",
    });
    await context.route("https://img.example.com/*", (route) =>
      route.fulfill({
        contentType: "image/svg+xml",
        body: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300" preserveAspectRatio="xMidYMid slice">
  <rect width="400" height="300" fill="#c8553d"/><circle cx="200" cy="150" r="110" fill="#f2d0a4"/>
  <circle cx="167" cy="182" r="20" fill="#588b8b"/><circle cx="182" cy="125" r="33" fill="#588b8b"/>
  <circle cx="247" cy="167" r="33" fill="#588b8b"/></svg>`,
      }),
    );
    const page = await context.newPage();
    for (const p of PAGES.filter((p) => !p.loggedIn)) await capture(page, p, width);
    await logInSample(page);
    await saveSampleRecipes(page);
    await saveSampleEdit(page);
    await saveSampleSpace(page);
    await saveSampleCook(page);
    await saveSampleCalendar(page);
    for (const p of PAGES.filter((p) => p.loggedIn)) await capture(page, p, width);
    await context.close();
  }
} catch (err) {
  if (appLog) console.error(`App output:\n${appLog}`);
  console.error(`make screenshots: ${err instanceof Error ? err.message : String(err)}`);
  process.exitCode = 1;
} finally {
  await browser?.close();
  app.kill();
}

async function capture(page: Page, p: (typeof PAGES)[number], width: number) {
  // After a redirect this holds the status of the page it landed on.
  let got: number | undefined;
  const onResponse = (r: Response) => {
    if (r.request().isNavigationRequest() && r.frame() === page.mainFrame()) got = r.status();
  };
  page.on("response", onResponse);
  const openError = await p.open(page).then(
    () => undefined,
    (err: unknown) => err ?? new Error(`${p.name} at ${width}px failed to open`),
  );
  page.off("response", onResponse);
  // Why: the login form answers 200, so a dropped session passes the status check.
  if (p.loggedIn && new URL(page.url()).pathname === "/login") {
    throw new Error(`${p.name} at ${width}px landed on the login form; the sample account's session dropped`);
  }
  if (openError) throw openError;
  if (got !== p.status) {
    throw new Error(
      `${p.name} at ${width}px answered ${got ?? "nothing"}, not ${p.status}; the page says:\n${await page.innerText("body")}`,
    );
  }
  const file = join(outDir, `${p.name}-${width}.png`);
  await page.screenshot({ path: file, fullPage: true });
  console.log(`saved ${file.slice(root.length + 1)}`);
}

function signUp(page: Page, email: string) {
  return submit(page, "/signup", { name: SAMPLE.name, email, password: SAMPLE.password });
}

async function submit(page: Page, path: string, fields: Record<string, string>) {
  await page.goto(path);
  for (const [name, value] of Object.entries(fields)) {
    await page.locator(`[name="${name}"]`).fill(value);
  }
  await Promise.all([
    page.waitForResponse((r) => r.request().method() === "POST"),
    page.locator("form button[type=submit]").last().click(),
  ]);
  await page.waitForLoadState("load");
}

// Logs in instead when the account already exists (an earlier width or run made it).
async function logInSample(page: Page) {
  await signUp(page, SAMPLE.email);
  if (new URL(page.url()).pathname === "/signup") {
    await submit(page, "/login", { email: SAMPLE.email, password: SAMPLE.password });
  }
  if (["/signup", "/login"].includes(new URL(page.url()).pathname)) {
    throw new Error(
      `couldn't sign in the sample account ${SAMPLE.email}; the page says:\n${await page.innerText("body")}`,
    );
  }
}

// Why: an earlier width or run may have saved them. Saving all four again
// when one is missing keeps them the newest on Recipes.
async function saveSampleRecipes(page: Page) {
  const oldestFirst: Record<string, string>[] = [
    {
      title: "Grandma's dal",
      ingredients: "200 g red lentils\n1 onion, sliced\n4 cloves garlic\n½ tsp turmeric\n1 tsp cumin seeds",
      steps:
        "Boil the lentils with the turmeric for 20 minutes, until they fall apart.\nFry the onion, garlic and cumin in plenty of oil until brown.\nStir everything together and salt it.",
    },
    {
      title: "Sheet-pan gnocchi with peppers and a very long title that wraps",
      link: "https://smittenkitchen.com/gnocchi",
    },
    { title: "Miso butter noodles", link: "https://www.instagram.com/p/miso-noodles" },
    {
      title: "Chicken thighs with lemon",
      link: "https://www.bonappetit.com/recipe/lemon-chicken",
      image: "https://img.example.com/chicken.svg",
      ingredients:
        "▢ 8 chicken thighs, bone in and skin on\n▢ 2 tbsp olive oil\n▢ 1 tsp flaky salt\n▢ Black pepper\n\nFor the sauce:\n▢ 2 lemons, thinly sliced\n▢ 6 cloves garlic, crushed\n▢ 250 ml chicken stock\n▢ A small handful of thyme, leaves picked, plus a few whole sprigs to finish",
      steps:
        "1. Heat the oven to 220°C and pat the thighs dry.\n2. Rub them with the oil, salt and pepper.\n\nFor the sauce:\n3. Lay the lemon slices and garlic in a roasting tin, pour in the stock and put the thighs on top, skin side up.\n4. Roast for 40 minutes, until the skin is crisp and the lemons have collapsed into the sauce.\n5. Rest for 5 minutes, then scatter over the thyme.",
      description: "Crisp-skinned thighs, roasted over lemon slices that turn into the sauce.",
    },
  ];
  await page.goto("/recipes?space=self");
  const saved = await Promise.all(oldestFirst.map((r) => page.getByRole("link", { name: r.title }).count()));
  if (saved.every((n) => n > 0)) return;
  for (const r of oldestFirst) await submit(page, "/recipes/new?from=/recipes?space=self", r);
}

// Why: an earlier width or run may have made the sample space.
async function saveSampleSpace(page: Page) {
  await page.goto("/settings");
  if ((await page.getByRole("link", { name: /^Rodier kitchen/ }).count()) > 0) return;
  await submit(page, "/spaces/new", { name: "Rodier kitchen" });
}

async function openRecipe(page: Page, title = "Chicken thighs with lemon") {
  await page.goto("/recipes?space=self");
  await page.getByRole("link", { name: title }).first().click();
  await page.waitForURL("**/recipes/*");
  await page.waitForLoadState("load");
}

async function openEditRecipe(page: Page, title?: string) {
  await openRecipe(page, title);
  await page.getByRole("link", { name: "Edit recipe" }).click();
  await page.waitForURL("**/edit");
  await page.waitForLoadState("load");
}

async function saveSampleEdit(page: Page) {
  await openEditRecipe(page, "Grandma's dal");
  await submit(page, page.url(), { description: "Red lentils, cooked down until they fall apart." });
}

async function openCook(page: Page) {
  await openRecipe(page);
  await page.locator('a[href*="/cooks/"]:not([href*="/new"])').first().click();
  await page.waitForURL("**/cooks/*");
  await page.waitForLoadState("load");
}

async function openEditCook(page: Page) {
  await openCook(page);
  await page.getByRole("link", { name: "Edit cook" }).click();
  await page.waitForURL("**/edit");
  await page.waitForLoadState("load");
}

async function saveSampleCook(page: Page) {
  await openRecipe(page);
  if ((await page.getByRole("heading", { name: "Cooks" }).count()) > 0) return;
  await page.getByRole("link", { name: "Log a cook" }).click();
  await page.waitForURL("**/cooks/new?*");
  await page.getByRole("radio", { name: "4 stars" }).check();
  await page.getByLabel("Notes").fill("Used thighs, doubled the garlic.\nToo salty. Half the stock next time.");
  await page.getByRole("button", { name: "Save" }).click();
  await page.waitForURL("**/recipes/*");
}

async function saveSampleCalendar(page: Page) {
  await page.goto("/calendar?day=2026-12-14");
  if ((await page.getByRole("link", { name: "Saturday 19 December, 4 cooks" }).count()) > 0) return;
  await page.goto("/settings");
  const kitchen = await page.getByRole("link", { name: /^Rodier kitchen/ }).getAttribute("href");
  await submit(page, `/recipes/new?from=${kitchen}`, {
    title: "Miso butter noodles",
    link: "https://www.instagram.com/p/miso-noodles",
  });
  const cooks = [
    { date: "2026-11-30", space: kitchen, title: "Miso salmon", stars: 4 },
    { date: "2026-12-04", space: kitchen, title: "French onion soup", stars: 5 },
    { date: "2026-12-09", space: kitchen, title: "Leek and potato soup", stars: 3 },
    { date: "2026-12-12", space: "/spaces/self", recipe: "Miso butter noodles", stars: 4 },
    { date: "2026-12-14", space: "/spaces/self", recipe: "Chicken thighs with lemon", stars: 5 },
    { date: "2026-12-14", space: kitchen, title: "Weeknight dal", stars: 4 },
    {
      date: "2026-12-15",
      space: kitchen,
      title: "Slow-roasted tomato and white bean stew with crispy sage and lemon",
      stars: 4,
    },
    { date: "2026-12-18", space: "/spaces/self", recipe: "Grandma's dal", stars: 0 },
    { date: "2026-12-18", space: kitchen, title: "Kimchi fried rice", stars: 5 },
    { date: "2026-12-18", space: kitchen, title: "Pasta e ceci", stars: 0 },
    { date: "2026-12-19", space: kitchen, title: "Buttermilk pancakes", stars: 4 },
    { date: "2026-12-19", space: kitchen, title: "Smash burgers", stars: 5 },
    { date: "2026-12-19", space: kitchen, title: "Overnight focaccia", stars: 3 },
    { date: "2026-12-19", space: "/spaces/self", recipe: "Grandma's dal", stars: 0 },
  ];
  for (const c of cooks) {
    await page.goto(`/cooks/new?from=${c.space}&date=${c.date}`);
    if (c.recipe) await page.getByLabel("Recipe", { exact: true }).selectOption({ label: c.recipe });
    else await page.getByLabel("Title").fill(c.title!);
    if (c.stars) await page.locator(`input[name=stars][value="${c.stars}"]`).check();
    await page.getByRole("button", { name: "Save" }).click();
    await page.waitForURL(`**${c.space}`);
  }
}

// Playwright's own Chromium, downloaded if missing; where the download is
// blocked, a Chromium already on the machine.
async function launchChromium(): Promise<Browser> {
  try {
    return await chromium.launch();
  } catch {
    const install = spawnSync("npx", ["playwright", "install", "chromium"], {
      cwd: join(root, "web"),
      stdio: "inherit",
    });
    if (install.status === 0) return chromium.launch();
  }
  const installed = [process.env.CHROME_PATH, "/opt/pw-browsers/chromium"].find((p) => p && existsSync(p));
  if (!installed) {
    throw new Error(
      "No Chromium: Playwright's download failed and none is installed. Set CHROME_PATH to a Chromium or Chrome binary.",
    );
  }
  console.log(`using the installed Chromium at ${installed}`);
  return chromium.launch({ executablePath: installed });
}

async function waitForApp() {
  for (let i = 0; i < 100; i++) {
    if (app.exitCode !== null) throw new Error("the app stopped before it was ready");
    try {
      if ((await fetch(`${baseURL}/healthcheck`)).ok) return;
    } catch {
      // not listening yet
    }
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error("the app didn't answer within 10 seconds");
}

function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const s = createServer();
    s.listen(0, () => {
      const address = s.address();
      s.close(() => (address && typeof address === "object" ? resolve(address.port) : reject(new Error("no port"))));
    });
  });
}

function fail(message: string): never {
  console.error(`make screenshots: ${message}`);
  process.exit(1);
}
