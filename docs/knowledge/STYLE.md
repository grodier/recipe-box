# Style

The look is "magazine, refined": white pages, serif titles and one green that means "tap" (#151). It will change as features show what works. Every part is on the parts page, `/dev/parts`, which runs only in development. Every colour is a named token in `web/src/tokens.css`. `make check` fails when any other stylesheet writes a raw colour, and when any stylesheet has a `box-shadow`, a rotation or a dark-mode rule.

## Colour jobs

- White, `--bg`: every page and list.
- Ink, `--text`: text and the drawings' lines.
- Grey, `--muted`: small print, the tabs you aren't on, the calendar's future days, and days outside its month unless you cooked on them.
- Bottle green, `--accent`: buttons, links, where you are, the days and months you cooked, and the selected day. A day you cooked also has a dot for each cook on a phone, with a count past three, and its dishes' names on a computer, so colour is never the only sign. The one main button per screen is the only solid block of it besides the selected day's circle, and is darker under a pointer: `--accent-hover`.
- Three very pale greens: `--accent-soft` is behind what's chosen, like the space menu's current space, and "saved" messages. `--hover` is under a pointer, behind an outlined button other than Delete and behind a link that fills a box, like Edit, the calendar's arrows, a day in the month or a menu's choice. A row, a month in the calendar's year, and the calendar's Month and Week underline their words instead. `--no-photo` is behind the drawing on a recipe without a photo.
- Pale green, `--drawing-fill`: the fill of the logo and the other drawings.
- Butter, `--today`: today, and this month in the calendar's year.
- Pale butter, `--avatar`: avatars.
- Gold, `--star`, edged in `--star-edge`: stars. A star not given is a grey outline, `--line-strong`.
- Red, `--danger`: errors and delete. `--danger-soft` is behind an error, and behind Delete under a pointer.
- Soft greys: `--line` between rows, `--line-strong` around fields and in the arrow at a row's end.

## Fonts

- Andada Pro, `--font-read`, is for what you read: titles, dish names, ingredients, steps, dates and notes.
- Hanken Grotesk, `--font-use`, is for what you use: buttons, fields and small print. It's the default, so only what you read names a font. Dish names use it too in bylines and back links, which are small print and buttons, and in the computer's month grid, where they're 13px and the serif is harder to read. A date uses it when it's small print, like "Cooked 14 December" above the notes on a recipe's page.

## Drawings

Pen lines in ink, over one patch of pale green that sits a little off them. Screen readers skip them.

- The recipe box is the logo. It's small in the top bar, and larger, with more detail, above the title on Log in, Sign up and invite-only. The browser tab's icon, `web/public/favicon.svg`, is a plain version on a green tile, because pen lines blur at 16px. `favicon.png` is the same picture, for browsers that skip SVG icons.
- A card and spoon is on Discover, above "Coming soon".
- The recipe box with no cards in it is above the title on an error page, like Page not found.
- A recipe never has one, except a pot in the pale green tile on Recipes, until a photo fills the tile. Until there are cook photos, that's the picture from the recipe's link. The pot, `--pot`, is lines alone, in a faint grey-green. It's only decoration, so it needn't reach 3:1.

## Layout

- Lists, notes and forms sit straight on the page, with nothing drawn around them. Their left edge lines up with the title.
- On a computer, Recipes is wider than a page you read, and its list runs in two columns, down the first and then the second.
- A recipe's photo opens its page, above the title: full width on a phone, and a square at the right on a computer.
- Nothing tilts, except lines inside a drawing.
- Nothing overlaps text or a tap target, except an open menu. It fades the page behind it, and a tap on the faded page closes it.

## Edges

A green or grey edge marks what you tap or type in. A paler one only separates. Nothing has a shadow. Each edge is a 1px token:

- `--edge-button`, green: buttons.
- `--edge-field`, grey: fields, menus, and small controls like checkboxes and "Not yet".
- `--hairline`, pale grey: the line between rows and notes, under a section label that heads them, above and below Recipes' list, under the top bar and over the tab bar. Also around messages and chips, above and below each week of the calendar's month, and above each month of its year.
- No edge: the main button, back links, Edit, photos, avatars, and the calendar's arrows.

`make check` holds text to 4.5:1 contrast, and the edges of buttons, fields and stars to 3:1.

A field with an error has a 2px red edge. A 2px bottle green line is under the tab you're on in a computer's top bar, under the Month or Week you're on, and above the selected month in the calendar's year. A pressed button darkens and stays where it is.

## Rules

1. One solid green button per screen: "Log a cook" in the top bar, or Save on a form, where the top bar leaves "Log a cook" out. Every other button is white with a green edge, except Edit (rule 4), the calendar's arrows, a link that adds something, like "Add a note" (a plus and green words), the stars you tap to rate, and a quiet link: underlined text, for something you may never do, like "Use today" under a date.
2. Corners are 6px, `--radius`, on buttons, fields, menus, messages, chips and the butter behind this month. They're 4px, `--radius-small`, on photos, checkboxes and a menu's choices. Avatars, stars, today and the selected day are round.
3. A page under a parent page, such as a recipe under Recipes, starts with a back link to that parent, naming it. A cook opened from the calendar starts with a link back to its day instead. Pages the tab bar or top bar links to, like Recipes, Calendar, Discover and Settings, have none: the bars are always there, and a back link to one fixed page would point the wrong way for someone who came from another.
4. Changing what a page shows is one button at the top right, level with the back link: a pencil and "Edit". It opens one form with everything you can change there. When that's only your own part, it says so, like "Edit note". With nothing to change, there's no button. Never put one Edit beside another.
5. Text in fields is at least 16px, so iPhone doesn't zoom. Tap targets are at least 44px. The focus ring stays visible, and is blue (`--focus`) because green already marks buttons and where you are.
6. A field with an error has `aria-invalid="true"` and an `aria-describedby` that points to its message.
7. A new part goes on the parts page in the same change.
8. A page's title is ink, even when it's a link: 25px on a narrow phone, 28px on others and 32px on anything wider. Its buttons go at its right, like "Add recipe" or the calendar's arrows, except Edit (rule 4). On a phone, the calendar's switch and Today go below. On Recipes and Calendar, the space they're narrowed to sits under the title, in green with a chevron, and opens a menu. Someone in one space has no such line.
9. In the calendar's month and week, the selected day is a green circle with a white number, and today a butter one with an ink number. When today is selected, it stays butter and gets a 2px green ring.
10. The calendar's title names what's on screen: a month, a week or a year. The arrows step it, so they sit beside it. Keep Today apart from them: with an arrow on each side, it reads as a day to step.
