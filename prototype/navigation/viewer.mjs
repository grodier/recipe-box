// Prototype for #85. Throwaway. Writes index.html: a live viewer of every
// variant's pages in a phone frame and a desktop frame, for the artifact.
// Run after build.mjs: node prototype/navigation/viewer.mjs
import { readdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const dir = import.meta.dirname;
const cssFile = readdirSync(join(dir, "assets")).find((f) => f.endsWith(".css"));

// What each variant is and what it showed. Round 2 first.
const NOTES = {
  "m-top": {
    round: 5,
    letter: "M",
    title: "Log a cook in the top bar",
    line: "K after review. Tabs: Recipes, Calendar, Discover. A blue + Log a cook sits in the top bar on every page; on a recipe's page it logs that recipe. Logging a cook is a task: Cancel, at the top left as on an iPhone sheet, takes you back to where you were.",
    good: ["Log a cook is one tap from every page, always in the same place", "Where Apple puts a screen's one main action, so the iPhone app gets it for free", "On a recipe's page it fills in that recipe"],
    bad: ["Top right is a stretch for your thumb (as are N's buttons)", "It shows on Discover too, and Add recipe becomes a white button"],
  },
  "n-page": {
    round: 5,
    letter: "N",
    title: "Each page keeps its own button",
    line: "L after review. Tabs: Recipes, Calendar, Discover. No button on every page: Recipes has Add recipe, Calendar and each recipe's page have Log a cook. Logging a cook is a task: Cancel, at the top left as on an iPhone sheet, takes you back to where you were.",
    good: ["The calmest screens; Discover has no blue button", "Add recipe stays the blue button on Recipes"],
    bad: ["You can't log a cook from Recipes or Discover", "The blue button does a different job on each tab"],
  },
  "j-bar-end": {
    round: 4,
    letter: "J",
    title: "Log a cook ends the tab bar",
    line: "Tabs: Recipes, Calendar, Discover. A blue + Log a cook takes the bar's last slot after a divider. Your avatar is back in the top bar.",
    good: ["Log a cook is in thumb reach on every page"],
    bad: ["Both reviewers ranked it last: an action in the tab bar, which Apple says is for navigation only", "Screen readers announce it as a fourth place to go", "The native app has no way to build it without a custom overlay"],
  },
  "k-top": {
    round: 4,
    letter: "K",
    title: "Log a cook in the top bar",
    line: "Tabs: Recipes, Calendar, Discover. A blue + Log a cook sits in the top bar beside your avatar, on every page.",
    good: ["Where Apple puts a screen's one main action; the native app gets it for free", "Log a cook is one tap from every tab"],
    bad: ["Review found the bar wrapped at 320 px and overflowed at 768 px", "On a recipe's page it ignored the recipe; Log a cook's back link always said Recipes"],
  },
  "l-page": {
    round: 4,
    letter: "L",
    title: "Each page keeps its own button",
    line: "Tabs: Recipes, Calendar, Discover. No global +: Recipes has Add recipe, Calendar and each recipe's page have Log a cook.",
    good: ["The calmest screens; each page's one blue button fits that page", "Logging from a recipe's page matches how people log after dinner"],
    bad: ["No Log a cook on Recipes or Discover", "Review found the form didn't pick up the recipe and its back link always said Recipes"],
  },
  "g-bar-end": {
    round: 3,
    letter: "G",
    title: "+ at the end of the tab bar",
    line: "One Recipes page for every space, filtered by space. Full-width tab bar: Recipes, Calendar, You, then a blue + for Log a cook after a divider.",
    good: ["Everything in one bar at the bottom", "Nothing floats over the list"],
    bad: ["The + sits inside the bar, which Apple reserves for navigation"],
  },
  "h-float": {
    round: 3,
    letter: "H",
    title: "+ floating above the bar",
    line: "One Recipes page for every space, filtered by space. Full-width tab bar: Recipes, Calendar, You; a blue + floats above it at the right.",
    good: ["The + is apart from the tabs, as Apple asks", "Biggest target for the main job"],
    bad: ["The + covers part of the list as you scroll"],
  },
  "i-top": {
    round: 3,
    letter: "I",
    title: "+ in the top bar",
    line: "One Recipes page for every space, filtered by space. Full-width tab bar: Recipes, Calendar, You; a blue + Log a cook at the top right, as in Apple's Calendar app.",
    good: ["Nothing extra at the bottom", "The same place as on a computer"],
    bad: ["Top right is the hardest spot to reach with a thumb"],
  },
  "d-tabbar-log": {
    round: 2,
    letter: "D",
    title: "Tab bar, with Log a cook beside it",
    line: "Recipes, Calendar and All recipes in a floating tab bar; a separate blue + logs a cook from anywhere. The space's name sits small above each page title.",
    good: ["Log a cook is one tap from every page", "Follows Apple: the action sits outside the tabs", "Three tabs fill the bar"],
    bad: ["Add recipe can't be the blue button any more", "Two fixed things at the bottom of the screen"],
  },
  "e-toplinks": {
    round: 2,
    letter: "E",
    title: "Links in the top bar",
    line: "Logo, Recipes and Calendar as tabs along the top bar; nothing at the bottom. The space's name above the title opens a menu that also holds All recipes.",
    good: ["Simplest to build; nothing fixed at the bottom, so no Safari quirks", "Same bar on phone and desktop", "Pages keep their own blue button"],
    bad: ["Tabs are at the top, away from your thumb", "No room for a third or fourth section on a phone"],
  },
  "f-tabbar-you": {
    round: 2,
    letter: "F",
    title: "Tab bar with You; spaces on your page",
    line: "Four tabs: Recipes, Calendar, All recipes and You. Switching spaces lives on your page, the way Instagram and Google put account switching behind your profile.",
    good: ["Switcher out of the way, for something done rarely", "Settings and spaces become one page", "Rail on desktop mirrors the tab bar"],
    bad: ["Switching space takes two taps", "The top bar holds only the logo"],
  },
  "a-tabbar-rail": {
    round: 1,
    letter: "A",
    title: "Tab bar, rail on desktop",
    line: "Round 1. Bottom tab bar with Recipes, Calendar, All recipes; switcher in the top bar; Paper Round's rail on desktop.",
    good: [],
    bad: [],
  },
  "b-tray": {
    round: 1,
    letter: "B",
    title: "Tabs under the bar",
    line: "Round 1. A Recipes | Calendar tray under the top bar. Dropped: it reads as a toggle, not navigation.",
    good: [],
    bad: [],
  },
  "c-tabbar-action": {
    round: 1,
    letter: "C",
    title: "Tab bar with Log a cook",
    line: "Round 1. Log a cook as a raised + in the middle of a two-tab bar. Apple says tab bars are for navigation, not actions; D moves the + out of the bar.",
    good: [],
    bad: [],
  },
};

const LABELS = {
  recipes: "Recipes",
  calendar: "Calendar",
  recipe: "A recipe",
  "all-recipes": "All recipes",
  "switcher-open": "Switcher open",
  "log-cook": "Log a cook",
  you: "You",
  "recipes-rodier": "Recipes: Rodier kitchen",
  "recipes-personal": "Recipes: Personal",
  discover: "Discover",
  "log-cook-recipe": "Log a cook, from a recipe",
};

const variants = [];
for (const f of readdirSync(join(dir, "variants")).filter((f) => f.endsWith(".mjs"))) {
  const v = await import(join(dir, "variants", f));
  if (NOTES[v.id]) variants.push({ id: v.id, pages: Object.keys(v.pages), ...NOTES[v.id] });
}
variants.sort((a, b) => a.round - b.round || 0).sort((a, b) => b.round - a.round || a.letter.localeCompare(b.letter));

const data = JSON.stringify(variants.map(({ id, pages, letter, title, line, good, bad, round }) => ({ id, pages, letter, title, line, good, bad, round })));

const html = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Moving between a space's pages</title>
<meta name="claude:search" content="A live viewer of navigation prototypes for the Recipe box web app: each variant's pages shown in a phone frame and a desktop frame that you can tap through. Pick a variant and a page to compare tab bars, top-bar links and where the space switcher lives.">
<link rel="stylesheet" href="./assets/${cssFile}">
<style>
:root{color-scheme:light}
*{box-sizing:border-box;min-width:0}
body{margin:0;background:var(--bg);color:var(--text);overflow-x:clip}
.wrap{max-width:1240px;margin:0 auto;padding:24px 16px 64px}
header h1{margin:0 0 4px;font-size:clamp(1.75rem,4vw,2.5rem);line-height:1.05}
header p{margin:0;color:var(--muted);max-width:68ch}
.picker{display:flex;flex-wrap:wrap;gap:8px;margin:20px 0 6px}
.picker a{display:inline-flex;align-items:center;gap:8px;min-height:44px;padding:0 16px;border:var(--rim);border-radius:var(--radius-pill);background:var(--surface);color:var(--text);font:800 var(--text-sm) var(--font-round);text-decoration:none;box-shadow:var(--shadow-button)}
.picker a b{display:inline-grid;place-items:center;width:24px;height:24px;border-radius:50%;background:var(--wall);font-size:13px}
.picker a[aria-current]{background:var(--success);color:var(--tab-text);box-shadow:var(--shadow-pressed)}
.picker a[aria-current] b{background:var(--surface);color:var(--text)}
.picker .r1{opacity:.8}
.round-label{font:800 var(--text-xs) var(--font-round);color:var(--muted);align-self:center;margin:0 4px 0 8px}
.about{margin:16px 0}
.about h2{margin:0 0 4px;font-size:var(--text-lg)}
.about p{margin:0 0 8px;max-width:70ch}
.pc{display:flex;flex-wrap:wrap;gap:6px 18px;margin:0;padding:0;list-style:none;font-size:var(--text-sm)}
.pc li::before{content:"+ ";font-weight:800;color:var(--success)}
.pc li.bad::before{content:"− ";color:var(--danger)}
.pages{display:flex;flex-wrap:wrap;gap:6px;margin:12px 0 16px}
.pages button{min-height:40px;padding:0 14px;border:var(--rim);border-radius:var(--radius-pill);background:var(--surface);font:800 var(--text-sm) var(--font-round);color:var(--text);cursor:pointer}
.pages button[aria-pressed=true]{background:var(--accent)}
.frames{display:grid;grid-template-columns:minmax(0,320px) minmax(0,1fr);gap:24px;align-items:start}
@media(max-width:760px){.frames{grid-template-columns:minmax(0,1fr)}}
figure{margin:0}
figcaption{font:800 var(--text-sm) var(--font-round);color:var(--muted);margin-bottom:6px}
.screen{position:relative;overflow:hidden;border:var(--rim);border-radius:28px;background:var(--surface);box-shadow:var(--shadow-plate)}
.screen.desk{border-radius:14px}
.screen iframe{position:absolute;top:0;left:0;border:0;transform-origin:0 0;background:var(--bg)}
.phone-fig{max-width:320px}
.hint{color:var(--muted);font-size:var(--text-sm);margin:8px 0 0}
.research{margin-top:40px}
.research h2{font-size:var(--text-lg);margin:0 0 8px}
.research ul{margin:0;padding-left:20px;max-width:75ch}
.research li{margin-bottom:6px}
</style>
</head>
<body>
<div class="wrap">
<header>
<h1>Moving between a space's pages</h1>
<p>Prototypes for issue #85, built with the app's real stylesheet. Tap inside either frame to move between pages, or pick a page below. Sample recipes and cooks.</p>
</header>
<nav class="picker" id="picker" aria-label="Variants"></nav>
<section class="about" id="about"></section>
<div class="pages" id="pages" role="group" aria-label="Page"></div>
<div class="frames">
<figure class="phone-fig"><figcaption>iPhone, 390 px</figcaption><div class="screen" id="phone"><iframe title="Phone" width="390" height="844"></iframe></div></figure>
<figure><figcaption>Computer, 1280 px</figcaption><div class="screen desk" id="desk"><iframe title="Computer" width="1280" height="800"></iframe></div></figure>
</div>
<p class="hint">Each frame runs the page at its real width, scaled down to fit.</p>
<section class="research">
<h2>What the research says</h2>
<ul>
<li>Apple: “Use a tab bar to support navigation, not to provide actions.” Keep it visible as people move around; hide it only for a modal task. No minimum or maximum count, but fewer tabs are easier. <a href="https://developer.apple.com/design/human-interface-guidelines/tab-bars">Tab bars</a></li>
<li>Apple's iOS 26 tab bar floats over content, can shrink as you scroll, and may carry one separate button at its trailing end, which Apple uses for search. <a href="https://developer.apple.com/design/human-interface-guidelines/tab-bars">Tab bars</a></li>
<li>Material: a bottom bar is for 3 to 5 destinations; with fewer, use tabs. <a href="https://m1.material.io/components/bottom-navigation.html">Bottom navigation</a></li>
<li>NN/g: a top bar suits a few sections; a left rail suits many or a growing list. <a href="https://www.nngroup.com/articles/vertical-nav/">Vertical navigation</a></li>
<li>Apps converge on the avatar or profile page for switching accounts, because it's rare: Instagram, Google apps, Expo. <a href="https://github.com/expo/expo/pull/50643">Expo's account sheet</a></li>
<li>Safari in the browser, not saved to the home screen, puts its own toolbar at the bottom; developers report fixed bottom bars shifting a few pixels in iOS 26. Saved to the home screen, the app has the whole screen. <a href="https://developer.apple.com/forums/thread/799143">Apple forums</a></li>
<li>Paper Round, our reference app: top bar and a 4-tab bottom bar on a phone, a labelled rail on a computer.</li>
<li>Apple: a screen's one main action goes in the toolbar, at the trailing end, as in Calendar's +. <a href="https://developer.apple.com/design/human-interface-guidelines/toolbars">Toolbars</a></li>
<li>Apple: a short task opens as a sheet, with Cancel to leave it and one button to finish. <a href="https://developer.apple.com/design/human-interface-guidelines/sheets">Sheets</a></li>
</ul>
</section>
<section class="research">
<h2>What the reviewers said</h2>
<p>Two reviewers, three rounds of critique: one on iPhone design and the coming iPhone app, one on the web, accessibility and our style rules.</p>
<ul>
<li>Both ranked J last: a button that acts, in a bar meant for moving between places. Screen readers call it a fourth place, and the iPhone app can't build it without a workaround.</li>
<li>Round 1 fixes: logging a cook became a task with Cancel, back to where you were. From a recipe's page it fills in that recipe. The top bar fits from a 320 px phone to a computer.</li>
<li>Rounds 2 and 3: Cancel moved to the top bar so the keyboard can't hide it, then to its left end, where an iPhone sheet puts it.</li>
<li>End: both found only small points left. They split on M or N. The web reviewer picks M (Log a cook from every page); the iPhone reviewer picks N (calmer, and logging from the recipe's page is how it happens after dinner), and calls it close.</li>
</ul>
</section>
</div>
<script>
{
const V = ${data};
const LABELS = ${JSON.stringify(LABELS)};
const $ = (id) => document.getElementById(id);
const esc = (s) => s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
let cur = null, page = "recipes";

function pick() {
  const name = location.hash.slice(1);
  cur = V.find((v) => v.letter.toLowerCase() === name) || V[0];
  if (!cur.pages.includes(page)) page = "recipes";
  render();
}

function render() {
  let last = 0;
  $("picker").innerHTML = V.map((v) => {
    const lab = v.round !== last ? '<span class="round-label">Round ' + v.round + '</span>' : "";
    last = v.round;
    return lab + '<a class="r' + v.round + '" href="#' + v.letter.toLowerCase() + '"' + (v === cur ? ' aria-current="true"' : "") + '><b>' + v.letter + '</b>' + esc(v.title) + '</a>';
  }).join("");
  const pc = cur.good.map((g) => '<li>' + esc(g) + '</li>').concat(cur.bad.map((b) => '<li class="bad">' + esc(b) + '</li>')).join("");
  $("about").innerHTML = '<h2>' + cur.letter + ' · ' + esc(cur.title) + '</h2><p>' + esc(cur.line) + '</p>' + (pc ? '<ul class="pc">' + pc + '</ul>' : "");
  $("pages").innerHTML = cur.pages.map((p) => '<button type="button" data-p="' + p + '" aria-pressed="' + (p === page) + '">' + esc(LABELS[p] || p) + '</button>').join("");
  show();
}

function show() {
  for (const id of ["phone", "desk"]) $(id).querySelector("iframe").src = "pages/" + cur.id + "/" + page + ".html";
  for (const b of $("pages").querySelectorAll("button")) b.setAttribute("aria-pressed", b.dataset.p === page);
}

$("pages").addEventListener("click", (e) => {
  const b = e.target.closest("button");
  if (b) { page = b.dataset.p; show(); }
});

function fit() {
  for (const [id, w, h] of [["phone", 390, 844], ["desk", 1280, 800]]) {
    const box = $(id), s = box.clientWidth / w;
    box.style.height = Math.round(h * s) + "px";
    box.querySelector("iframe").style.transform = "scale(" + s + ")";
  }
}
const ro = new ResizeObserver(fit);
ro.observe($("phone"));
ro.observe($("desk"));
addEventListener("hashchange", pick);
pick();
}
</script>
</body>
</html>
`;
writeFileSync(join(dir, "index.html"), html);
console.log("wrote index.html with", variants.map((v) => v.letter).join(", "));
