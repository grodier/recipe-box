// Round 4 for #85, shared by J, K and L. Throwaway.
// Tabs: Recipes (every space), Calendar, Discover (food sites' feeds). Your
// avatar stays at the top right and opens your page, with spaces and settings.
// Phone: top bar plus a full-width tab bar. Computer: one full-width top bar.
// The variants differ only in where Log a cook lives.
import { page, recipesBody, calendarBody, SPACE, PERSON, ICONS, LOGO, avatar } from "./harness.mjs";

const svg = (body) =>
  `<svg class="icon" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${body}</svg>`;
const DISCOVER = svg(`<circle cx="12" cy="12" r="9"/><path d="M15.5 8.5l-2 5-5 2 2-5z"/>`);

const css = `
/* Top bar: the logo and the app's name, then your avatar. */
.rbar { gap: var(--space-s); }
.rbar__brand { display:inline-flex; align-items:center; gap: var(--space-s); min-height: var(--tap); color: var(--text); font: 800 var(--text-md) var(--font-round); text-decoration:none; white-space:nowrap; letter-spacing: -0.01em; }
.rbar__brand .logo { width: 32px; height: 32px; flex:none; }
.rbar__links { display:none; }
.rbar__log { display:none; box-sizing: border-box; gap: var(--space-xs); min-height: 2.5rem; padding: 0 var(--space-m) 0 var(--space-s); }
.rbar__log .icon { width: 20px; height: 20px; stroke-width: 2.6; }
.log-top .rbar__log { display:inline-flex; margin-left: auto; }
.log-top .rbar .topbar__account { margin-left: var(--space-xs); }
/* The tap area of the slimmer button still reaches 44px. */
.rbar__log { position: relative; }
.rbar__log::after { content:""; position:absolute; inset: -3px 0; }

/* Phone: the tab bar, full width, edged by the ink rim. */
.tabbar { position: fixed; left: 0; right: 0; bottom: 0; z-index: 20; display:grid; grid-template-columns: repeat(3, 1fr);
  padding: var(--space-xs) env(safe-area-inset-right) calc(var(--space-xs) + env(safe-area-inset-bottom)) env(safe-area-inset-left);
  background: var(--surface); border-top: var(--rim); }
.log-bar .tabbar { grid-template-columns: repeat(3, 1fr) minmax(0, 0.95fr); }
.tabbar a { display:flex; flex-direction:column; align-items:center; gap: 2px; min-height: var(--tap); padding: var(--space-xs) 0 2px;
  color: var(--muted); font: 700 var(--text-xs) var(--font-round); text-decoration:none; }
.tabbar__pill { display:grid; place-items:center; width: 3.5rem; height: 2rem; border-radius: var(--radius-pill); border: var(--rim-width) solid transparent; }
.tabbar a[aria-current="page"] { color: var(--success); font-weight: 800; }
.tabbar a[aria-current="page"] .tabbar__pill { background: var(--success-soft); border-color: var(--success); }
.page--app > main { padding-bottom: calc(5.5rem + env(safe-area-inset-bottom)); }

/* The blue +, the one blue button on screens with the tab bar (J). */
.plus { display:grid; place-items:center; flex:none; border: var(--rim); border-radius: 50%; background: var(--speckle), var(--accent); color: var(--accent-text); box-shadow: var(--shadow-button); }
.plus .icon { stroke-width: 2.6; }
a:active > .plus { transform: translate(var(--lift-button), var(--lift-button)); box-shadow: var(--shadow-pressed); }
.tabbar a.tabbar__log { position: relative; color: var(--text); font-weight: 800; }
.tabbar__log::before { content:""; position:absolute; left: 0; top: var(--space-s); bottom: var(--space-s); border-left: var(--rim-width) dashed var(--line); }
.tabbar__log .plus { width: 40px; height: 40px; margin-top: -4px; }
.tabbar__log .plus .icon { width: 22px; height: 22px; }

/* A recipe's byline names its space; L logs this recipe from its page. */
.byline__space { font-weight: 700; }
.recipe-actions { margin: 0 0 var(--space-xl); }

/* Discover: new articles from the food sites the app follows. */
.feed > li { display:grid; grid-template-columns: 3.25rem minmax(0, 1fr) auto; align-items:center; gap: var(--space-m); padding: var(--space-m); }
.feed__link { display:grid; gap: 0.125rem; color: inherit; text-decoration:none; }
.feed__link:hover .feed__title { text-decoration: underline; text-decoration-thickness: 2px; }
.feed__title { font: 800 var(--text-base) / 1.25 var(--font-round); overflow-wrap: break-word; }
.feed__source { color: var(--muted); font-size: var(--text-sm); }
.feed .btn { min-height: 2.25rem; padding: 0 var(--space-m); font-size: var(--text-sm); position: relative; }
.feed .btn::after { content:""; position:absolute; inset: -4px -2px; }

/* Your page: you, your spaces, settings. */
.you { display:flex; align-items:center; gap: var(--space-l); margin: 0 0 var(--space-2xl); }
.you__name { margin:0; font: 800 var(--text-xl) var(--font-round); }
.rows { list-style:none; margin:0; padding: 0; }
.plate.rows { padding: calc(var(--space-s) + var(--overlap)) var(--space-l) var(--space-s); margin-bottom: var(--space-2xl); }
.rows > li + li { border-top: var(--rim-width) dashed var(--line); }
.rows a { display:flex; align-items:center; gap: var(--space-m); min-height: 3rem; color: var(--text); font: 700 var(--text-base) var(--font-round); text-decoration:none; }
.rows a:hover { color: var(--link); }
.rows .row--current { font-weight: 800; }
.rows .chip { min-height: 1.5rem; font-size: var(--text-xs); font-family: var(--font-round); font-weight: 800; }
.rows__tick { display:grid; place-items:center; flex:none; width: 1.5rem; height: 1.5rem; margin-left: auto; border-radius: 50%; background: var(--tick) center / 0.75rem no-repeat, var(--success); }
.rows__new { color: var(--link) !important; }
.rows__new .icon { width: 20px; height: 20px; }
.rows__chev { margin-left: auto; color: var(--muted); font-size: var(--text-lg); line-height: 1; }

.logform { display:grid; gap: var(--space-xl); padding: var(--space-xl); }
.logform .hint { display:block; margin-top: var(--space-xs); }

@media (min-width: 48rem) {
  .tabbar { display:none; }
  .page--app > main { padding-bottom: var(--space-3xl); }
  /* Three places, Log a cook and you need more room than the column, so the bar spans the window. */
  .page--app > .topbar.rbar { width: auto; border-inline: 0; padding-block: 0; padding-inline: max(var(--space-2xl), calc((100% - 72rem) / 2)); gap: var(--space-xl); }
  .rbar__brand { font-size: var(--text-lg); min-height: 64px; }
  .rbar__brand .logo { width: 36px; height: 36px; }
  .rbar__links { display:flex; align-self: stretch; gap: var(--space-xs); }
  .rbar__links a { position: relative; display:inline-flex; align-items:center; gap: var(--space-s); padding: 0 var(--space-m); color: var(--text); font: 800 var(--text-base) var(--font-round); text-decoration:none; }
  .rbar__links a .icon { width: 20px; height: 20px; }
  .rbar__links a:hover { color: var(--link); }
  .rbar__links a[aria-current="page"] { color: var(--success); }
  .rbar__links a[aria-current="page"]::after { content:""; position:absolute; left: var(--space-s); right: var(--space-s); bottom: calc(-1 * var(--rim-width)); height: 4px; border-radius: 2px 2px 0 0; background: var(--success); }
  .log-bar .rbar__log, .log-top .rbar__log { display:inline-flex; margin-left: auto; min-height: var(--tap); padding: 0 var(--space-xl) 0 var(--space-l); }
  .log-bar .rbar .topbar__account, .log-top .rbar .topbar__account { margin-left: 0; }
  .no-nav .rbar__log { display:none; }
  .no-nav .rbar .topbar__account { margin-left: auto; }
}
`;

