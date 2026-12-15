Each variant is variants/<x>/style.css (plus any font files it bundles). The pages in pages/ are shared and must
not need changes to look right. Build with `python3 build.py <x>`, screenshot with `node shoot.js <x>`.

Tokens every variant defines on :root, so the specimen's swatches work:
--bg --surface --text --muted --border --accent --accent-text --danger --success --star

Dark mode pattern (the prototype bar can force a theme):
  :root { light tokens }
  @media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { dark tokens } }
  :root[data-theme="dark"] { dark tokens }

Round 2: a variant may also override the shared markup with its own copies:
variants/<x>/pages/<page>.html and variants/<x>/_topbar.html. Copies must keep the same content
(same recipes, text, fields, links) and stay accessible; they may rearrange it. The build falls back to the
shared pages/ for any page the variant doesn't copy. variants/<x>/PRINCIPLES.md holds the variant's rules.
