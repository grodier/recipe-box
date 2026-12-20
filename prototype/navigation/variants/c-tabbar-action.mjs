// Variant C: a bottom tab bar with Log a cook in the middle, on phone.
// On a computer, one top bar holds the logo, switcher, links, Log a cook and you.
import { page, recipesBody, calendarBody, recipeBody, SPACE, PERSON, ICONS, LOGO, avatar } from "../harness.mjs";

export const id = "c-tabbar-action";
export const name = "Tab bar with Log a cook";

const css = `
/* Top bar: switcher and you on a phone; everything on a computer. */
.cbar__brand, .cbar__links, .cbar__log { display: none; }
.cbar__switch { display:inline-flex; align-items:center; gap: var(--space-s); min-height: var(--tap); padding: 0 var(--space-s); margin-left: calc(-1 * var(--space-xs));
  border-radius: var(--radius-pill); color: var(--text); font: 800 var(--text-md) var(--font-round); text-decoration:none; white-space:nowrap; overflow:hidden; text-overflow:ellipsis; min-width:0; }
.cbar__switch::after { content:""; flex:none; width: 12px; height: 8px; background: var(--chevron) center / contain no-repeat; }
.cbar__switch:hover { background: var(--accent-soft); }

/* Bottom bar */
.tabbar { position: fixed; left: 0; right: 0; bottom: 0; z-index: 20; display: grid; grid-template-columns: 1fr auto 1fr; align-items: end;
  padding: var(--space-xs) max(var(--space-l), env(safe-area-inset-right)) calc(var(--space-s) + env(safe-area-inset-bottom)) max(var(--space-l), env(safe-area-inset-left));
  background: var(--surface); border-top: var(--rim); }
.tabbar a { color: var(--text); text-decoration: none; font: 800 var(--text-xs) var(--font-round); }
.tabbar__tab { display:flex; flex-direction:column; align-items:center; justify-content:flex-end; gap: 2px; min-height: 52px; }
.tabbar__tab .tabbar__icon { display:grid; place-items:center; width: 3.5rem; height: 2rem; border-radius: var(--radius-pill); border: var(--rim-width) solid transparent; }
.tabbar__tab[aria-current="page"] { color: var(--success); }
.tabbar__tab[aria-current="page"] .tabbar__icon { background: var(--tab); color: var(--tab-text); border-color: var(--border); }
.tabbar__log { display:flex; flex-direction:column; align-items:center; gap: 3px; padding: 0 var(--space-m); }
.tabbar__plus { display:grid; place-items:center; width: 3.5rem; height: 3.5rem; margin-top: calc(-1 * var(--overlap) - var(--space-xs) + var(--space-xs));
  border: var(--rim); border-radius: 50%; background: var(--speckle), var(--accent); color: var(--accent-text); box-shadow: var(--shadow-button); }
.tabbar__plus .icon { width: 28px; height: 28px; stroke-width: 2.6; }
.tabbar__log:active .tabbar__plus { transform: translate(var(--lift-button), var(--lift-button)); box-shadow: var(--shadow-pressed); }
.has-tabbar main { padding-bottom: calc(7rem + env(safe-area-inset-bottom)); }

.allspaces { margin: calc(-1 * var(--space-s)) 0 var(--space-l); font-weight: 700; }

/* Log a cook stub */
.logform { display:grid; gap: var(--space-xl); padding: var(--space-xl); }

@media (min-width: 48rem) {
  .tabbar { display: none; }
  .has-tabbar main { padding-bottom: var(--space-3xl); }
  /* Too much for the 672px column, so the bar runs the full width. */
  .page--app > .topbar.cbar { width: auto; border-inline: 0; padding-inline: max(var(--space-2xl), calc((100% - 72rem) / 2)); gap: var(--space-l); }
  .cbar__brand { display:inline-flex; align-items:center; gap: var(--space-s); min-height: var(--tap); color: var(--text); font: 800 var(--text-lg) var(--font-round); text-decoration:none; white-space:nowrap; }
  .cbar__brand .logo { width: 36px; height: 36px; }
  .cbar__switch { padding: 0 var(--space-m); border: var(--rim); background: var(--surface); box-shadow: var(--shadow-button); font-size: var(--text-base); min-height: 40px; margin-left: 0; }
  .cbar__links { display:flex; gap: var(--space-xs); margin-left: auto; }
  .cbar__links a { display:inline-flex; align-items:center; gap: var(--space-s); min-height: var(--tap); padding: 0 var(--space-l); border-radius: var(--radius-pill); border: var(--rim-width) solid transparent;
    color: var(--text); font: 800 var(--text-base) var(--font-round); text-decoration:none; }
  .cbar__links a .icon { width: 20px; height: 20px; }
  .cbar__links a:hover { background: var(--accent-soft); }
  .cbar__links a[aria-current="page"] { background: var(--tab); color: var(--tab-text); border-color: var(--border); }
  .cbar__log { display:inline-flex; gap: var(--space-s); padding: 0 var(--space-l); }
  .cbar__log .icon { width: 20px; height: 20px; stroke-width: 2.6; }
  .cbar .topbar__account { margin-left: var(--space-s); }
  .no-log .cbar__log { display: none; }
}
`;