const cur = (want, current) => (want === current ? ' aria-current="page"' : "");

const top = (current) => `
<header class="topbar rbar">
  <a class="rbar__brand" href="recipes.html">${LOGO}<span>Recipe box</span></a>
  <nav class="rbar__links" aria-label="Main">
    <a href="recipes.html"${cur("recipes", current)}>${ICONS.recipes}Recipes</a>
    <a href="calendar.html"${cur("calendar", current)}>${ICONS.calendar}Calendar</a>
    <a href="discover.html"${cur("discover", current)}>${DISCOVER}Discover</a>
  </nav>
  <a class="btn rbar__log" href="log-cook.html">${ICONS.plus}Log a cook</a>
  <a class="topbar__account" href="you.html"${cur("you", current)}>${avatar()}<span class="topbar__name">${PERSON}</span><span class="visually-hidden">, Settings</span></a>
</header>`;

const tabbar = (current, placement) => `
<nav class="tabbar" aria-label="Main">
  <a href="recipes.html"${cur("recipes", current)}><span class="tabbar__pill">${ICONS.recipes}</span>Recipes</a>
  <a href="calendar.html"${cur("calendar", current)}><span class="tabbar__pill">${ICONS.calendar}</span>Calendar</a>
  <a href="discover.html"${cur("discover", current)}><span class="tabbar__pill">${DISCOVER}</span>Discover</a>
  ${placement === "bar" ? `<a class="tabbar__log" href="log-cook.html"><span class="plus">${ICONS.plus}</span>Log a cook</a>` : ""}
</nav>`;

