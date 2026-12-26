# Style

The look is "magazine, refined": white pages, serif titles and one green that means "tap" (#151). It will change as features show what works. Every part is on the parts page, `/dev/parts`, which runs only in development. Every colour is a named token in `web/src/tokens.css`. `make check` fails when any other stylesheet writes a raw colour, and when any stylesheet has a `box-shadow`, a rotation or a dark-mode rule.

## Colour jobs

- White, `--bg`: every page and list.
- Ink, `--text`: text and the drawings' lines.
- Grey, `--muted`: small print and the tabs you aren't on.
- Bottle green, `--accent`: buttons, links, where you are, the selected day, and the calendar's dots, one for each cook. The one main button per screen is the only solid block of it, darker under a pointer: `--accent-hover`.
- Three very pale greens: `--accent-soft` is behind what's chosen, like the space menu's current space, and "saved" messages. `--hover` is under a pointer, behind an outlined button other than Delete and behind a link that fills a box, like Edit, a day in the month or a menu's choice. A row underlines its name instead. `--no-photo` is behind the drawing on a recipe without a photo.
- Pale green, `--drawing-fill`: the fill of the logo and the other drawings.
- Butter, `--today`: today, and this month in the calendar's year.
- Pale butter, `--avatar`: avatars.
- Gold, `--star`, edged in `--star-edge`: stars. A star not given is a grey outline, `--line-strong`.
- Red, `--danger`: errors and delete. `--danger-soft` is behind an error, and behind Delete under a pointer.
- Soft greys: `--line` between rows, `--line-strong` around fields and in the arrow at a row's end.

## Fonts

- Andada Pro, `--font-read`, is for what you read: titles, dish names, dates and notes.
- Hanken Grotesk, `--font-use`, is for what you use: buttons, fields and small print. It's the default, so only what you read names a font. Dish names use it too in bylines and back links, which are small print and buttons, and in the computer's month grid, where they're 13px and the serif is harder to read. A date uses it when it's small print, like "Cooked 14 December" above the notes on a recipe's page.

## Drawings

Pen lines in ink, over one patch of pale green that sits a little off them. Screen readers skip them.

- The recipe box is the logo. It's small in the top bar, and larger, with more detail, above the title on Log in, Sign up and invite-only.
- A card and spoon is on Discover, above "Coming soon".
- A recipe never has one, except a pot in the pale green tile on Recipes, until a photo fills the tile. The pot, `--pot`, is lines alone, in a faint grey-green. It's only decoration, so it needn't reach 3:1.

## Layout

- Lists, notes and forms sit straight on the page, with nothing drawn around them. Their left edge lines up with the title.
- On a computer, Recipes is wider than a page you read, and its list runs in two columns, down the first and then the second.
- Nothing tilts, except lines inside a drawing.
- Nothing overlaps text or a tap target, except an open menu. It fades the page behind it, and a tap on the faded page closes it.

## Edges

A green or grey edge marks what you tap or type in. A paler one only separates. Nothing has a shadow. Each edge is a 1px token:

- `--edge-button`, green: buttons.
- `--edge-field`, grey: fields, menus, and small controls like checkboxes and "Not yet".
- `--hairline`, pale grey: the line between rows and notes, under a section label that heads them, above and below Recipes' list, under the top bar and over the tab bar. Also around messages, chips and the calendar's days.
- No edge: the main button, back links, Edit, photos, avatars, and the months of the calendar's year.

`make check` holds text to 4.5:1 contrast, and the edges of buttons, fields and stars to 3:1.

A field with an error has a 2px red edge. The selected day has a 2px bottle green one in the calendar's month, as the selected month has in its year, and only the fill in its week. A pressed button darkens and stays where it is.

## Rules

1. One solid green button per screen: "Log a cook" in the top bar, or Save on a form, where the top bar leaves "Log a cook" out. Every other button is white with a green edge, except Edit (rule 4), the stars you tap to rate, and a quiet link: underlined text, for something you may never do, like "Use today" under a date.
2. Corners are 6px, `--radius`, on buttons, fields, menus, messages and chips. They're 4px, `--radius-small`, on photos, checkboxes, a menu's choices and the months of the calendar's year. Avatars, stars, the calendar's Month and Week, and the butter behind today and this month are round. The calendar's selected day is square, like the grid it sits in.
3. A page under a parent page, such as a recipe under Recipes, starts with a back link to that parent, naming it. A cook opened from the calendar starts with a link back to its day instead. Pages the tab bar or top bar links to, like Recipes, Calendar, Discover and Settings, have none: the bars are always there, and a back link to one fixed page would point the wrong way for someone who came from another.
4. Changing what a page shows is one button at the top right, level with the back link: a pencil and "Edit". It opens one form with everything you can change there. When that's only your own part, it says so, like "Edit note". With nothing to change, there's no button. Never put one Edit beside another.
5. Text in fields is at least 16px, so iPhone doesn't zoom. Tap targets are at least 44px. The focus ring stays visible, and is blue (`--focus`) because green already marks buttons and where you are.
6. A field with an error has `aria-invalid="true"` and an `aria-describedby` that points to its message.
7. A new part goes on the parts page in the same change.
8. A page's title is ink, even when it's a link: 25px on a narrow phone, 28px on others and 32px on anything wider. Its buttons go at its right, like "Add recipe" or the calendar's arrows, except Edit (rule 4). On a phone, the calendar's switch and Today go below. On Recipes and Calendar, the space they're narrowed to sits under the title, in green with a chevron, and opens a menu. Someone in one space has no such line.
9. The calendar's title names what's on screen: a month, a week or a year. The arrows step it, so they sit beside it. Keep Today apart from them: with an arrow on each side, it reads as a day to step.
