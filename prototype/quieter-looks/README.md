# Quieter looks

Four looks to compare with the current one, after the marble and brass in `../elegant-kitchen` proved too showy. Nothing here ships: it's kept so a chosen look can be built from it.

| Look | Folder | What it is | Fonts (npm, `@fontsource-variable`) |
|---|---|---|---|
| 1. Farmhouse magazine | `magazine` | White, serif dish names, dates down the margin in rhubarb, one drawing on a recipe's page | Andada Pro, Hanken Grotesk |
| 2. Pen drawings | `drawings` | An ingredient drawing for every recipe, everything else plain | Ysabeau Office |
| 3. Painted kitchen | `painted` | Pale green page, a paint colour kept by each recipe | Vollkorn, Cabin |
| 4. Index card | `card` | Today's look without the tan: one tomato line under each title, tea towels for missing photos | Nunito, Nunito Sans (the app's own) |

## Chosen so far: the magazine, refined

`magazine-refined` is the magazine look after George's feedback. It supersedes `magazine`.

- Each recipe row has a photo. The dates down the margin are gone, so search, sort and repeat cooks don't break the list.
- The logo is a pen-drawn recipe box. `logos.json` also holds three alternatives. The same pen draws the pictures on Log in and Discover.
- `data-accent` on `<html>` switches the accent: `green`, `blue`, `fig` or `tomato`. It colours the current tab, cooked days, the selected day and the logo. (`marigold` is there too, but it turns brown at a readable depth.)
- `photos/` isn't here. The prototype used stand-ins that can't go in a public repository; without them every recipe shows its no-photo tile.

## The four looks

In each folder, `style.css` loads after the app's own stylesheet and expects its fonts in `f/`. `template.cjs` changes the saved HTML of a page the way the templates would need to. `magazine` also uses `drawings/drawings.json`.

`also-tried` holds the stylesheets of four looks that were set aside.

What each needs before it can be built:

- All four: move the colours into `web/src/tokens.css` and rewrite the rules in `docs/knowledge/STYLE.md` they break.
- Farmhouse magazine: a date prints once for dishes cooked the same day, so Recipes would be sorted by last cooked. Today it's sorted by date added.
- Farmhouse magazine and Pen drawings: a way to choose a recipe's drawing. The prototype matches words in the title.
- Painted kitchen: a colour stored with each recipe, and given to its calendar entries. The prototype assigns colours by list order.
