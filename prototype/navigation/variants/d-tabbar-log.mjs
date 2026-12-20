// Variant D: a tab bar of places, with Log a cook beside it, not in it.
// Phone: logo bar on top; a floating tab pill and a round blue + at the bottom.
// Computer: one full-width top bar with the logo, the places, Log a cook and you.
// The space is a quiet kicker above the page title.
import { page, recipesBody, calendarBody, recipeBody, allRecipesBody, SPACE, PERSON, ICONS, LOGO, avatar } from "../harness.mjs";

export const id = "d-tabbar-log";
export const name = "Tab bar, with Log a cook beside it";

const css = `
/* Top bar: logo and wordmark, you on the right. */
.dbar { gap: var(--space-l); }
.dbar__brand { display:inline-flex; align-items:center; gap: var(--space-s); min-height: var(--tap); color: var(--text); font: 800 var(--text-md) var(--font-round); text-decoration:none; white-space:nowrap; }
.dbar__brand .logo { width: 32px; height: 32px; }
.dbar__links, .dbar__log { display:none; }

/* The space, above the page title. */
.kicker { position: relative; margin: calc(-1 * var(--space-s)) 0 calc(-1 * var(--space-s)); }
.kicker summary, .kicker__plain { display:inline-flex; align-items:center; gap: var(--space-s); min-height: var(--tap); padding: 0 var(--space-s); margin-left: calc(-1 * var(--space-s));
  border-radius: var(--radius-pill); color: var(--muted); font: 800 var(--text-sm) var(--font-round); list-style:none; cursor:pointer; }
.kicker summary::-webkit-details-marker { display:none; }
.kicker summary::after { content:""; width: 10px; height: 7px; background: var(--chevron) center / contain no-repeat; opacity: .75; }
.kicker summary:hover { background: var(--accent-soft); color: var(--text); }
.kicker__plain { cursor: default; }
.kicker__menu { position:absolute; z-index: 15; top: calc(100% - var(--space-xs)); left: calc(-1 * var(--space-s)); min-width: 15rem; margin:0; padding: var(--space-xs) 0; list-style:none;
  background: var(--surface); border: var(--rim); border-radius: var(--radius-small); box-shadow: var(--shadow-plate); }
.kicker__menu a { display:flex; align-items:center; justify-content:space-between; gap: var(--space-m); min-height: var(--tap); padding: 0 var(--space-l); color: var(--text); font-weight: 600; text-decoration:none; }
.kicker__menu a:hover { background: var(--accent-soft); }
.kicker__menu [aria-current="true"] { font-weight: 800; }
.kicker__menu [aria-current="true"]::after { content:""; width: 22px; height: 22px; border-radius: 50%; background: var(--tick) center / 12px no-repeat, var(--success); }
.kicker__menu hr { margin: var(--space-xs) 0; border: 0; border-top: 2px dashed var(--line); }
.kicker__menu .kicker__new { justify-content:flex-start; color: var(--link); }
.kicker__new .icon { width: 18px; height: 18px; }

/* Bottom: a floating pill of places, and the + apart from it. */
.dnav { position: fixed; z-index: 20; left: 0; right: 0; bottom: 0; display:flex; align-items:center; gap: var(--space-m);
  padding: 0 max(var(--space-l), env(safe-area-inset-right)) calc(var(--space-m) + env(safe-area-inset-bottom)) max(var(--space-l), env(safe-area-inset-left)); pointer-events:none; }
.dnav > * { pointer-events:auto; }
.dtabs { flex: 1; display:grid; grid-template-columns: repeat(3, 1fr); padding: var(--space-xs); background: var(--surface); border: var(--rim); border-radius: var(--radius-plate); box-shadow: var(--shadow-plate); }
.dtabs a { display:flex; flex-direction:column; align-items:center; gap: 2px; min-height: 52px; justify-content:center; color: var(--muted); font: 800 var(--text-xs) var(--font-round); text-decoration:none; }
.dtabs__icon { display:grid; place-items:center; width: 3.25rem; height: 1.875rem; border-radius: var(--radius-pill); }
.dtabs a[aria-current="page"] { color: var(--success); }
.dtabs a[aria-current="page"] .dtabs__icon { background: var(--success-soft); }
.dplus { flex:none; display:grid; place-items:center; width: 56px; height: 56px; border: var(--rim); border-radius: 50%; background: var(--speckle), var(--accent); color: var(--accent-text); box-shadow: var(--shadow-button); }
.dplus .icon { width: 28px; height: 28px; stroke-width: 2.6; }
.dplus:active { transform: translate(var(--lift-button), var(--lift-button)); box-shadow: var(--shadow-pressed); }
.has-dnav main { padding-bottom: calc(8rem + env(safe-area-inset-bottom)); }

.logform { display:grid; gap: var(--space-xl); padding: var(--space-xl); }

@media (min-width: 48rem) {
  .dnav { display:none; }
  .has-dnav main { padding-bottom: var(--space-3xl); }
  /* The places and Log a cook need more room than the column, so the bar spans the window. */
  .page--app > .topbar.dbar { width: auto; border-inline: 0; padding-block: 0; padding-inline: max(var(--space-2xl), calc((100% - 72rem) / 2)); gap: var(--space-xl); }
  .dbar__brand { font-size: var(--text-lg); min-height: 64px; }
  .dbar__brand .logo { width: 36px; height: 36px; }
  .dbar__links { display:flex; align-self: stretch; gap: var(--space-xs); }
  .dbar__links a { position: relative; display:inline-flex; align-items:center; gap: var(--space-s); padding: 0 var(--space-m); color: var(--text); font: 800 var(--text-base) var(--font-round); text-decoration:none; }
  .dbar__links a .icon { width: 20px; height: 20px; }
  .dbar__links a:hover { color: var(--link); }
  .dbar__links a[aria-current="page"] { color: var(--success); }
  .dbar__links a[aria-current="page"]::after { content:""; position:absolute; left: var(--space-s); right: var(--space-s); bottom: calc(-1 * var(--rim-width)); height: 4px; border-radius: 2px 2px 0 0; background: var(--success); }
  .dbar__log { display:inline-flex; gap: var(--space-s); margin-left: auto; padding: 0 var(--space-l); }
  .dbar__log .icon { width: 20px; height: 20px; stroke-width: 2.6; }
  .dbar .topbar__account { margin-left: 0; }
  .no-dnav .dbar__log { display:none; }
  .no-dnav .dbar .topbar__account { margin-left: auto; }
}
`;

