# H: Tidy enamel

E's cream enamel plates, dark rims and speckled blue on a tan table, laid out to scan fast. Two photos tilt and two things overlap; everything else sits straight.

## Palette (light / dark), unchanged from E

- **Table** #e2cfaf / #15110d: the page ground, faint wood grain.
- **Cream enamel** #fbf6ea / **Black enamel** #262320: plates (lists, cards, forms, the month, the top bar).
- **Rim** #1f2731 / #e3d6bb: the 2px edge on every piece. **Text** #1f2731 / #f4ecda.
- **Walnut** #5c4f40 / **Oatmeal** #c5b9a2: muted text: sources, dates, hints.
- **Powder blue** #a7cbe6: the one main button, cook date bands, calendar cooks, avatars. Always speckled, dark text.
- **Deep blue** #2b5a80 / #a7cbe6: text links. **Pale blue** #dcebf6 / #1f2c36: a pressed row.
- **Camp green** #3d6b45 / **Sage** #93c79b: the chosen pill in a tray (Box/Calendar, List/Grid), today, ticked.
- **Ember** #c96d0c / #f2a73b: stars only. **Enamel red** #9e2f1d / #f39a85: errors and delete.

## Type

`ui-rounded` (SF Pro Rounded) weight 800 for headings, buttons, labels and recipe titles; bundled Nunito (38 KB) only where it's missing. `system-ui` for body, meta and inputs. Sizes 12, 14, 16, 17, 18, 22, 28, 34.

## Tilt and layering

- **Tilt** only the recipe hero (-1.5°) and recipe gallery photos (alternating, 1° to 2° either way). Never more than 2°.
- Nothing you tap tilts: buttons, tabs, fields, list rows, grid cards and their photos sit straight and line up.
- **Overlap** in two places only, always a straight rimmed piece on top of a photo: the recipe title plate covers the bottom 48px of the hero, and in the grid the stars badge sits half over the photo's bottom-right corner.

## Rules

1. Anything you can tap, and anything that holds content, has a 2px rim. Never a square corner: plates 24px, photos 16px, thumbs 10px, buttons and chips full pills.
2. One blue button per screen. Every other button is a cream pill with a rim.
3. Green marks where you are or what's chosen. It's never a button.
4. A list is one plate with rows split by a soft dashed line, not a stack of separate strips.
5. Every list row has three fixed columns: photo, words, stars. Stars sit on the title's line, right-aligned, so they line up down the list.
6. A count the reader acts on ("cooked 3 times") is in text colour; where it came from and when are muted.

## The box: list and grid

- **List** (the default): one cream plate. Each row: 52px rimmed photo, then title, source, and "cooked N times · date" on its own lines, then stars. The whole row is the link.
- **Grid**: the same items as photo cards, two across on a phone, three on a computer. Square photo, stars badge over its corner, title (up to 3 lines), then source, times cooked and date on separate lines.
- The List/Grid switch is a pill tray like the top bar's, under the search on a phone and beside it on a computer.
