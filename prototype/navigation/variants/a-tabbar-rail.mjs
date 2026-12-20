// Variant A: a tab bar at the bottom on a phone, a rail beside the column on a
// computer (Paper Round's shell). Three tabs: Recipes, Calendar, All recipes.
import { page, recipesBody, calendarBody, recipeBody, allRecipesBody, SPACE, PERSON, ICONS, LOGO, avatar } from "../harness.mjs";

export const id = "a-tabbar-rail";
export const name = "A · Tab bar and rail";

const css = `
/* Phone: top bar holds the logo, switcher and avatar. */
.topbar { gap: var(--space-xs); }
.topbar__logo { display:inline-flex; align-items:center; justify-content:center; flex:none; width: var(--tap); height: var(--tap); margin-left: calc(-1 * var(--space-xs)); }
.topbar__logo .logo { width: 32px; height: 32px; }
.switcher { display:inline-flex; align-items:center; gap: var(--space-s); min-width:0; min-height: var(--tap); padding: 0 var(--space-xs); border:0; background:none; color: var(--text); font: 800 var(--text-md) var(--font-round); text-decoration:none; white-space:nowrap; }
.switcher__name { overflow:hidden; text-overflow:ellipsis; }
.switcher::after { content:""; flex:none; width: 12px; height: 8px; background: var(--chevron) center / contain no-repeat; }

/* Phone: the tab bar. */
.tabbar { position: fixed; left: 0; right: 0; bottom: 0; z-index: 20; display:grid; grid-template-columns: repeat(3, 1fr);
  padding: var(--space-xs) env(safe-area-inset-right) calc(var(--space-xs) + env(safe-area-inset-bottom)) env(safe-area-inset-left);
  background: var(--surface); border-top: var(--rim); }
.tabbar a { display:flex; flex-direction:column; align-items:center; gap: 2px; min-height: var(--tap); padding: var(--space-xs) 0 2px;
  color: var(--muted); font: 700 var(--text-xs) var(--font-round); text-decoration:none; }
.tabbar__pill { display:grid; place-items:center; width: 3.5rem; height: 2rem; border-radius: var(--radius-pill); border: var(--rim-width) solid transparent; }
.tabbar a[aria-current="page"] { color: var(--success); font-weight: 800; }
.tabbar a[aria-current="page"] .tabbar__pill { background: var(--success-soft); border-color: var(--success); }
.page--app > main { padding-bottom: calc(5.5rem + env(safe-area-inset-bottom)); }
.rail { display:none; }

/* Computer: a rail on the wall left of the column, and no top or tab bar. */
@media (min-width: 64rem) {
  .page--app > .topbar, .tabbar { display:none; }
  .page--app > main { padding-bottom: var(--space-3xl); }
  .rail { position: fixed; top: 0; bottom: 0; z-index: 20; display:flex; flex-direction:column; gap: var(--space-xs);
    box-sizing: border-box; width: 14rem;
    left: max(var(--space-l), calc(50% - var(--column) / 2 - var(--rim-width) - 14rem - var(--space-xl)));
    padding: var(--space-xl) 0 var(--space-xl); }
  .rail__brand { display:flex; align-items:center; gap: var(--space-s); min-height: var(--tap); margin-bottom: var(--space-m); padding: 0 var(--space-s);
    color: var(--text); font: 800 var(--text-lg) var(--font-round); text-decoration:none; letter-spacing: -0.01em; }
  .rail__switcher { display:flex; align-items:center; justify-content:space-between; gap: var(--space-s); min-height: var(--tap); margin-bottom: var(--space-l);
    padding: 0 var(--space-l); border: var(--rim); border-radius: var(--radius-pill); background: var(--surface); box-shadow: var(--shadow-button);
    color: var(--text); font: 800 var(--text-base) var(--font-round); text-decoration:none; }
  .rail__switcher::after { content:""; flex:none; width: 12px; height: 8px; background: var(--chevron) center / contain no-repeat; }
  .rail__links { list-style:none; margin:0; padding:0; display:grid; gap: var(--space-xs); }
  .rail__links a, .rail__account { display:flex; align-items:center; gap: var(--space-m); min-height: var(--tap); padding: 0 var(--space-l);
    border: var(--rim-width) solid transparent; border-radius: var(--radius-pill); color: var(--text); font: 700 var(--text-base) var(--font-round); text-decoration:none; }
  .rail__links a:hover, .rail__account:hover { background: var(--bg); }
  .rail__links a[aria-current="page"] { background: var(--success-soft); border-color: var(--success); color: var(--success); font-weight: 800; }
  .rail__rule { height: 0; margin: var(--space-s) var(--space-l); border-top: var(--rim-width) dashed var(--muted); opacity: .4; }
  .rail__account { margin-top: auto; padding-left: var(--space-s); }
  .rail__account .avatar { width: 2.25rem; height: 2.25rem; }
}
`;

const top = `<header class="topbar">
  <a class="topbar__logo" href="#" aria-label="Recipe box, your default space">${LOGO}</a>
  <button class="switcher" type="button" aria-haspopup="true"><span class="switcher__name">${SPACE}</span><span class="visually-hidden">, switch space</span></button>
  <a class="topbar__account" href="#">${avatar()}<span class="topbar__name">${PERSON}</span><span class="visually-hidden">, Settings</span></a>
</header>`;

const cur = (section, s) => (section === s ? ' aria-current="page"' : "");

const tabbar = (section) => `<nav class="tabbar" aria-label="${SPACE}">
  <a href="recipes.html"${cur(section, "recipes")}><span class="tabbar__pill">${ICONS.recipes}</span>Recipes</a>
  <a href="calendar.html"${cur(section, "calendar")}><span class="tabbar__pill">${ICONS.calendar}</span>Calendar</a>
  <a href="all-recipes.html"${cur(section, "all")}><span class="tabbar__pill">${ICONS.all}</span>All recipes</a>
</nav>`;

const rail = (section) => `<header class="rail">
  <a class="rail__brand" href="#">${LOGO}<span>Recipe box</span></a>
  <button class="rail__switcher" type="button" aria-haspopup="true">${SPACE}<span class="visually-hidden">, switch space</span></button>
  <nav aria-label="${SPACE}"><ul class="rail__links">
    <li><a href="recipes.html"${cur(section, "recipes")}>${ICONS.recipes}<span>Recipes</span></a></li>
    <li><a href="calendar.html"${cur(section, "calendar")}>${ICONS.calendar}<span>Calendar</span></a></li>
  </ul>
  <div class="rail__rule" role="presentation"></div>
  <ul class="rail__links">
    <li><a href="all-recipes.html"${cur(section, "all")}>${ICONS.all}<span>All recipes</span></a></li>
  </ul></nav>
  <a class="rail__account" href="#">${avatar()}<span>${PERSON}</span><span class="visually-hidden">, Settings</span></a>
</header>`;

const shell = (title, section, body) =>
  page({ title, tag: name, css, top: top + rail(section), body, after: tabbar(section) });

export const pages = {
  recipes: shell("Recipes", "recipes", recipesBody()),
  calendar: shell("Calendar", "calendar", calendarBody()),
  recipe: shell("Chicken thighs with lemon", "recipes", recipeBody()),
  "all-recipes": shell("All recipes", "all", allRecipesBody()),
};
