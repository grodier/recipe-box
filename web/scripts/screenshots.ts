// Run it with make screenshots: run directly, it uses whatever bin/www was last built.
import { execFileSync, spawn, spawnSync } from "node:child_process";
import { existsSync, mkdirSync } from "node:fs";
import { createServer } from "node:net";
import { join } from "node:path";
import { chromium, type Browser, type Page } from "playwright";

// Every page, in one place: a new page adds one line here.
const PAGES: { name: string; loggedIn: boolean; open: (page: Page) => Promise<unknown> }[] = [
  { name: "login", loggedIn: false, open: (page) => page.goto("/login") },
  {
    name: "login-error",
    loggedIn: false,
    open: (page) => submit(page, "/login", { email: SAMPLE.email, password: "not-the-password" }),
  },
  { name: "signup", loggedIn: false, open: (page) => page.goto("/signup") },
  // The invited email, so the reply is the form with its field errors, not invite-only.
  {
    name: "signup-error",
    loggedIn: false,
    open: (page) => submit(page, "/signup", { name: "", email: SAMPLE.email, password: "short" }),
  },
  // Invite-only has no address: it's the reply to signing up with an email not on the list.
  { name: "invite-only", loggedIn: false, open: (page) => signUp(page, "outsider@example.com") },
  { name: "parts", loggedIn: false, open: (page) => page.goto("/dev/parts") },
  { name: "recipes", loggedIn: true, open: (page) => page.goto("/spaces/self/recipes") },
  { name: "add-recipe", loggedIn: true, open: (page) => page.goto("/spaces/self/recipes/new") },
  {
    name: "add-recipe-error",
    loggedIn: true,
    open: (page) => submit(page, "/spaces/self/recipes/new", { title: "", link: "Grandma's dal" }),
  },
  // Saves a new recipe each time, so the sample space gains one per width and run.
  {
    name: "recipe",
    loggedIn: true,
    open: (page) =>
      submit(page, "/spaces/self/recipes/new", {
        title: "Chicken thighs with lemon",
        link: "https://www.bonappetit.com/recipe/lemon-chicken",
      }),
  },
  { name: "settings", loggedIn: true, open: (page) => page.goto("/settings") },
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
    const page = await context.newPage();
    for (const p of PAGES.filter((p) => !p.loggedIn)) await capture(page, p, width);
    await logInSample(page);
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
  await p.open(page);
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
    await page.locator(`input[name="${name}"]`).fill(value);
  }
  await Promise.all([
    page.waitForResponse((r) => r.request().method() === "POST"),
    page.locator("form button[type=submit]").click(),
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
      `couldn't sign in the sample account ${SAMPLE.email}; the page says:\n${await page.innerText("main")}`,
    );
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
