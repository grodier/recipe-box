# Style

The look is prototype K, "Picnic on the fridge door". It is a starting point and will change as features show what works. Every part is on the parts page, `/dev/parts`, which runs only in development. Every colour and tilt is a named token in `web/src/tokens.css`. `make check` fails when any other stylesheet writes a raw colour, a `box-shadow`, or an angle that isn't a `--tilt-` token, and when any stylesheet has a dark-mode rule.

## Colour jobs

- Fridge cream: the page. Notepaper: plates, lists, cards, the photo tray, the top bar and tab bar, buttons (rule 1), and the marked choice in the calendar's Month | Week switch.
- Powder blue, speckled: the one main button per screen, cook dates and avatars. A paler one is behind the calendar's dish names.
- Camp green: where you are, the calendar's selected day and month, the space menu's current space, and what's done. Never a button.
- Tomato: the logo's lid only.
- Enamel red: errors and delete.
- Ink: text, the edge of the blue button and avatars, and what marks today and this month on the calendar. Walnut: muted text, and the edge of other buttons, fields and small controls. Deep blue: links outside titles, and the calendar's dots, one for each cook.
- Kitchen tan: the tray of the Month | Week switch. Ember: stars. Sage: the second avatar.

## What bends the grid

- Only photos and star stamps lean, using the four `--tilt-` tokens by position: 1st, 5th… `--tilt-1`, 2nd `--tilt-2`, 3rd `--tilt-3`, 4th `--tilt-4`. A stamp leans the opposite way to its photo.
- Nothing overlaps text or a tap target, except an open menu. It fades the page behind it, and a tap on the faded page closes it.

## Edges

A walnut or ink edge marks what you tap or type in, and avatars. A tan one only separates. Nothing has a shadow. Each edge is a 1px token:

- `--edge`, walnut: buttons, back links, menus, fields, and small controls like checkboxes and "Not yet".
- `--edge-strong`, ink: the blue button and avatars.
- `--edge-soft`, a greyer tan than the switch's tray: the line under the top bar and over the tab bar, messages, chips and photos.
- No edge: plates, lists, cards, the photo tray, the tray of the Month | Week switch, the tab bar's marked tab, and the months of the calendar's year. Their colour sets them apart.

A field with an error has a 2px enamel red edge. The selected day has a 2px camp green one in the calendar's month, as the selected month has in its year, and only the fill in its week. A pressed button darkens and stays where it is. A section label is a plain heading above its plate.

## Rules

1. One blue button per screen: "Log a cook" in the top bar, or Save on a form, where the top bar leaves "Log a cook" out. Every other button is a notepaper pill, except the stars you tap to rate and a quiet link: small, muted and underlined, for something you may never do, like "Use today" under a date.
2. Every piece has round corners: 24px for plates, 16px for messages, menus and the calendar's month and week, 10px for the months of its year, full pills for buttons and fields. The calendar's selected day is square, like the grid it sits in.
3. A page under a parent page, such as a recipe under Recipes, starts with a back link to that parent, naming it. A cook opened from the calendar starts with a link back to its day instead. Pages the tab bar or top bar links to, like Recipes, Calendar, Discover and Settings, have none: the bars are always there, and a back link to one fixed page would point the wrong way for someone who came from another.
4. Changing what a page shows is one button at the top right, level with the back link: a pencil and "Edit". It opens one form with everything you can change there. When that's only your own part, it says so, like "Edit note". With nothing to change, there's no button. Never put one Edit beside another.
5. Text in fields is at least 16px, so iPhone doesn't zoom. Tap targets are at least 44px. The focus ring stays visible.
6. A field with an error has `aria-invalid="true"` and an `aria-describedby` that points to its message.
7. A new part goes on the parts page in the same change.
8. A page's title is ink, even when it's a link: 25px on a narrow phone, 28px on others and 34px on anything wider. Its buttons go at its right, like "Add recipe" or the calendar's arrows, except Edit (rule 4). On a phone, the calendar's switch and Today go below. On Recipes and Calendar, the space they're narrowed to sits under the title, in deep blue with a chevron, and opens a menu. Someone in one space has no such line.
9. The calendar's title names what's on screen: a month, a week or a year. The arrows step it, so they sit beside it. Keep Today apart from them: with an arrow on each side, it reads as a day to step.
