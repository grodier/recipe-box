// The date hangs in the left margin, where a contents page puts its page numbers.
const folio = (day, month, again) =>
  `<span class="folio${again ? ' folio--again' : ''}"><span class="folio__day">${day}</span> <span class="folio__month">${month.slice(0, 3)}</span></span>`;

// An index card: one red rule, two blue.
const LOGO = `<svg class="logo" viewBox="0 0 28 28" width="28" height="28" fill="none" stroke-width="1.5" stroke-linecap="round" aria-hidden="true">
  <rect class="logo__edge" x="2.75" y="5.75" width="22.5" height="16.5" rx="2"></rect>
  <path class="logo__red" d="M6.5 10.5h15"></path>
  <path class="logo__blue" d="M6.5 14.25h15M6.5 18h9"></path>
</svg>`;

// One spot drawing per recipe page, the way a magazine opens a recipe.
const { set } = JSON.parse(require('fs').readFileSync(require('path').join(__dirname, '../drawings/drawings.json'), 'utf8'));
const WORDS = [[/lemon|lime|orange/i, 'lemon'], [/leek|noodle|ramen/i, 'leek'], [/mushroom|risotto/i, 'mushroom'], [/salmon|fish|cod|tuna|prawn/i, 'fish'], [/onion|shallot/i, 'onion'], [/tomato|burger|pizza/i, 'tomato'],
  [/pepper|chill?i|kimchi|curry/i, 'chilli'], [/focaccia|bread|loaf|sourdough/i, 'loaf'], [/pancake|egg|cake/i, 'egg'], [/pasta|spaghetti|gnocchi/i, 'garlic'], [/dal|soup|stew|beans|rice/i, 'pot'], [/./, 'thyme']];
const spot = (title) => { const d = set[WORDS.find(([re]) => re.test(title))[1]]; return `<svg class="spot" viewBox="${d.box}" fill="none" aria-hidden="true"><path class="spot__patch spot__patch--${d.colour}" d="${d.patch}" transform="translate(7 7)"></path><path class="spot__line" d="${d.line}" vector-effect="non-scaling-stroke"></path></svg>`; };

module.exports = (html, page) => {
  if (/^recipe(-|$)/.test(page)) html = html.replace(/<h1>([^<]*)<\/h1>/, (m, t) => spot(t) + m);
  html = html.replace(/<svg class="logo"[\s\S]*?<\/svg>/g, LOGO);

  // A recipe row: the date in the margin, then the dish, then one line of small print.
  let last = '';
  html = html.replace(/<a class="list__link"[\s\S]*?<\/a>/g, (row) => {
    const text = (c) => (row.match(new RegExp(`class="${c}">([^<]*)<`)) || [])[1] || '';
    const source = text('list__source'), on = row.match(/· (?:last )?(\d+) ([A-Z][a-z]+)/);
    const date = on ? on[1] + on[2] : 'none', again = on && date === last;
    last = date;
    const small = [text('list__spaces'), text('list__count'), source !== 'No link' && source].filter(Boolean);
    return row
      .replace(/<span class="photo photo--thumb photo--none"[^>]*><\/span>/, '')
      .replace(/(?=<span class="list__title">)/, on ? folio(on[1], on[2], again) : '<span class="folio folio--none" aria-hidden="true">–</span>')
      .replace(/<span class="list__meta">[\s\S]*<\/span>\s*<\/a>/, `<span class="list__meta">${small.join(' · ')}</span></a>`)
      .replace('list__link"', `list__link${again ? ' list__link--again' : ''}"`);
  });

  // A recipe's cooks: the same margin, with the note first.
  html = html.replace(/<span class="cook-row">\s*<span>(\d+) ([A-Z][a-z]+)<\/span>/g, (_, d, m) => `${folio(d, m)}<span class="cook-row cook-row--dated">`);
  // One name per cook, unless someone else wrote the note.
  html = html.replace(/(<span class="cook-row__meta">(\w+)&nbsp;(?:(?!<\/li>)[\s\S])*?) <span class="cook-row__by">\2<\/span>/g, '$1');

  // A month you cooked in, like a day you cooked on.
  html = html.replace(/class="(year__month[^"]*)"([^>]*aria-label="[A-Za-z]+ \d+, [1-9])/g, 'class="$1 year__month--cooked"$2');
  return html;
};