const top = (current) => `
<header class="topbar cbar">
  <a class="cbar__brand" href="recipes.html">${LOGO}<span>Recipe box</span></a>
  <a class="cbar__switch" href="#" aria-haspopup="true">${SPACE}</a>
  <nav class="cbar__links" aria-label="${SPACE}">
    <a href="recipes.html"${current === "recipes" ? ' aria-current="page"' : ""}>${ICONS.recipes}Recipes</a>
    <a href="calendar.html"${current === "calendar" ? ' aria-current="page"' : ""}>${ICONS.calendar}Calendar</a>
  </nav>
  <a class="btn cbar__log" href="log-cook.html">${ICONS.plus}Log a cook</a>
  <a class="topbar__account" href="#">${avatar()}<span class="topbar__name">${PERSON}</span><span class="visually-hidden">, Settings</span></a>
</header>`;

const tabbar = (current) => `
<nav class="tabbar" aria-label="${SPACE}">
  <a class="tabbar__tab" href="recipes.html"${current === "recipes" ? ' aria-current="page"' : ""}><span class="tabbar__icon">${ICONS.recipes}</span>Recipes</a>
  <a class="tabbar__log" href="log-cook.html"><span class="tabbar__plus">${ICONS.plus}</span>Log a cook</a>
  <a class="tabbar__tab" href="calendar.html"${current === "calendar" ? ' aria-current="page"' : ""}><span class="tabbar__icon">${ICONS.calendar}</span>Calendar</a>
</nav>`;

const tag = (p) => `C · ${p}`;

const logCookBody = `<p><a class="back" href="recipes.html">Recipes</a></p>
<h1>Log a cook</h1>
<form class="plate logform" novalidate>
  <div class="field"><label for="recipe">Recipe</label><input id="recipe" type="text" placeholder="Pick one or paste a link" /></div>
  <div class="field"><label for="date">Date</label><input id="date" type="text" value="20 December 2026" /></div>
  <p class="actions"><button class="btn" type="submit">Save</button></p>
</form>`;

export const pages = {
  recipes: page({
    title: "Recipes",
    tag: tag("recipes"),
    css,
    bodyClass: "page--app has-tabbar",
    top: top("recipes"),
    body: recipesBody({
      button: `<a class="btn btn--secondary" href="#">Add recipe</a>`,
      extra: `<p class="allspaces"><a href="#">See recipes from all your spaces →</a></p>`,
    }),
    after: tabbar("recipes"),
  }),
  calendar: page({
    title: "Calendar",
    tag: tag("calendar"),
    css,
    bodyClass: "page--app has-tabbar",
    top: top("calendar"),
    body: calendarBody({ button: "" }),
    after: tabbar("calendar"),
  }),
  recipe: page({
    title: "Chicken thighs with lemon",
    tag: tag("recipe"),
    css,
    bodyClass: "page--app has-tabbar",
    top: top("recipes"),
    body: recipeBody(),
    after: tabbar("recipes"),
  }),
  "log-cook": page({
    title: "Log a cook",
    tag: tag("log a cook"),
    css,
    bodyClass: "page--app no-log",
    top: top(""),
    body: logCookBody,
  }),
};
