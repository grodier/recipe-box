// Round three: a pen-drawn logo, a photo on every recipe that has one, and dates in words.
const fs = require('fs'), path = require('path');
const logos = require('./logos.json');
const pen = (name, cls) => { const d = logos[name]; return `<svg class="pen ${cls}" viewBox="${d.box}" aria-hidden="true"><path class="pen__patch" d="${d.patch}" transform="translate(6 6)"></path><path class="pen__line" d="${d.line}" vector-effect="non-scaling-stroke"></path></svg>`; };
const slug = (t) => t.toLowerCase().replace(/&#39;|'/g, '').replace(/[^a-z]+/g, '-').replace(/^-|-$/g, '');
const photo = (t) => fs.existsSync(path.join(__dirname, 'photos', slug(t) + '.webp')) ? `photos/${slug(t)}.webp` : '';
const blank = `<svg class="pen" viewBox="${logos.pot.box}" aria-hidden="true"><path class="pen__line" d="${logos.pot.line}" vector-effect="non-scaling-stroke"></path></svg>`;
const thumb = (t, cls) => photo(t) ? `<img class="photo ${cls}" src="${photo(t)}" alt="">` : `<span class="photo ${cls} photo--none" aria-hidden="true">${blank}</span>`;

const RAW = path.join(__dirname, 'raw'), rating = {};
if (fs.existsSync(RAW)) for (const f of fs.readdirSync(RAW).filter((f) => /^recipe(-.*)?\.html$/.test(f))) { const h = fs.readFileSync(path.join(RAW, f), 'utf8'), t = (h.match(/<h1>([^<]*)<\/h1>/) || [])[1], v = (h.match(/class="stars__value">([\d.]+)</) || [])[1]; if (t && v) rating[t] = v; }
const stars = (t) => rating[t] ? ` <span class="stars"><span class="stars__value">${rating[t]}</span> <span aria-hidden="true">★</span><span class="visually-hidden">stars</span></span>` : '';

module.exports = (html, page) => {
  html = html.replace(/<html/, `<html data-accent="green" data-buttons="${process.env.BUTTONS || 'solid'}"`);
  html = html.replace(/<svg class="logo"[\s\S]*?<\/svg>/g, pen('mark', ''));

  html = html.replace(/<a class="list__link"[\s\S]*?<\/a>/g, (row) => {
    const text = (c) => (row.match(new RegExp(`class="${c}">([^<]*)<`)) || [])[1] || '';
    const source = text('list__source'), cooks = (row.match(/<span class="list__cooks">[\s\S]*?<\/span>[^<]*<\/span>|<span class="list__cooks">[^<]*<\/span>/) || [''])[0];
    const small = [text('list__spaces'), source !== 'No link' && source].filter(Boolean).join(' · ');
    return row.replace(/<span class="photo photo--thumb photo--none"[^>]*><\/span>/, thumb(text('list__title'), 'photo--thumb'))
      .replace(/<span class="list__meta">[\s\S]*<\/span>\s*<\/a>/, `<span class="list__meta">${cooks}<span class="list__spaces">${small}${stars(text('list__title'))}</span></span></a>`);
  });

  // Calendar rows: the cook's own photo
  html = html.replace(/(<li><a href="[^"]*\/cooks\/[^"]*">)(\s*<span class="cook-row">\s*<span>)([^<]*)(<\/span>\s*<span class="cook-row__meta"><span class="cook-row__space">)/g, (_, a, b, t, c) => a + thumb(t, 'photo--cook') + b + t + c);

  // A recipe's cooks: the date in words, on the line with who and how many stars
  html = html.replace(/<span class="cook-row">\s*<span>(\d+ [A-Z][a-z]+)<\/span>\s*<span class="cook-row__meta">/g, (_, d) => `<span class="cook-row cook-row--dated"><span class="cook-row__when">Cooked ${d}</span><span class="cook-row__meta">`);
  html = html.replace(/(<span class="cook-row__meta">(\w+)&nbsp;(?:(?!<\/li>)[\s\S])*?) <span class="cook-row__by">\2<\/span>/g, '$1');

  if (/^recipe(-|$)/.test(page)) html = html.replace(/<h1>([^<]*)<\/h1>/, (m, t) => (photo(t) ? `<img class="hero" src="${photo(t)}" alt="">` : '') + m);
  if (/^cook(-|$)/.test(page)) { const t = ((html.match(/<p class="byline">([^<·]*)/) || [])[1] || '').trim(); if (photo(t)) html = html.replace(/<h1/, `<img class="hero hero--cook" src="${photo(t)}" alt=""><h1`); }
  if (page === 'login') html = html.replace('<p class="brand">', pen('box', 'pen--page') + '<p class="brand">');
  if (page === 'discover') html = html.replace('<p class="lede">', pen('spoon', 'pen--page') + '<p class="lede">');
  if (page === 'search') html = html.replace(/<ul class="[^"]*list/, (m) => `<div class="find"><svg class="icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-linecap="round" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6.5"></circle><path d="M15.5 15.5L20 20"></path></svg><b>miso</b><svg class="icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-linecap="round" aria-hidden="true"><path d="M7 7l10 10M17 7L7 17"></path></svg></div><p class="find-note">2 recipes <span>Newest added</span></p>` + m);
  return html.replace(/class="(year__month[^"]*)"([^>]*aria-label="[A-Za-z]+ \d+, [1-9])/g, 'class="$1 year__month--cooked"$2');
};
