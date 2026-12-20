// Variant F: a four-tab bar on a phone (Recipes, Calendar, All recipes, You),
// a rail on a computer. Spaces live on your page, as account switching does in
// Instagram and Google apps; each page names its space in a small kicker.
import { page, recipesBody, calendarBody, recipeBody, allRecipesBody, SPACE, PERSON, ICONS, LOGO, avatar } from "../harness.mjs";

export const id = "f-tabbar-you";
export const name = "F · Tab bar with You";

const css = `
/* Phone: the top bar holds only the logo and the app's name. */
.topbar__brand { display:inline-flex; align-items:center; gap: var(--space-s); min-height: var(--tap); padding-right: var(--space-s);
  color: var(--text); font: 800 var(--text-md) var(--font-round); letter-spacing: -0.01em; text-decoration:none; }
.topbar__brand .logo { width: 32px; height: 32px; flex:none; }

/* The space, named small above the page title. */
.kicker { display:inline-flex; align-items:center; gap: var(--space-xs); min-height: var(--tap); margin: calc(-1 * var(--space-m)) 0 calc(-1 * var(--space-xs));
  color: var(--muted); font: 800 var(--text-sm) var(--font-round); text-decoration:none; }
a.kicker:hover { color: var(--text); text-decoration: underline; }
.kicker__more { font-size: var(--text-md); line-height: 1; }

/* Phone: the tab bar. */
.tabbar { position: fixed; left: 0; right: 0; bottom: 0; z-index: 20; display:grid; grid-template-columns: repeat(4, 1fr);
  padding: var(--space-xs) env(safe-area-inset-right) calc(var(--space-xs) + env(safe-area-inset-bottom)) env(safe-area-inset-left);
  background: var(--surface); border-top: var(--rim); }
.tabbar a { display:flex; flex-direction:column; align-items:center; gap: 2px; min-height: var(--tap); padding: var(--space-xs) 0 2px;
  color: var(--muted); font: 700 var(--text-xs) var(--font-round); text-decoration:none; }
.tabbar__pill { display:grid; place-items:center; width: 3.5rem; height: 2rem; border-radius: var(--radius-pill); border: var(--rim-width) solid transparent; }
.tabbar .avatar { width: 26px; height: 26px; font-size: 0.75rem; border-width: 1.5px; }
.tabbar a[aria-current="page"] { color: var(--success); font-weight: 800; }
.tabbar a[aria-current="page"] .tabbar__pill { background: var(--success-soft); border-color: var(--success); }
.tabbar a[aria-current="page"] .tabbar__pill--you { background: none; border-color: transparent; }
.tabbar a[aria-current="page"] .tabbar__pill--you .avatar { outline: var(--rim-width) solid var(--success); outline-offset: 2px; }
.page--app > main { padding-bottom: calc(5.5rem + env(safe-area-inset-bottom)); }
.rail { display:none; }

/* Your page: you, your spaces, settings. */
.you { display:flex; align-items:center; gap: var(--space-l); margin: 0 0 var(--space-2xl); }
.you__name { margin:0; font: 800 var(--text-xl) var(--font-round); }
.rows { list-style:none; margin:0; padding: 0; }
.plate.rows { padding: calc(var(--space-s) + var(--overlap)) var(--space-l) var(--space-s); margin-bottom: var(--space-2xl); }
.rows > li + li { border-top: var(--rim-width) dashed var(--line); }
.rows a, .rows .row { display:flex; align-items:center; gap: var(--space-m); min-height: 3rem; color: var(--text); font: 700 var(--text-base) var(--font-round); text-decoration:none; }
.rows a:hover { color: var(--link); }
.rows .row--current { font-weight: 800; }
.rows .chip { min-height: 1.5rem; font-size: var(--text-xs); font-family: var(--font-round); font-weight: 800; }
.rows__tick { display:grid; place-items:center; flex:none; width: 1.5rem; height: 1.5rem; margin-left: auto; border-radius: 50%;
  background: var(--tick) center / 0.75rem no-repeat, var(--success); }
.rows__new { color: var(--link) !important; }
.rows__new .icon { width: 20px; height: 20px; }
.rows__chev { margin-left: auto; color: var(--muted); font-size: var(--text-lg); line-height: 1; }

/* Computer: a rail on the wall left of the column. The rail and column are
   centred together, so the wall shows evenly on both sides. */
@media (min-width: 64rem) {
  .page--app { --rail: 14rem; --shift: calc(var(--rail) / 2);
    background: linear-gradient(90deg,
      var(--wall) calc(50% + var(--shift) - var(--column) / 2 - var(--rim-width)),
      var(--border) 0 calc(50% + var(--shift) - var(--column) / 2),
      var(--bg) 0 calc(50% + var(--shift) + var(--column) / 2),
      var(--border) 0 calc(50% + var(--shift) + var(--column) / 2 + var(--rim-width)),
      var(--wall) 0); }
  .page--app > .topbar, .tabbar { display:none; }
  .page--app > main { position: relative; left: var(--shift); padding-bottom: var(--space-3xl); }
  .rail { position: fixed; top: 0; bottom: 0; z-index: 20; display:flex; flex-direction:column; gap: var(--space-xs);
    box-sizing: border-box; width: var(--rail); left: calc(50% - var(--shift) - var(--column) / 2 - var(--rim-width));
    padding: var(--space-xl) var(--space-l) var(--space-xl) 0; }
  .rail__brand { display:flex; align-items:center; gap: var(--space-s); min-height: var(--tap); margin-bottom: var(--space-xl); padding: 0 var(--space-s);
    color: var(--text); font: 800 var(--text-lg) var(--font-round); text-decoration:none; letter-spacing: -0.01em; }
  .rail__links { list-style:none; margin:0; padding:0; display:grid; gap: var(--space-xs); }
  .rail__links a, .rail__you { display:flex; align-items:center; gap: var(--space-m); min-height: var(--tap); padding: 0 var(--space-m);
    border-left: 3px solid transparent; border-radius: 0 var(--radius-small) var(--radius-small) 0;
    color: var(--text); font: 700 var(--text-base) var(--font-round); text-decoration:none; }
  .rail__links a:hover, .rail__you:hover { background: var(--bg); }
  .rail__links a[aria-current="page"], .rail__you[aria-current="page"] { border-left-color: var(--success); color: var(--success); font-weight: 800; }
  .rail__you { margin-top: auto; padding-left: var(--space-s); }
  .rail__you .avatar { width: 2.25rem; height: 2.25rem; }
  .rail__you[aria-current="page"] .avatar { outline: var(--rim-width) solid var(--success); outline-offset: 2px; }
}
`;

