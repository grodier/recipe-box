// Small markup changes: a flat logo, thinner icons, a two-line recipe row, and a paint for each recipe.
const LOGO = `<svg class="logo" viewBox="0 0 32 32" width="32" height="32" aria-hidden="true">
  <rect class="logo__back" x="8" y="4" width="18" height="14" rx="1.5"></rect>
  <rect class="logo__card" x="5" y="8" width="18" height="14" rx="1.5"></rect>
  <rect class="logo__box" x="3" y="14" width="26" height="14" rx="2"></rect>
  <rect class="logo__label" x="12" y="19" width="8" height="3.5" rx="0.75"></rect>
</svg>`;

const fs = require('fs'), path = require('path');
const RAW = path.join(__dirname, '../../raw');
// Each recipe keeps one paint everywhere. The app would store it when the recipe is added,
// picking one the last few recipes don't have.
const ORDER = [1, 2, 3, 4, 5, 2, 1, 4, 3, 2, 5, 1, 3, 4, 2, 5];
const paints = {};
try {
  const list = fs.readFileSync(path.join(RAW, 'recipes.html'), 'utf8');
  let i = 0;
  for (const m of list.matchAll(/<span class="list__title">([^<]*)<\/span>/g)) paints[m[1].trim()] = ORDER[i++ % ORDER.length];
} catch {}
const paintOf = (name) => paints[name.trim()] || 1;

// The heading of a recipe, and of a cook of it, sits on that recipe's paint.
const top = (html, page) => /^(recipe|cook)(-|$)/.test(page) ? html.replace(/<main>([\s\S]*?)(?=<h2 class="section-label")/, (all, head) => {
  const name = (head.match(/<h1[^>]*>([^<]+)<\/h1>/) || head.match(/<p class="byline">([^<·]+)/) || [])[1] || '';
  return `<main><div class="paint-top paint-${paintOf(name)}">${head}</div>`;
}) : html;

module.exports = (html, page) => top(html, page)
  .replace(/<svg class="logo"[\s\S]*?<\/svg>/g, LOGO)
  .replace(/(<svg class="icon"[^>]*?)stroke-width="2(?:\.5)?"/g, '$1stroke-width="1.6"')
  .replace(/<span class="photo photo--thumb photo--none"([^>]*)><\/span>(\s*<span class="list__title">)([^<]*)/g,
    (_, a, b, t) => `<span class="photo photo--thumb photo--none paint-${paintOf(t)}"${a}></span>${b}${t}`)
  .replace(/<span class="list__source">No link<\/span>\s*/g, '')
  .replace(/<a class="day[ "][\s\S]*?<\/a>/g, (day) => {
    const names = [...day.matchAll(/<span class="day__dish">([^<]*)/g)].map((m) => m[1]);
    let i = 0;
    return day
      .replace(/<span class="day__dot">/g, () => `<span class="day__dot paint-${paintOf(names[i++] || '')}">`)
      .replace(/<span class="day__dish">([^<]*)/g, (_, t) => `<span class="day__dish paint-${paintOf(t)}">${t}`);
  })
  .replace(/<span class="cook-row">\s*<span>([^<]*)<\/span>/g, (all, t) =>
    paints[t.trim()] ? `<span class="cook-row cook-row--recipe paint-${paintOf(t)}"><span class="cook-row__name">${t}</span>` : all)
  .replace(/<h1>([^<]*)<\/h1>/, (all, t) => paints[t.trim()] ? `<h1 class="paint-head paint-${paintOf(t)}">${t}</h1>` : all);
