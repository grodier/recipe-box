// Variant B: tabs under the bar. Two sections, so a segmented tray (K's
// kitchen-tan "tab tray") sits under the top bar on every main page.
// All recipes lives in the space switcher.
import { page, recipesBody, calendarBody, recipeBody, SPACE, PERSON, ICONS, LOGO, avatar } from "../harness.mjs";

export const id = "b-tray";
export const name = "B · Tabs under the bar";

const css = `
.bt-head {
  position: sticky; top: 0; z-index: 10;
  background: var(--surface);
  border-bottom: var(--rim);
  padding: calc(env(safe-area-inset-top) + var(--space-s)) var(--space-m) var(--space-s);
}
.bt-row { display:flex; align-items:center; gap: var(--space-s); }
.bt-brand { display:none; }
.bt-switch { position: relative; min-width: 0; }
.bt-switch > summary {
  list-style: none; cursor: pointer;
  display:inline-flex; align-items:center; gap: var(--space-s);
  min-height: var(--tap); max-width: 100%;
  padding: 0 var(--space-xs);
  font-family: var(--font-round); font-size: var(--text-md); font-weight: 800; color: var(--text);
  white-space: nowrap;
}
.bt-switch > summary::-webkit-details-marker { display:none; }
.bt-switch > summary::after {
  content:""; flex:none; width: 12px; height: 8px; background: var(--chevron) center / contain no-repeat;
}
.bt-switch[open] > summary::after { transform: rotate(180deg); }
.bt-menu {
  position: absolute; top: calc(100% + var(--space-xs)); left: 0; z-index: 30;
  width: 17rem; margin: 0; padding: var(--space-xs) 0; list-style: none;
  background: var(--surface); border: var(--rim); border-radius: var(--radius-small);
  box-shadow: var(--shadow-plate);
}
.bt-menu a {
  display:flex; align-items:center; gap: var(--space-m);
  min-height: var(--tap); padding: 0 var(--space-l);
  color: var(--text); text-decoration:none; font-weight: 600;
}
.bt-menu a:hover { background: var(--accent-soft); }
.bt-menu .bt-current { font-weight: 800; }
.bt-menu .bt-current::after {
  content:""; margin-left:auto; width: 22px; height: 22px; border-radius: 50%;
  background: var(--tick) center / 12px no-repeat, var(--success);
}
.bt-menu .bt-new { color: var(--link); }
.bt-menu hr { margin: var(--space-xs) 0; border: 0; border-top: 2px dashed var(--line); }
.bt-account {
  display:inline-flex; align-items:center; gap: var(--space-s);
  min-width: var(--tap); min-height: var(--tap); margin-left:auto; justify-content:center;
  color: var(--text); font-weight: 600; text-decoration:none; flex:none;
}
.bt-account .avatar { width: 2.375rem; height: 2.375rem; font-size: var(--text-base); }
.bt-account__name { display:none; }

.bt-tray {
  display:flex; gap: 4px; margin-top: var(--space-s); padding: 4px;
  background: var(--wall); border: var(--rim); border-radius: var(--radius-pill);
}
.bt-tray a {
  flex: 1; display:flex; align-items:center; justify-content:center; gap: var(--space-s);
  min-height: 36px; border: var(--rim-width) solid transparent; border-radius: var(--radius-pill);
  font-family: var(--font-round); font-weight: 800; color: var(--muted); text-decoration:none;
}
.bt-tray a .icon { width: 20px; height: 20px; }
.bt-tray a[aria-current="page"] {
  background: var(--surface); border-color: var(--border); color: var(--success);
}
/* The tray pills are 36px tall; their padding in the tray brings the tap area to 44px. */
.bt-tray a { position: relative; }
.bt-tray a::after { content:""; position:absolute; inset: -4px 0; }

@media (min-width: 48rem) {
  .page--app > .bt-head {
    box-sizing: border-box;
    width: calc(var(--column) + 2 * var(--rim-width));
    margin: 0 auto;
    padding: calc(env(safe-area-inset-top) + var(--space-s)) var(--space-xl) var(--space-s);
    border-inline: var(--rim);
    display:flex; align-items:center; gap: var(--space-l);
  }
  .bt-row { display: contents; }
  .bt-brand {
    display:inline-flex; align-items:center; gap: var(--space-s); flex:none;
    min-height: var(--tap);
    color: var(--text); text-decoration:none;
    font-family: var(--font-round); font-weight: 800;
  }
  .bt-brand .logo { width: 34px; height: 34px; }
  .bt-switch { order: 1; }
  .bt-switch > summary { font-size: var(--text-base); padding: 0 var(--space-m); border: var(--rim); border-radius: var(--radius-pill); background: var(--surface); box-shadow: var(--shadow-button); min-height: 38px; }
  .bt-tray { order: 2; margin: 0 0 0 auto; flex: none; }
  .bt-tray a { padding: 0 var(--space-l); flex: none; }
  .bt-tray a .icon { display: none; }
  .bt-account { order: 3; margin-left: var(--space-s); }
  .bt-menu { top: calc(100% + var(--space-s)); }
}
`;

const switcher = (open = false) => `<details class="bt-switch"${open ? " open" : ""}>
  <summary>${SPACE}<span class="visually-hidden">, switch space</span></summary>
  <ul class="bt-menu">
    <li><a href="#">${ICONS.all}All recipes</a></li>
    <li><hr /></li>
    <li><a href="#">Personal</a></li>
    <li><a class="bt-current" href="#" aria-current="true">${SPACE}</a></li>
    <li><a class="bt-new" href="#">${ICONS.plus}New shared space</a></li>
  </ul>
</details>`;

const tray = (current) => `<nav class="bt-tray" aria-label="${SPACE}">
  <a href="recipes.html"${current === "recipes" ? ' aria-current="page"' : ""}>${ICONS.recipes}Recipes</a>
  <a href="calendar.html"${current === "calendar" ? ' aria-current="page"' : ""}>${ICONS.calendar}Calendar</a>
</nav>`;

const head = ({ current = "", open = false } = {}) => `<header class="bt-head">
  <div class="bt-row">
    <a class="bt-brand" href="#">${LOGO}<span>Recipe box</span></a>
    ${switcher(open)}
    <a class="bt-account" href="#">${avatar()}<span class="bt-account__name">${PERSON}</span><span class="visually-hidden">, Settings</span></a>
  </div>
  ${current ? tray(current) : ""}
</header>`;

const tag = (p) => `B · ${p}`;

export const pages = {
  recipes: page({ title: "Recipes", tag: tag("recipes"), css, top: head({ current: "recipes" }), body: recipesBody() }),
  calendar: page({ title: "Calendar", tag: tag("calendar"), css, top: head({ current: "calendar" }), body: calendarBody() }),
  recipe: page({ title: "Chicken thighs with lemon", tag: tag("recipe"), css, top: head(), body: recipeBody() }),
  "switcher-open": page({
    title: "Recipes",
    tag: tag("switcher open"),
    css,
    top: head({ current: "recipes", open: true }),
    body: recipesBody(),
  }),
};
