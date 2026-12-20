// Prototype for #85: moving between a space's pages. Throwaway.
// Shared pieces every variant uses, so only the navigation differs.
import { readdirSync } from "node:fs";
import { join } from "node:path";

const dir = import.meta.dirname;
const cssFile = readdirSync(join(dir, "assets")).find((f) => f.endsWith(".css"));

export const SPACE = "Rodier kitchen";
export const PERSON = "George";

// Icons: 24px line drawings in the text colour.
const svg = (body) =>
  `<svg class="icon" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${body}</svg>`;
export const ICONS = {
  recipes: svg(`<rect x="3" y="7" width="18" height="13" rx="2.5"/><path d="M7 7V4.5h10V7"/><path d="M8 12h8"/>`),
  calendar: svg(`<rect x="3" y="5" width="18" height="16" rx="2.5"/><path d="M3 10h18M8 3v4M16 3v4"/><path d="M8 14h.01M12 14h.01M16 14h.01M8 17.5h.01M12 17.5h.01"/>`),
  all: svg(`<rect x="7" y="3" width="14" height="11" rx="2"/><path d="M3 8v10a2 2 0 0 0 2 2h12"/>`),
  plus: svg(`<path d="M12 5v14M5 12h14"/>`),
  search: svg(`<circle cx="11" cy="11" r="6.5"/><path d="M20 20l-4.2-4.2"/>`),
};

// A stand-in logo: a recipe box with a card sticking out. #70 draws the real one.
export const LOGO = `<svg class="logo" viewBox="0 0 40 40" width="40" height="40" aria-hidden="true">
  <rect x="9" y="5" width="20" height="16" rx="2" fill="#fffcf5" stroke="#1f2731" stroke-width="2.5" transform="rotate(-6 19 13)"/>
  <path d="M14 11h9M14 15h6" stroke="#1f2731" stroke-width="2" stroke-linecap="round" transform="rotate(-6 19 13)"/>
  <rect x="4" y="16" width="32" height="20" rx="4" fill="#a7cbe6" stroke="#1f2731" stroke-width="2.5"/>
  <rect x="4" y="16" width="32" height="6" rx="3" fill="#e8826a" stroke="#1f2731" stroke-width="2.5"/>
  <rect x="16" y="26" width="8" height="4" rx="2" fill="#fffcf5" stroke="#1f2731" stroke-width="2"/>
</svg>`;

export const avatar = (cls = "") => `<span class="avatar ${cls}" aria-hidden="true">G</span>`;

const recipes = [
  ["Chicken thighs with lemon", "bonappetit.com", "4.5", "cooked 3 times · last 17 December", ["Personal", "Rodier kitchen"]],
  ["Miso butter noodles", "instagram.com", "3", "cooked twice · last 19 December", ["Rodier kitchen"]],
  ["Sheet-pan gnocchi with peppers", "smittenkitchen.com", "5", "cooked once · 12 December", ["Rodier kitchen"]],
  ["Crispy tofu tacos", "nytimes.com", "4", "cooked once · 9 December", ["Personal"]],
  ["Grandma's dal", "No link", "", "cooked once · 14 December", ["Personal"]],
  ["Brown butter cornbread", "seriouseats.com", "", "not cooked yet", ["Rodier kitchen"]],
];

// `space` keeps only that space's recipes; `labels` shows each row's spaces.
const listOf = ({ space = null, labels = false } = {}) => `<ul class="list">${recipes
  .filter((r) => !space || r[4].includes(space))
  .map(
    ([t, s, st, c, sp]) => `
<li><a class="list__link" href="recipe.html"><span class="photo photo--thumb photo--none" aria-hidden="true"></span>
<span class="list__title">${t}</span>
${st ? `<span class="list__stars stars"><span class="stars__value">${st}</span> ★</span>` : `<span class="list__stars stars stars--none">No stars</span>`}
<span class="list__meta"><span class="list__source">${s}</span><span class="list__cooks"><span class="list__count">${c}</span></span>${labels ? `<span class="list__spaces">${sp.join(" · ")}</span>` : ""}</span></a></li>`,
  )
  .join("")}</ul>`;
const list = listOf();

// Page bodies. `button` is the page's main button; a variant passes its own
// when the blue button lives elsewhere.
export const recipesBody = ({ button = `<a class="btn" href="#">Add recipe</a>`, extra = "", before = "", space = null, labels = false } = {}) =>
  `${before}<div class="page-head"><h1>Recipes</h1>${button}</div>${extra}${labels || space ? listOf({ space, labels }) : list}`;

