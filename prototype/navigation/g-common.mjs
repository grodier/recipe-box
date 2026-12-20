// Round 3 for #85, shared by G, H and I. Throwaway.
// One Recipes tab shows every space, with a space filter; spaces and settings
// live on You. Phone: logo bar on top, a full-width tab bar (Recipes, Calendar,
// You) at the bottom. Computer: one full-width top bar. The variants differ only
// in where the blue Log a cook + sits on a phone.
import { page, recipesBody, calendarBody, SPACE, PERSON, ICONS, LOGO, avatar } from "./harness.mjs";

const css = `
/* Top bar: the logo and the app's name. */
.gbar { gap: var(--space-l); }
.gbar__brand { display:inline-flex; align-items:center; gap: var(--space-s); min-height: var(--tap); color: var(--text); font: 800 var(--text-md) var(--font-round); text-decoration:none; white-space:nowrap; letter-spacing: -0.01em; }
.gbar__brand .logo { width: 32px; height: 32px; flex:none; }
.gbar__links, .gbar__you { display:none; }
.gbar__log { display:none; box-sizing: border-box; gap: var(--space-s); margin-left: auto; padding: 0 var(--space-l); }
.gbar__log .icon { width: 20px; height: 20px; stroke-width: 2.6; }
.plus-top .gbar__log { display:inline-flex; }

/* Phone: the tab bar, full width, edged by the ink rim. */
.tabbar { position: fixed; left: 0; right: 0; bottom: 0; z-index: 20; display:grid; grid-template-columns: repeat(3, 1fr);
  padding: var(--space-xs) env(safe-area-inset-right) calc(var(--space-xs) + env(safe-area-inset-bottom)) env(safe-area-inset-left);
  background: var(--surface); border-top: var(--rim); }
.plus-bar .tabbar { grid-template-columns: repeat(3, 1fr) minmax(0, 0.9fr); }
.tabbar a { display:flex; flex-direction:column; align-items:center; gap: 2px; min-height: var(--tap); padding: var(--space-xs) 0 2px;
  color: var(--muted); font: 700 var(--text-xs) var(--font-round); text-decoration:none; }
.tabbar__pill { display:grid; place-items:center; width: 3.5rem; height: 2rem; border-radius: var(--radius-pill); border: var(--rim-width) solid transparent; }
.tabbar .avatar { width: 26px; height: 26px; font-size: 0.75rem; border-width: 1.5px; }
.tabbar a[aria-current="page"] { color: var(--success); font-weight: 800; }
.tabbar a[aria-current="page"] .tabbar__pill { background: var(--success-soft); border-color: var(--success); }
.tabbar a[aria-current="page"] .tabbar__pill--you { background: none; border-color: transparent; }
.tabbar a[aria-current="page"] .tabbar__pill--you .avatar { outline: var(--rim-width) solid var(--success); outline-offset: 2px; }
.page--app > main { padding-bottom: calc(5.5rem + env(safe-area-inset-bottom)); }

/* The blue +: the one blue button on every screen that has the tab bar. */
.plus { display:grid; place-items:center; flex:none; border: var(--rim); border-radius: 50%; background: var(--speckle), var(--accent); color: var(--accent-text); box-shadow: var(--shadow-button); }
.plus .icon { stroke-width: 2.6; }
.plus:active, a:active > .plus { transform: translate(var(--lift-button), var(--lift-button)); box-shadow: var(--shadow-pressed); }

/* G: the +, set apart in the bar's last slot. */
.tabbar a.tabbar__log { position: relative; color: var(--text); font-weight: 800; }
.tabbar__log::before { content:""; position:absolute; left: 0; top: var(--space-s); bottom: var(--space-s); border-left: var(--rim-width) dashed var(--line); }
.tabbar__log .plus { width: 40px; height: 40px; margin-top: -4px; }
.tabbar__log .plus .icon { width: 22px; height: 22px; }

/* H: the + floats above the bar's rim, at the right. */
.fab { position: fixed; z-index: 21; right: max(var(--space-l), env(safe-area-inset-right)); bottom: calc(4.5rem + var(--space-l) + env(safe-area-inset-bottom)); width: 56px; height: 56px; }
.fab .icon { width: 28px; height: 28px; }
.plus-float.page--app > main { padding-bottom: calc(10rem + env(safe-area-inset-bottom)); }

/* The space filter: chips that narrow the list, under the page head. */
.filter { display:flex; gap: var(--space-s); margin: calc(-1 * var(--space-s)) calc(-1 * var(--space-l)) var(--space-l); padding: var(--space-xs) var(--space-l) var(--space-xs); overflow-x: auto; list-style:none; scrollbar-width: none; }
.filter a { display:inline-flex; align-items:center; flex:none; min-height: var(--tap); padding: 0 var(--space-l); border: var(--rim); border-radius: var(--radius-pill); background: var(--surface);
  color: var(--text); font: 800 var(--text-sm) var(--font-round); text-decoration:none; white-space:nowrap; }
.filter a:hover { background: var(--accent-soft); }
.filter a[aria-current="true"] { background: var(--success); color: var(--tab-text); }

/* A recipe's byline names its space. */
.byline__space { font-weight: 700; }

/* You: you, your spaces, settings (as variant F). */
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
  .tabbar, .fab, .tabbar__log { display:none; }
  .page--app > main, .plus-float.page--app > main { padding-bottom: var(--space-3xl); }
  /* The places, Log a cook and you need more room than the column, so the bar spans the window. */
  .page--app > .topbar.gbar { width: auto; border-inline: 0; padding-block: 0; padding-inline: max(var(--space-2xl), calc((100% - 72rem) / 2)); gap: var(--space-xl); }
  .gbar__brand { font-size: var(--text-lg); min-height: 64px; }
  .gbar__brand .logo { width: 36px; height: 36px; }
  .gbar__links { display:flex; align-self: stretch; gap: var(--space-xs); }
  .gbar__links a { position: relative; display:inline-flex; align-items:center; gap: var(--space-s); padding: 0 var(--space-m); color: var(--text); font: 800 var(--text-base) var(--font-round); text-decoration:none; }
  .gbar__links a .icon { width: 20px; height: 20px; }
  .gbar__links a:hover { color: var(--link); }
  .gbar__links a[aria-current="page"] { color: var(--success); }
  .gbar__links a[aria-current="page"]::after { content:""; position:absolute; left: var(--space-s); right: var(--space-s); bottom: calc(-1 * var(--rim-width)); height: 4px; border-radius: 2px 2px 0 0; background: var(--success); }
  .gbar__log { display:inline-flex; }
  .gbar__you { display:inline-flex; margin-left: 0; }
  .no-nav .gbar__log { display:none; }
  .no-nav .gbar__you { margin-left: auto; }
  .filter { margin-inline: 0; padding-inline: 0; }
}
`;

