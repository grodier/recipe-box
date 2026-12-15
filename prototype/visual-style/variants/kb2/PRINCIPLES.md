# K: Picnic on the fridge door

I's sticker-printed enamel in J's colours, with H's list. Every piece has a dark rim. Plates and buttons stand on a hard shadow and press flat when tapped. Photos and stars stamps lean a little; everything else sits straight.

## Palette (light / dark)

- **Fridge cream** #efe6d2 / #1f1c19: the page ground. **Notepaper** #fffcf5 / #2b2723: plates, cards, the top bar.
- **Kitchen tan** #e2cfaf / #15110d: the well of the tab and List/Grid trays, and round the column on a computer.
- **Ink** #1f2731 / #f4ecda: text. **Rim** #1f2731 / #e3d6bb: the 2px edge on every piece. **Walnut** #5c4f40 / #c5b9a2: muted text.
- **Powder blue** #a7cbe6, speckled: the main button, cook date bands, calendar cooks, avatars. **Deep blue** #2b5a80 / #a7cbe6: links.
- **Camp green** #3d6b45 / #93c79b: where you are (tab, List/Grid choice, today) and what's ticked. Never a button.
- **Tomato** #e8826a, ink text: every section label and the login name, nothing else. **Sage** #a9cf9f / #93c79b: the second avatar.
- **Ember** #c96d0c / #f2a73b: stars. **Enamel red** #9e2f1d / #f39a85: errors and delete.
- **Shadow** #1f2731 / #8c8170: the sticker shadow (the rim, dimmed at night). **Photo edge** #fffefa / #d9cdb4.

## Type

`ui-rounded` 800 (SF Pro Rounded; bundled Nunito, 38 KB, only where it's missing) for headings, labels, buttons and recipe titles. `system-ui` for body, meta and inputs. Sizes 12, 14, 16, 17, 18, 22, 28, 34.

## Tilt, overlap and shadow: the only tokens that bend the grid

- **Tilt**: `--tilt-1` −1.5°, `--tilt-2` 0.75°, `--tilt-3` −0.75°, `--tilt-4` 1.5°. Only photos and stars stamps tilt. A photo takes its angle from its place in its list, grid or gallery: 1st, 5th… tilt-1; 2nd tilt-2; 3rd tilt-3; 4th tilt-4. The recipe hero uses tilt-3, the smallest step. A stamp leans the opposite way to the photo it belongs with. Labels, plates, cards, rows, buttons, tabs and fields are always 0°.
- **Overlap**: `--overlap` 16px, how far a layered piece crosses the edge under it. A section label reaches 16px into the top of its plate, and that plate's top padding grows by 16px. The title plate covers the hero's foot by 16px and sits 16px in from its sides. A stamp crosses the top-right corner of its title plate or grid photo by 16px. Nothing else overlaps: list rows stay inside their plate, cooks are separate cards 16px apart, and nothing ever covers text or another tap target.
- **Shadow**: `--shadow-plate` 3px and `--shadow-button` 2px, hard, down and right. Plates take the plate shadow: lists, cards, forms, notes, the photo tray, the month, grid cards. Buttons take the button shadow: main, secondary, delete, back, month arrows, file picker. Tapped, a piece moves down-right by its shadow and the shadow goes. Labels, stamps, photos, fields, trays and messages have none.

## Rules

1. Every piece has a 2px rim and no square corners: plates 24px, big photos and messages 16px, thumbs and labels 10px, buttons, fields and trays full pills.
2. One blue button per screen. Every other button is a notepaper pill.
3. Green means where you are or what's done; tomato means a section label. Neither is ever a button.
4. A section label sits on the top edge of a plate. Over a grid of separate cards it sits above them with the normal 12px gap.
5. A count the reader acts on ("cooked 3 times") is in ink; where it came from and when are muted.

## Box: list and grid

- **List** (default, from H): one plate, rows split by soft dashed lines. Each row: 52px photo; the title with its stars right-aligned on the same line; then the source, and "cooked N times · date". The whole row is the link.
- **Grid** (from I): the same recipes as separate cards, two across on a phone, three on a computer. Each card is a straight plate you tap; its photo sits inside, tilted by position, with the stars stamp across its top-right corner.