// Cooks in Personal; every other cook is in Rodier kitchen.
const personalDays = [9, 14];
const cooks = {
  2: "Miso noodles",
  5: "Chicken thighs",
  9: "Tofu tacos",
  12: "Gnocchi",
  14: "Grandma's dal",
  17: "Chicken thighs",
  19: "Miso noodles",
};

// December 2026 starts on a Tuesday; weeks start on Monday. Today is the 20th.
export const calendarBody = ({ button = `<a class="btn" href="#">Log a cook</a>`, extra = "", before = "", space = null } = {}) => {
  const cells = [`<li class="cal__day cal__day--out"></li>`];
  for (let d = 1; d <= 31; d++) {
    const cook = !space || (space === "Personal") === personalDays.includes(d) ? cooks[d] : undefined;
    cells.push(
      `<li class="cal__day${d === 20 ? " cal__day--today" : ""}${cook ? " cal__day--cooked" : ""}"><span class="cal__num">${d}</span>${cook ? `<span class="cal__dish">${cook}</span>` : ""}</li>`,
    );
  }
  while (cells.length % 7) cells.push(`<li class="cal__day cal__day--out"></li>`);
  return `${before}<div class="page-head"><h1>Calendar</h1>${button}</div>${extra}
<div class="cal plate">
  <div class="cal__head"><a class="btn btn--secondary cal__step" href="#" aria-label="November">‹</a><h2>December 2026</h2><a class="btn btn--secondary cal__step" href="#" aria-label="January">›</a></div>
  <ol class="cal__week" aria-hidden="true">${["M", "T", "W", "T", "F", "S", "S"].map((d) => `<li>${d}</li>`).join("")}</ol>
  <ol class="cal__grid">${cells.join("")}</ol>
</div>`;
};

export const recipeBody = () => `<p><a class="back" href="recipes.html">Recipes</a></p>
<h1>Chicken thighs with lemon</h1>
<p class="byline"><a href="#">bonappetit.com</a> · added by George, 17 December</p>
<h2 class="section-label">Cooks</h2>
<div class="plate"><p>17 December · George · 5 ★</p><p>5 November · George · 4 ★</p></div>`;

export const allRecipesBody = ({ before = "" } = {}) => `${before}<div class="page-head"><h1>All recipes</h1></div>
<p class="hint">Every recipe in Personal and Rodier kitchen.</p>${list}`;

const sharedCss = `
.cal { padding: var(--space-m); }
.cal__head { display:flex; align-items:center; justify-content:space-between; margin-bottom: var(--space-s); }
.cal__head h2 { margin:0; font-size: var(--text-md); }
.cal__step { min-height: 36px; min-width: 44px; padding: 0; }
.cal__week, .cal__grid { list-style:none; margin:0; padding:0; display:grid; grid-template-columns: repeat(7, 1fr); gap: 3px; }
.cal__week li { text-align:center; font: 800 var(--text-xs) var(--font-round); color: var(--muted); padding-bottom: 2px; }
.cal__day { min-height: 3.4rem; border-radius: var(--radius-tiny); padding: 2px 3px; background: var(--bg); overflow:hidden; }
.cal__day--out { background: none; }
.cal__num { display:block; font: 800 var(--text-xs) var(--font-round); }
.cal__dish { display:-webkit-box; -webkit-line-clamp:2; -webkit-box-orient:vertical; overflow:hidden; font-size: 0.625rem; line-height:1.2; background: var(--accent); border-radius: 4px; padding: 1px 2px; margin-top: 1px; }
.cal__day--today { outline: var(--rim-width) solid var(--success); }
.cal__day--today .cal__num { color: var(--success); }
@media (min-width: 48rem) { .cal__day { min-height: 4.6rem; padding: 4px 5px; } .cal__dish { font-size: var(--text-xs); } }
.icon { display:block; flex:none; }
.kicker + .page-head { margin-top: 0; }
.list__spaces { display:block; color: var(--muted); font-size: var(--text-xs); font-weight: 700; }
.proto-tag { display:none; position:fixed; top:4px; right:4px; background:#1f2731; color:#fffcf5; font: 11px/1.2 sans-serif; padding:3px 6px; border-radius:5px; z-index:99; opacity:.85; pointer-events:none; }
`;

// One whole page. `top` is the header, `after` anything after <main> (a tab bar).
export const page = ({ title, tag, css = "", top = "", body, after = "", bodyClass = "page--app" }) =>
  `<!doctype html><html lang="en"><head><meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover" />
<title>${title} - Recipe box</title><link rel="stylesheet" href="../../assets/${cssFile}" />
<style>${sharedCss}${css}</style></head>
<body class="${bodyClass}">${top}<main>${body}</main>${after}<span class="proto-tag">${tag}</span></body></html>`;
