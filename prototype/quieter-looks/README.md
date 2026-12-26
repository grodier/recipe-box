# Quieter looks

Four looks to compare with the current one, after the marble and brass in `../elegant-kitchen` proved too showy. Nothing here ships: it's kept so a chosen look can be built from it.

| Look | Folder | What it is | Fonts (npm, `@fontsource-variable`) |
|---|---|---|---|
| 1. Farmhouse magazine | `magazine` | White, serif dish names, dates down the margin in rhubarb, one drawing on a recipe's page | Andada Pro, Hanken Grotesk |
| 2. Pen drawings | `drawings` | An ingredient drawing for every recipe, everything else plain | Ysabeau Office |
| 3. Painted kitchen | `painted` | Pale green page, a paint colour kept by each recipe | Vollkorn, Cabin |
| 4. Index card | `card` | Today's look without the tan: one tomato line under each title, tea towels for missing photos | Nunito, Nunito Sans (the app's own) |

In each folder, `style.css` loads after the app's own stylesheet and expects its fonts in `f/`. `template.cjs` changes the saved HTML of a page the way the templates would need to. `magazine` also uses `drawings/drawings.json`.

`also-tried` holds the stylesheets of four looks that were set aside.

What each needs before it can be built:

- All four: move the colours into `web/src/tokens.css` and rewrite the rules in `docs/knowledge/STYLE.md` they break.
- Farmhouse magazine: a date prints once for dishes cooked the same day, so Recipes would be sorted by last cooked. Today it's sorted by date added.
- Farmhouse magazine and Pen drawings: a way to choose a recipe's drawing. The prototype matches words in the title.
- Painted kitchen: a colour stored with each recipe, and given to its calendar entries. The prototype assigns colours by list order.
