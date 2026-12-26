# Elegant kitchen prototypes

Three looks to compare with the current one. Nothing here ships: it's kept so a chosen look can be built from it.

| Look | Stylesheet | What it is | Fonts (npm, `@fontsource`) |
|---|---|---|---|
| 1. White marble | `css/marble.css` | Marble page, black bars, green for where you are | Bodoni Moda, Hanken Grotesk |
| 2. Green cabinet | `css/cabinet.css` | Dark green page, marble slabs, brass monograms | Marcellus, Gilda Display (figures only), Figtree |
| 3. Green slab | `css/slab.css` | Green marble behind each title, white below | Hanken Grotesk |

Each loads after the app's own stylesheet and `css/common.css`, which holds the brass, the square corners and the plain stars.

`templates.cjs` lists the template changes they need: a new logo, a wrapper round each page's title area, and the recipe's first letter on an empty photo.

`python3 marble.py calacatta 21` draws a seamless marble tile (also `nero 7`, `verde 12`). It needs numpy and Pillow, and a `stone/` folder to write to.

Before building one: move its colours into `web/src/tokens.css`, and rewrite the rules in `docs/knowledge/STYLE.md` that it breaks, such as "nothing has a shadow" and "every piece has round corners".
