// Turns a saved page into a new look: adds its stylesheets and the few template changes the look needs.
const LOGO = `<svg class="logo" viewBox="0 0 40 40" width="40" height="40" aria-hidden="true"><defs><linearGradient id="brass" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#a98543"/><stop offset=".35" stop-color="#ecdcae"/><stop offset=".6" stop-color="#c6a463"/><stop offset="1" stop-color="#a07c3d"/></linearGradient></defs>
<path class="logo__card" d="M8 17V7h9l2-3h13v13z"/><path class="logo__line" d="M12 12h16" stroke-width="1.5"/><rect class="logo__box" x="4" y="16" width="32" height="20" rx="1"/><rect class="logo__label" x="13" y="21.5" width="14" height="7" stroke-width="1.5"/></svg>`;
module.exports = (html, v) => {
  html = html.replace(/<svg class="logo"[\s\S]*?<\/svg>/g, LOGO);
  html = html.replace(/(<span class="photo photo--thumb photo--none")( aria-hidden="true"><\/span>\s*<span class="list__title">)(.)/g, '$1 data-letter="$3"$2$3');
  // D and friends: everything above the first list, plate or section sits in one header.
  html = html.replace(/<main>([\s\S]*?)(<ul class="list|<div class="calendar">|<ul class="plate|<form class="plate|<h2 class="section-label|<section|<div class="plate)/, '<main><div class="hero">$1</div>$2');
  if (!html.includes('class="hero"')) html = html.replace(/<main>([\s\S]*?)<\/main>/, '<main><div class="hero">$1</div></main>');
  const links = ['common', v].map(f => `<link rel="stylesheet" href="/v/${f}.css">`).join('');
  return html.replace('</head>', `${links}</head>`).replace(/<body class="/, `<body class="v-${v} `);
};