const cur = (section, s) => (section === s ? ' aria-current="page"' : "");

const top = `<header class="topbar">
  <a class="topbar__brand" href="recipes.html">${LOGO}<span>Recipe box</span></a>
</header>`;

const tabbar = (section) => `<nav class="tabbar" aria-label="Main">
  <a href="recipes.html"${cur(section, "recipes")}><span class="tabbar__pill">${ICONS.recipes}</span>Recipes</a>
  <a href="calendar.html"${cur(section, "calendar")}><span class="tabbar__pill">${ICONS.calendar}</span>Calendar</a>
  <a href="all-recipes.html"${cur(section, "all")}><span class="tabbar__pill">${ICONS.all}</span>All recipes</a>
  <a href="you.html"${cur(section, "you")}><span class="tabbar__pill tabbar__pill--you">${avatar()}</span>You</a>
</nav>`;

const rail = (section) => `<header class="rail">
  <a class="rail__brand" href="recipes.html">${LOGO}<span>Recipe box</span></a>
  <nav aria-label="Main"><ul class="rail__links">
    <li><a href="recipes.html"${cur(section, "recipes")}>${ICONS.recipes}<span>Recipes</span></a></li>
    <li><a href="calendar.html"${cur(section, "calendar")}>${ICONS.calendar}<span>Calendar</span></a></li>
    <li><a href="all-recipes.html"${cur(section, "all")}>${ICONS.all}<span>All recipes</span></a></li>
  </ul></nav>
  <a class="rail__you" href="you.html"${cur(section, "you")}>${avatar()}<span>${PERSON}</span></a>
</header>`;

const kicker = `<a class="kicker" href="you.html#spaces">${SPACE}<span class="kicker__more" aria-hidden="true">›</span><span class="visually-hidden">, your spaces</span></a>`;
const everySpace = `<p class="kicker">Every space</p>`;

const youBody = () => `<h1 class="visually-hidden">You</h1>
<div class="you"><span class="avatar avatar--large" aria-hidden="true">G</span><p class="you__name">${PERSON}</p></div>
<h2 class="section-label" id="spaces">Your spaces</h2>
<ul class="plate rows">
  <li><a href="recipes.html">Personal<span class="rows__chev" aria-hidden="true">›</span></a></li>
  <li><a class="row--current" href="recipes.html" aria-current="true">${SPACE} <span class="chip">default</span><span class="rows__tick" aria-hidden="true"></span><span class="visually-hidden">, open now</span></a></li>
  <li><a class="rows__new" href="#">${ICONS.plus}New shared space</a></li>
</ul>
<h2 class="section-label">Settings</h2>
<ul class="plate rows">
  <li><a href="#">Change password<span class="rows__chev" aria-hidden="true">›</span></a></li>
  <li><a href="#">Download everything<span class="rows__chev" aria-hidden="true">›</span></a></li>
</ul>
<form action="#"><button class="btn btn--secondary" type="button">Log out</button></form>`;

const shell = (title, section, body) =>
  page({ title, tag: name, css, top: top + rail(section), body, after: tabbar(section) });

export const pages = {
  recipes: shell("Recipes", "recipes", recipesBody({ before: kicker })),
  calendar: shell("Calendar", "calendar", calendarBody({ before: kicker })),
  recipe: shell("Chicken thighs with lemon", "recipes", recipeBody()),
  "all-recipes": shell("All recipes", "all", allRecipesBody({ before: everySpace })),
  you: shell("You", "you", youBody()),
};
