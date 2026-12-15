# Round 2 brief (shared by every round-2 variant)

The app: Recipe box, a household's shared log of what it cooked, what it changed, and how each person liked it.
Used mostly in iPhone Safari saved to the home screen (full-screen), also on a computer.

Round 1 picked variant A ("Kitchen notebook", variants/a/style.css) as the starting point. The owner's notes:
- A is simple, which they like, but "a little too formulaic in some ways".
- Variant B looked too much like a default iPhone app. Avoid that.
- Wanted colours: tans, greens, light blues and dark blacks, with some accents.
- Wanted feel: comforting and cozy, and easy to get around.
- They want visual guidance (a design system: palette, type, spacing, layout rules, signature
  touches), not feature decisions. Do not add features, buttons or fields. Do not redesign the calendar:
  keep it a month grid and just apply your style to it; its design is decided later.

What to make: variants/<x>/style.css, and if your layout needs different markup, your own copies of pages
in variants/<x>/pages/ and variants/<x>/_topbar.html (see variants/README.md). Copies keep the same content
(same recipes, text, fields and links) and stay accessible (labels, landmarks, aria-current, alt text).
Rearranging is welcome: where the navigation sits, list rows vs cards vs grids, how a page head is laid out,
how cooks and reactions are grouped.

Also write variants/<x>/PRINCIPLES.md: the palette as named colours (e.g. "Oat #e9dcc4") with each one's job,
the type choices, and 4–6 short rules a later page would follow ("one filled button per screen", "photos
always rounded 12px", ...). This is the visual guidance the owner will read; keep it under 40 lines.

Rules (unchanged from round 1):
- Plain CSS, no framework. Define the README's colour tokens plus named spacing, radius and type tokens.
- Light and dark mode via the README pattern; both must feel cozy (dark is the same idea at night).
- Body and muted text at least 4.5:1 contrast on their backgrounds in both themes; check with a script and report.
- Inputs 16px+, tap targets 44px+, visible focus, env(safe-area-inset-*) padding for full-screen.
- Fits 390px wide with nothing overflowing; centred column on desktop that still looks intentional.
- Fonts: prefer fonts already on iPhone (ui-serif = New York, ui-rounded = SF Pro Rounded, system-ui = SF).
  At most one bundled font, only if it carries the look: self-hosted woff2 from npm @fontsource
  (registry.npmjs.org is reachable), latin only, report KB. Note the screenshot browser lacks Apple fonts,
  so a `ui-rounded`/`ui-serif` stack falls back in screenshots; a bundled fallback listed after it only
  downloads where the Apple font is missing.
- Placeholder food pictures are ../img/food1-6.svg; keep using them.

Build: `python3 build.py <x>`. Screenshots: `node shoot.js <x>` writes shots/<x>/<page>-<phone|desktop>-<light|dark>.png.
Look at the phone shots in both themes with the Read tool and fix what looks wrong; iterate at least twice.
Work only inside variants/<x>/. Other agents work in other variant folders at the same time. Don't edit
build.py, shoot.js, pages/ or other variants. Don't commit or push.

Reply in at most 200 words: the palette (named, hex, light and dark), fonts (and KB if bundled), the layout
moves you made, contrast ratios measured, and anything that fought you.
