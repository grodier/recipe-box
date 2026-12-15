# I: Picnic

E's enamel set out on a plank picnic table. Every piece is printed like a sticker: a dark rim with a hard shadow in the rim colour. Labels, snapshots and stamps are laid over the plates a little crooked; anything you tap sits straight.

## Palette (light / dark)

- **Table** #e2cfaf / #15110d: the page ground, planks with a seam every 144px.
- **Cream enamel** #fbf6ea / **Black enamel** #262320: plates (lists, cards, forms, the photo tray, the month, the top bar).
- **Rim** #1f2731 / #e3d6bb: the 2px edge on every piece. **Sticker shadow** #1f2731 / #8c8170: the rim colour, dimmed at night so it doesn't glare.
- **Text** #1f2731 / #f4ecda. **Walnut** #5c4f40 / **Oatmeal** #c5b9a2: muted text, hints. **Deep blue** #2b5a80 / powder blue: text links.
- **Powder blue** #a7cbe6 (both): the main button, cook date bands, calendar cooks, avatars. Always speckled, dark text on it.
- **Butter** #f3d98e / #ecd08a (new): section labels and the login brand, nothing else.
- **Camp green** #3d6b45 / **Sage** #93c79b: where you are and what's done. Current tab, current view, today, ticked boxes.
- **Ember** #c96d0c / #f2a73b: stars only. **Enamel red** #9e2f1d / #f39a85: errors and delete.

## Type

Headings, labels, buttons and recipe titles use `ui-rounded` (SF Pro Rounded) at weight 800; other devices get bundled Nunito (38 KB, latin). Body, meta and inputs use `system-ui`. Sizes 12, 14, 16, 18, 22, 28, 34.

## Rules

1. Anything that holds content or can be tapped has a 2px rim. Plates and the blue button cast a 3px hard shadow down and right; other buttons, snapshots, stamps and labels cast 2px; fields, alerts and trays cast none.
2. Tapping presses a piece flat: it moves 2px down and right, and its shadow shrinks to 1px.
3. One blue button per screen. Every other button is a cream pill.
4. Green only marks where you are or what's done. It's never a button.
5. Never a square corner: plates 24px, big photos 16px, thumbs and labels 10px, buttons and fields full pills. Labels are rectangles so they never read as buttons.

## Tilt and layering

- Only snapshots, stamps and labels tilt, and only to −2°, 1.5°, −1° or 2.5°. Pick the angle by position (nth-child) so neighbours differ and the pattern repeats; never at random. Rows, cards, buttons, tabs, fields and body text stay straight and line up.
- Allowed overlaps: a section label over the top edge of the plate below (14px; that plate's top padding grows to match); a snapshot past the left edge of its list plate or the top of its grid card (12px); a stars stamp across a corner; the title plate over the foot of the recipe photo (48px); each cook card over the one before (12px, every second card nudged 6px right).
- An overlap never covers text or another tap target, and never reaches the screen edge.

## Layout

- Box list (default): one plate, rows split by dashed lines, snapshots tucked past the left edge, title and source left, stars in a right-aligned column so the star glyphs line up.
- Box grid: the same items as separate cards, two across on a phone, three on a computer. Each snapshot hangs over its card's top; the stars stamp sits across the top-right corner.
- The List/Grid switch and Box/Calendar share one tray style; the current choice is green.
- Recipe: a tilted snapshot, the title plate over its foot with the stars stamp on the corner, photos on a tray, cooks as a small stack.
