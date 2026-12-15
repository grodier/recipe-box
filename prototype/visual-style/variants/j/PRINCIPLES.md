# J: Fridge door

The page is a cream enamel fridge door with the household's cooking pinned to it: recipes on a shopping-list pad, photos under magnets, a taped note, the month on a wall calendar. At night it's a black enamel fridge. On a computer the column is the fridge itself, freezer door on top, standing in E's tan kitchen.

Why the door and not the tan table: things only look held up if the ground is a door. A cream door keeps E's warmth and leaves the blue button as the strongest blue on the page. A powder-blue door would swallow it.

## Palette (light / dark)

- **Fridge cream** #efe6d2 / **Black enamel** #1f1c19: the door (page ground), with a soft band of light across it.
- **Notepaper** #fffcf5 / #2b2723: everything pinned up: lists, cooks, forms, the month, notes.
- **Kitchen tan** #e2cfaf / #15110d: round the fridge on a computer, and the well of the tab and List/Grid trays.
- **Rim** #1f2731 / #e3d6bb: the 2px edge on every piece. **Text** #1f2731 / #f4ecda. **Walnut** #5c4f40 / #c5b9a2: muted text.
- **Powder blue** #a7cbe6, always speckled: the main button, pad bindings, cook date bands, the calendar header, calendar cooks, avatars. **Deep blue** #2b5a80 / #a7cbe6: links.
- **Camp green** #3d6b45 / #93c79b: where you are (tab, List/Grid choice, today) and done. Never a button.
- **Ember** #c96d0c / #f2a73b: stars only. **Enamel red** #9e2f1d / #f39a85: errors and delete.
- Magnets only: powder blue, **Sage** #a9cf9f / #93c79b, **Tomato** #e8826a. The colour means nothing; it rotates. Tape is see-through tan. Photo prints have a white edge, #fffefa / #d9cdb4.

## Type

As E: `ui-rounded` 800 (SF Pro Rounded; bundled Nunito, 38 KB, where it's missing) for headings, titles, buttons, labels and notes. `system-ui` for body, meta and inputs. Sizes 12, 14, 16, 18, 22, 28, 34.

## Rules

1. Every piece has the 2px rim and no square corners. Paper 16px, prints 8px, thumbs and notes 10px, buttons and fields full pills.
2. Each paper has one holder: a magnet (24px rimmed dome, half over its top edge) or, for a note, one strip of tape. Each photo in a row gets its own 18px magnet. Buttons, fields, messages and headings are never pinned.
3. Tilt only decoration, 1–3°: photo prints (alternate −2°, 1.5°, 2.5°, −1°; heroes 1–1.5°), notes 1.5°, tape and the login name sign 2–3°. Anything you tap, and any paper with something tappable on it, stays straight and lines up.
4. Layering: a paper may lie over a photo (the recipe sheet over its hero's bottom, a grid card under its print), and badges and magnets may cross an edge. Overlap at most 48px; never cover text or a tap target.
5. One blue button per screen, and it is the fridge magnet: glossy, with a thick dark edge under it. Other buttons are flat notepaper pills.
6. Pinned things need room: leave 24px above anything a magnet holds.

## Box: list and grid

- **List** (default): one shopping-list pad with a blue binding and ruled lines. Each row has a small straight thumb, the title, then source and times cooked, with stars right-aligned in one column. The whole row is the tap target.
- **Grid**: the same recipes as snapshots, two across on a phone, three on a computer. Each is a straight card you tap, with its print tilted and magneted over the top and the stars as a badge on the print's corner.