const cur = (want, current) => (want === current ? ' aria-current="page"' : "");

const top = (current) => `
<header class="topbar dbar">
  <a class="dbar__brand" href="recipes.html">${LOGO}<span>Recipe box</span></a>
  <nav class="dbar__links" aria-label="Main">
    <a href="recipes.html"${cur("recipes", current)}>${ICONS.recipes}Recipes</a>
    <a href="calendar.html"${cur("calendar", current)}>${ICONS.calendar}Calendar</a>
    <a href="all-recipes.html"${cur("all", current)}>${ICONS.all}All recipes</a>
  </nav>
  <a class="btn dbar__log" href="log-cook.html">${ICONS.plus}Log a cook</a>
  <a class="topbar__account" href="#">${avatar()}<span class="topbar__name">${PERSON}</span><span class="visually-hidden">, Settings</span></a>
</header>`;

const bottom = (current) => `
<div class="dnav">
  <nav class="dtabs" aria-label="Main">
    <a href="recipes.html"${cur("recipes", current)}><span class="dtabs__icon">${ICONS.recipes}</span>Recipes</a>
    <a href="calendar.html"${cur("calendar", current)}><span class="dtabs__icon">${ICONS.calendar}</span>Calendar</a>
    <a href="all-recipes.html"${cur("all", current)}><span class="dtabs__icon">${ICONS.all}</span>All recipes</a>
  </nav>
  <a class="dplus" href="log-cook.html" aria-label="Log a cook">${ICONS.plus}</a>
</div>`;

const kicker = (open = false) => `
<details class="kicker"${open ? " open" : ""}>
  <summary>${SPACE}</summary>
  <ul class="kicker__menu">
    <li><a href="#">Personal</a></li>
    <li><a href="recipes.html" aria-current="true">${SPACE}</a></li>
    <li><hr /></li>
    <li><a class="kicker__new" href="#">${ICONS.plus}New shared space</a></li>
  </ul>
</details>`;

const everySpace = `<p class="kicker"><span class="kicker__plain">Every space</span></p>`;

const addRecipe = `<a class="btn btn--secondary" href="#">Add recipe</a>`;

const logCookBody = `<p><a class="back" href="recipes.html">Recipes</a></p>
<h1>Log a cook</h1>
<form class="plate logform" novalidate>
  <div class="field"><label for="recipe">Recipe</label><input id="recipe" type="text" placeholder="Pick one or paste a link" /></div>
  <div class="field"><label for="date">Date</label><input id="date" type="text" value="20 December 2026" /></div>
  <p class="actions"><button class="btn" type="submit">Save</button></p>
</form>`;

const withNav = (current, title, body) =>
  page({ title, tag: `D · ${title}`, css, bodyClass: "page--app has-dnav", top: top(current), body, after: bottom(current) });

export const pages = {
  recipes: withNav("recipes", "Recipes", recipesBody({ button: addRecipe, before: kicker() })),
  calendar: withNav("calendar", "Calendar", calendarBody({ button: "", before: kicker() })),
  recipe: withNav("recipes", "Chicken thighs with lemon", recipeBody()),
  "all-recipes": withNav("all", "All recipes", allRecipesBody({ before: everySpace })),
  "switcher-open": withNav("recipes", "Recipes", recipesBody({ button: addRecipe, before: kicker(true) })),
  "log-cook": page({ title: "Log a cook", tag: "D · log a cook", css, bodyClass: "page--app no-dnav", top: top(""), body: logCookBody }),
};