const recipeBody = (placement) => `<p><a class="back" href="recipes.html">Recipes</a></p>
<h1>Chicken thighs with lemon</h1>
<p class="byline"><a href="#">bonappetit.com</a> · <span class="byline__space">${SPACE}</span> · added by George, 17 December</p>
${placement === "page" ? `<p class="recipe-actions"><a class="btn" href="log-cook.html">Log a cook</a></p>` : ""}
<h2 class="section-label">Cooks</h2>
<div class="plate"><p>17 December · George · 5 ★</p><p>5 November · George · 4 ★</p></div>`;

const articles = [
  ["The best way to roast a chicken, tested 40 ways", "Serious Eats", "2 hours ago"],
  ["Crispy rice salad with lime and herbs", "Smitten Kitchen", "5 hours ago"],
  ["Our 20 most-saved weeknight pastas", "Bon Appétit", "yesterday"],
  ["One-pot coconut lentil curry for $8", "Budget Bytes", "yesterday"],
  ["How to keep herbs fresh for two weeks", "The Kitchn", "2 days ago"],
];

const discoverBody = `<div class="page-head"><h1>Discover</h1></div>
<p class="hint">New from the food sites we follow.</p>
<ul class="list plate feed">${articles
  .map(
    ([t, s, a]) => `
<li><span class="photo photo--thumb photo--none" aria-hidden="true"></span>
<a class="feed__link" href="#"><span class="feed__title">${t}</span><span class="feed__source">${s} · ${a}</span></a>
<button class="btn btn--secondary" type="button">Save<span class="visually-hidden">: ${t}</span></button></li>`,
  )
  .join("")}</ul>`;

const youBody = `<h1 class="visually-hidden">You</h1>
<div class="you"><span class="avatar avatar--large" aria-hidden="true">G</span><p class="you__name">${PERSON}</p></div>
<h2 class="section-label" id="spaces">Your spaces</h2>
<ul class="plate rows">
  <li><a href="#">Personal<span class="rows__chev" aria-hidden="true">›</span></a></li>
  <li><a class="row--current" href="#">${SPACE} <span class="chip">default</span><span class="rows__tick" aria-hidden="true"></span><span class="visually-hidden">, your default space</span></a></li>
  <li><a class="rows__new" href="#">${ICONS.plus}New shared space</a></li>
</ul>
<h2 class="section-label">Settings</h2>
<ul class="plate rows">
  <li><a href="#">Change password<span class="rows__chev" aria-hidden="true">›</span></a></li>
  <li><a href="#">Download everything<span class="rows__chev" aria-hidden="true">›</span></a></li>
</ul>
<form action="#"><button class="btn btn--secondary" type="button">Log out</button></form>`;

const logCookBody = `<p><a class="back" href="recipes.html">Recipes</a></p>
<h1>Log a cook</h1>
<form class="plate logform" novalidate>
  <div class="field"><label for="recipe">Recipe</label><input id="recipe" type="text" placeholder="Pick one or paste a link" /></div>
  <div class="field"><label for="date">Date</label><input id="date" type="text" value="20 December 2026" /></div>
  <div class="field"><label for="space">Space</label><select id="space" aria-describedby="space-hint"><option>${SPACE}</option><option>Personal</option></select><span class="hint" id="space-hint">Your default space</span></div>
  <p class="actions"><button class="btn" type="submit">Save</button></p>
</form>`;

// placement: "bar" (J, + ends the tab bar), "top" (K, + in the top bar),
// "page" (L, each page keeps its own blue button).
export function make(placement, tag) {
  const bodyClass = `page--app log-${placement}`;
  const shell = (current, title, body) =>
    page({ title, tag: `${tag} · ${title}`, css, bodyClass, top: top(current), body, after: tabbar(current, placement) });
  const own = placement === "page";
  const addRecipe = own ? `<a class="btn" href="#">Add recipe</a>` : `<a class="btn btn--secondary" href="#">Add recipe</a>`;
  return {
    recipes: shell("recipes", "Recipes", recipesBody({ button: addRecipe, labels: true })),
    calendar: shell("calendar", "Calendar", calendarBody({ button: own ? `<a class="btn" href="log-cook.html">Log a cook</a>` : "" })),
    discover: shell("discover", "Discover", discoverBody),
    recipe: shell("recipes", "Chicken thighs with lemon", recipeBody(placement)),
    you: shell("you", "You", youBody),
    "log-cook": page({ title: "Log a cook", tag: `${tag} · log a cook`, css, bodyClass: "page--app no-nav", top: top(""), body: logCookBody }),
  };
}
