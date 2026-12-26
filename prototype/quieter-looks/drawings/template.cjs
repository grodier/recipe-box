// Small markup changes only: a drawing for each recipe, a drawn star, and a shorter row.
const fs = require('fs'), path = require('path');
const { set, star } = JSON.parse(fs.readFileSync(path.join(__dirname, 'drawings.json'), 'utf8'));
const NAMES = Object.keys(set);

// First match wins, so the dish's own word beats a general one.
const WORDS = [
  [/lemon|lime|citrus|orange/i, 'lemon'], [/leek|spring onion|scallion|noodle|ramen/i, 'leek'], [/mushroom|porcini|risotto/i, 'mushroom'],
  [/salmon|fish|cod|trout|mackerel|tuna|prawn|seafood/i, 'fish'], [/onion|shallot/i, 'onion'], [/tomato|burger|pizza|lasagne|bolognese/i, 'tomato'],
  [/pepper|chill?i|kimchi|curry|harissa/i, 'chilli'], [/focaccia|bread|loaf|toast|sourdough|sandwich|bun|pie/i, 'loaf'],
  [/pancake|egg|omelette|frittata|cake|custard|waffle/i, 'egg'], [/pasta|spaghetti|gnocchi|aioli/i, 'garlic'],
  [/dal|daal|soup|stew|casserole|chowder|beans|rice/i, 'pot'], [/chicken|beef|lamb|pork|steak|roast|fennel|herb|thyme/i, 'thyme'],
];
const pick = title => { const hit = WORDS.find(([re]) => re.test(title)); if (hit) return hit[1]; let h = 0; for (const c of title) h = (h * 31 + c.charCodeAt(0)) >>> 0; return NAMES[h % NAMES.length]; };
const drawing = (name, cls, cropped) => { const d = set[name]; return `<svg class="drawing ${cls}" viewBox="${cropped ? d.box : '0 0 200 200'}" fill="none" aria-hidden="true"><path class="drawing__patch drawing__patch--${d.colour}" d="${d.patch}" transform="translate(7 7)"></path><path class="drawing__line" d="${d.line}" vector-effect="non-scaling-stroke"></path></svg>`; };
const STAR = `<svg class="star" viewBox="0 0 40 40" fill="none" aria-hidden="true"><path class="star__patch" d="${star}" transform="translate(2 2)"></path><path class="star__line" d="${star}" vector-effect="non-scaling-stroke"></path></svg>`;

module.exports = (html, page) => {
  let h = html.replace(/<svg class="logo"[\s\S]*?<\/svg>/g, '').replace(/★/g, STAR);

  h = h.replace(/<a class="list__link"[\s\S]*?<\/a>/g, row => {
    const title = (row.match(/list__title">([^<]*)/) || [])[1] || '';
    row = row.replace(/<span class="photo photo--thumb photo--none"[^>]*><\/span>/, drawing(pick(title), 'drawing--row'));
    const source = (row.match(/<span class="list__source">([^<]*)<\/span>\s*/) || []);
    if (source[0]) { row = row.replace(source[0], ''); if (source[1] !== 'No link') row = row.replace(/(<span class="list__spaces">[^<]*)/, `$1 · ${source[1]}`); }
    return row;
  });

  if (/^recipe(-|$)/.test(page)) h = h.replace(/<h1>([^<]*)<\/h1>/, (m, t) => `${drawing(pick(t), 'drawing--page', true)}${m}`);
  if (page === 'login') h = h.replace('<p class="brand">', `${drawing('pot', 'drawing--page', true)}<p class="brand">`);
  if (page === 'discover') h = h.replace(/<p class="lede">[^<]*<\/p>/, m => m + drawing('thyme', 'drawing--page', true));
  if (/^recipes/.test(page)) h = h.replace('class="page--app"', 'class="page--app page--recipes"');
  if (/^recipe(-|$)/.test(page)) h = h.replace('class="page--app"', 'class="page--app page--recipe"');
  return h;
};
