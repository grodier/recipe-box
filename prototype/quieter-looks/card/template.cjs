// Markup changes: a flat logo, and two-line recipe rows.
const LOGO = `<svg class="logo" viewBox="0 0 32 32" width="32" height="32" aria-hidden="true">
  <rect class="logo__card" x="6.5" y="4.5" width="19" height="14" rx="1.5"></rect>
  <path class="logo__rule" d="M6.5 9h19"></path>
  <path class="logo__box" d="M3 14h26v11.5a3 3 0 0 1-3 3H6a3 3 0 0 1-3-3z"></path>
  <rect class="logo__label" x="12.5" y="19" width="7" height="4" rx="1"></rect>
</svg>`;
module.exports = html => html
  .replace(/<svg class="logo"[\s\S]*?<\/svg>/g, LOGO)
  .replace('<p class="brand">', `<p class="brand">${LOGO}`)
  .replace(/<a class="list__link" href="([^"]*)">([\s\S]*?)<\/a>/g, (row, href, body) => {
    const get = c => (body.match(new RegExp(`<span class="${c}">((?:<span[^>]*>[^<]*</span>|[^<])*)</span>`)) || [])[1]?.trim();
    const source = get('list__source'), cooks = get('list__cooks'), spaces = get('list__spaces');
    const bits = [cooks && ['cooks', cooks], source && source !== 'No link' && ['source', source], spaces && ['spaces', spaces]].filter(Boolean);
    if (!bits.length) return row;
    body = body.replace(/<span class="list__meta">[\s\S]*$/, `<span class="list__meta">${bits.map(([c, t]) => `<span class="list__${c}">${t}</span>`).join(' ')}</span>\n      `);
    return `<a class="list__link" href="${href}">${body}</a>`;
  });