const cur = (want, current) => (want === current ? ' aria-current="page"' : "");

const top = (current) => `
<header class="topbar gbar">
  <a class="gbar__brand" href="recipes.html">${LOGO}<span>Recipe box</span></a>
  <nav class="gbar__links" aria-label="Main">
    <a href="recipes.html"${cur("recipes", current)}>${ICONS.recipes}Recipes</a>
    <a href="calendar.html"${cur("calendar", current)}>${ICONS.calendar}Calendar</a>
  </nav>
  <a class="btn gbar__log" href="log-cook.html">${ICONS.plus}Log a cook</a>
  <a class="topbar__account gbar__you" href="you.html"${cur("you", current)}>${avatar()}<span class="topbar__name">${PERSON}</span></a>
</header>`;

const tabbar = (current, placement) => `
<nav class="tabbar" aria-label="Main">
  <a href="recipes.html"${cur("recipes", current)}><span class="tabbar__pill">${ICONS.recipes}</span>Recipes</a>
  <a href="calendar.html"${cur("calendar", current)}><span class="tabbar__pill">${ICONS.calendar}</span>Calendar</a>
  <a href="you.html"${cur("you", current)}><span class="tabbar__pill tabbar__pill--you">${avatar()}</span>You</a>
  ${placement === "bar" ? `<a class="tabbar__log" href="log-cook.html"><span class="plus">${ICONS.plus}</span>Log a cook</a>` : ""}
</nav>
${placement === "float" ? `<a class="plus fab" href="log-cook.html" aria-label="Log a cook">${ICONS.plus}</a>` : ""}`;

// The space filter. `base` is the page's name; Recipes has a page per space.
const filter = (base, current) => {
  const href = (key) => (base === "recipes" && key ? `recipes-${key}.html` : `${base}.html`);
  const chip = (label, key) => `<li><a href="${href(key)}"${key === current ? ' aria-current="true"' : ""}>${label}</a></li>`;
  return `<ul class="filter" aria-label="Show from">${chip("All", "")}${chip("Personal", "personal")}${chip(SPACE, "rodier")}</ul>`;
};

const addRecipe = `<a class="btn btn--secondary" href="#">Add recipe</a>`;

const recipeBody = `<p><a class="back" href="recipes.html">Recipes</a></p>
<h1>Chicken thighs with lemon</h1>
<p class="byline"><a href="#">bonappetit.com</a> · <span class="byline__space">${SPACE}</span> · added by George, 17 December</p>
<h2 class="section-label">Cooks</h2>
<div class="plate"><p>17 December · George · 5 ★</p><p>5 November · George · 4 ★</p></div>`;

const youBody = `<h1 class="visually-hidden">You</h1>
<div class="you"><span class="avatar avatar--large" aria-hidden="true">G</span><p class="you__name">${PERSON}</p></div>
<h2 class="section-label" id="spaces">Your spaces</h2>
<ul class="plate rows">
  <li><a href="recipes-personal.html">Personal<span class="rows__chev" aria-hidden="true">›</span></a></li>
  <li><a class="row--current" href="recipes-rodier.html">${SPACE} <span class="chip">default</span><span class="rows__tick" aria-hidden="true"></span><span class="visually-hidden">, your default space</span></a></li>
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

export function make(placement, tag) {
  const bodyClass = `page--app plus-${placement}`;
  const shell = (current, title, body) =>
    page({ title, tag: `${tag} · ${title}`, css, bodyClass, top: top(current), body, after: tabbar(current, placement) });
  return {
    recipes: shell("recipes", "Recipes", recipesBody({ button: addRecipe, extra: filter("recipes", ""), labels: true })),
    "recipes-rodier": shell("recipes", "Recipes", recipesBody({ button: addRecipe, extra: filter("recipes", "rodier"), space: SPACE })),
    "recipes-personal": shell("recipes", "Recipes", recipesBody({ button: addRecipe, extra: filter("recipes", "personal"), space: "Personal" })),
    calendar: shell("calendar", "Calendar", calendarBody({ button: "", extra: filter("calendar", "") })),
    recipe: shell("recipes", "Chicken thighs with lemon", recipeBody),
    you: shell("you", "You", youBody),
    "log-cook": page({ title: "Log a cook", tag: `${tag} · log a cook`, css, bodyClass: "page--app no-nav", top: top(""), body: logCookBody }),
  };
}
