# E: Enamelware

Cream enamel plates and speckled blue pots with dark rims, set out on a tan wooden table. At night the plates turn black with cream rims, on a dark walnut table.

## Palette (light / dark)

- **Table** #e2cfaf / #15110d: the page ground, with a faint wood grain.
- **Cream enamel** #fbf6ea / **Black enamel** #262320: plates (cards, lists, forms, the month, the top bar).
- **Rim** #1f2731 / #e3d6bb: the 2px edge on every piece. Rim ink is also the light-mode text.
- **Text** #1f2731 / #f4ecda. **Walnut** #5c4f40 / **Oatmeal** #c5b9a2: muted text, hints.
- **Powder blue** #a7cbe6 (both themes): the main colour. Filled buttons, cook date bands, calendar cooks, avatars. Always speckled, always dark text on it.
- **Deep blue** #2b5a80 / powder blue: text links.
- **Camp green** #3d6b45 / **Sage** #93c79b: "you are here" and "done". Current tab, today, ticked boxes, saved.
- **Ember** #c96d0c / #f2a73b: stars only.
- **Enamel red** #9e2f1d / #f39a85: errors and delete.

## Type

Headings, buttons, labels and recipe titles use `ui-rounded` (SF Pro Rounded on iPhone), weight 800. Other devices get bundled Nunito (38 KB, latin), which iPhones never download. Body text, meta text and inputs use `system-ui`. Sizes: 12, 14, 16, 18, 22, 28, 34.

## Rules

1. Anything you can tap, and anything that holds content, has a 2px rim: plates, buttons, inputs, photos, chips, avatars. Headings and running text sit on the table without one.
2. Never a square corner. Plates 24px, photos 16px, thumbs 10px, tiny pieces (checkboxes, calendar cooks) 6px. Buttons, chips and one-line inputs are full pills.
3. One blue button per screen, for the main action. Every other button is a cream pill with a rim.
4. Green only marks where you are or what's done. It's never a button.
5. Group things on plates, not with lines. A list, a form, one cook or the month each sit on one plate. Inside a plate, rows are split by a dashed soft line. Plates cast a 3px shadow on the table; buttons, gallery photos and star badges cast 2px.
6. No photo means an empty enamel plate on blue. Empty states use the same plate.

## Layout

- The box is a grid of photo cards: two across on a phone, three on a computer. Stars sit as a badge on the photo.
- On a recipe, the title card overlaps the bottom of the photo.
- Each cook gets a blue band with its date.
- The cook form and the login each sit on a single plate.
- Box and Calendar are a pill tray in the top bar.
