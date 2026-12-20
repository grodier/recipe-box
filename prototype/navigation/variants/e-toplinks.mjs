// Variant E: links in the top bar. With the space switcher moved out of the
// bar, the logo, Recipes, Calendar and the avatar fit on an iPhone. The space
// is a small kicker above the page title that opens a menu, All recipes first.
import { page, recipesBody, calendarBody, recipeBody, allRecipesBody, SPACE, PERSON, ICONS, LOGO, avatar } from "../harness.mjs";

export const id = "e-toplinks";
export const name = "E · Links in the top bar";

const css = `
.et-bar {
  position: sticky; top: 0; z-index: 10;
  display: flex; align-items: stretch; gap: var(--space-xs);
  min-height: 3.5rem;
  margin: 0;
  padding: env(safe-area-inset-top) var(--space-m) 0;
  background: var(--surface);
  border-bottom: var(--rim);
}
.et-brand {
  display: inline-flex; align-items: center; gap: var(--space-s); flex: none;
  min-width: var(--tap); margin-right: var(--space-xs);
  color: var(--text); text-decoration: none;
  font-family: var(--font-round); font-size: var(--text-md); font-weight: 800;
}
.et-brand .logo { width: 32px; height: 32px; }
.et-brand__name { display: none; }
.et-nav { display: flex; align-items: stretch; gap: var(--space-xs); }
.et-nav a {
  position: relative;
  display: inline-flex; align-items: center;
  min-height: var(--tap); padding: 0 var(--space-m);
  color: var(--text); text-decoration: none;
  font-family: var(--font-round); font-size: var(--text-md); font-weight: 800;
}
.et-nav a:hover { color: var(--success); }
.et-nav a[aria-current="page"] { color: var(--success); }
.et-nav a[aria-current="page"]::after {
  content: ""; position: absolute; left: var(--space-s); right: var(--space-s); bottom: 0;
  height: 3px; border-radius: 3px 3px 0 0; background: var(--success);
}
.et-account {
  display: inline-flex; align-items: center; justify-content: center; gap: var(--space-s); flex: none;
  min-width: var(--tap); margin-left: auto;
  color: var(--text); font-weight: 600; text-decoration: none;
}
.et-account .avatar { width: 2.375rem; height: 2.375rem; font-size: var(--text-base); }
.et-account__name { display: none; }

.et-kicker { position: relative; display: inline-block; margin: calc(-1 * var(--space-s)) 0 0; }
.et-kicker > summary {
  list-style: none; cursor: pointer;
  display: inline-flex; align-items: center; gap: var(--space-s);
  min-height: var(--tap);
  color: var(--muted);
  font-family: var(--font-round); font-size: var(--text-sm); font-weight: 800;
}
.et-kicker > summary::-webkit-details-marker { display: none; }
.et-kicker > summary::after {
  content: ""; flex: none; width: 10px; height: 7px; background: var(--chevron) center / contain no-repeat; opacity: .75;
}
.et-kicker[open] > summary::after { transform: rotate(180deg); }
.et-kicker > summary:hover { color: var(--text); }
.et-kicker + .page-head { margin-top: calc(-1 * var(--space-xs)); }
.et-menu {
  position: absolute; top: 100%; left: 0; z-index: 30;
  width: 17.5rem; margin: 0; padding: var(--space-xs) 0; list-style: none;
  background: var(--surface); border: var(--rim); border-radius: var(--radius-small);
  box-shadow: var(--shadow-plate);
}
.et-menu a {
  display: flex; align-items: center; gap: var(--space-m);
  min-height: var(--tap); padding: 0 var(--space-l);
  color: var(--text); text-decoration: none; font-weight: 600;
}
.et-menu a:hover { background: var(--accent-soft); }
.et-menu .et-hint { color: var(--muted); font-size: var(--text-sm); font-weight: 400; }
.et-menu [aria-current] { font-weight: 800; }
.et-menu [aria-current]::after {
  content: ""; flex: none; margin-left: auto; width: 22px; height: 22px; border-radius: 50%;
  background: var(--tick) center / 12px no-repeat, var(--success);
}
.et-menu .et-new { color: var(--link); }
.et-menu hr { margin: var(--space-xs) 0; border: 0; border-top: 2px dashed var(--line); }

@media (min-width: 48rem) {
  .page--app > .et-bar {
    box-sizing: border-box;
    width: calc(var(--column) + 2 * var(--rim-width));
    margin: 0 auto;
    padding: env(safe-area-inset-top) var(--space-2xl) 0;
    border-inline: var(--rim);
    gap: var(--space-s);
  }
  .et-brand { margin-right: var(--space-l); }
  .et-brand__name { display: inline; }
  .et-account__name { display: inline; }
}
`;

const bar = (current) => `<header class="et-bar">
  <a class="et-brand" href="recipes.html">${LOGO}<span class="et-brand__name">Recipe box</span><span class="visually-hidden">, your default space</span></a>
  <nav class="et-nav" aria-label="${SPACE}">
    <a href="recipes.html"${current === "recipes" ? ' aria-current="page"' : ""}>Recipes</a>
    <a href="calendar.html"${current === "calendar" ? ' aria-current="page"' : ""}>Calendar</a>
  </nav>
  <a class="et-account" href="#">${avatar()}<span class="et-account__name">${PERSON}</span><span class="visually-hidden">, Settings</span></a>
</header>`;

// The space, above the page title. `here` is "space" or "all".
const kicker = ({ here = "space", open = false } = {}) => `<details class="et-kicker"${open ? " open" : ""}>
  <summary>${here === "all" ? "Every space" : SPACE}<span class="visually-hidden">, switch space</span></summary>
  <ul class="et-menu">
    <li><a href="all-recipes.html"${here === "all" ? ' aria-current="true"' : ""}>${ICONS.all}<span>All recipes <span class="et-hint">every space</span></span></a></li>
    <li><hr /></li>
    <li><a href="#">Personal</a></li>
    <li><a href="recipes.html"${here === "space" ? ' aria-current="true"' : ""}>${SPACE}</a></li>
    <li><a class="et-new" href="#">${ICONS.plus}New shared space</a></li>
  </ul>
</details>`;

const tag = (p) => `E · ${p}`;

export const pages = {
  recipes: page({ title: "Recipes", tag: tag("recipes"), css, top: bar("recipes"), body: recipesBody({ before: kicker() }) }),
  calendar: page({
    title: "Calendar",
    tag: tag("calendar"),
    css,
    top: bar("calendar"),
    body: calendarBody({ before: kicker() }),
  }),
  recipe: page({ title: "Chicken thighs with lemon", tag: tag("recipe"), css, top: bar("recipes"), body: recipeBody() }),
  "all-recipes": page({
    title: "All recipes",
    tag: tag("all recipes"),
    css,
    top: bar(""),
    body: allRecipesBody({ before: kicker({ here: "all" }) }),
  }),
  "switcher-open": page({
    title: "Recipes",
    tag: tag("switcher open"),
    css,
    top: bar("recipes"),
    body: recipesBody({ before: kicker({ open: true }) }),
  }),
};
