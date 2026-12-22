# Style

The look is prototype K, "Picnic on the fridge door". It is a starting point and will change as features show what works. Every part is on the parts page, `/dev/parts`, which runs only in development. Every colour, shadow and tilt is a named token in `web/src/tokens.css`. `make check` fails when any other stylesheet writes a raw colour, a shadow that isn't a `--shadow-` token, or an angle that isn't a `--tilt-` token, and when any stylesheet has a dark-mode rule.

## Colour jobs

- Fridge cream: the page. Notepaper: plates, cards, the top bar, and every button but one.
- Powder blue, speckled: the one main button per screen, cook dates and avatars.
- Camp green: where you are and what's done. Never a button.
- Tomato: section labels only.
- Enamel red: errors and delete.
- Ink: text, and the 2px rim on every piece. Walnut: muted text. Deep blue: links.
- Kitchen tan: tab and switch trays. Ember: stars. Sage: the second avatar.

## What bends the grid

- Only photos and star stamps lean, using the four `--tilt-` tokens by position: 1st, 5th… `--tilt-1`, 2nd `--tilt-2`, 3rd `--tilt-3`, 4th `--tilt-4`. A stamp leans the opposite way to its photo.
- A section label, a title plate or a stamp crosses the edge under it by `--overlap` (16px). Nothing overlaps text or a tap target.
- Plates stand on a 3px hard shadow and buttons on a 2px one, down and right. A tapped button moves into its shadow and the shadow goes. Fields, messages, labels, stamps and photos have none.

## Rules

1. One blue button per screen: "Log a cook" in the top bar, or Save on a form, where the top bar leaves "Log a cook" out. Every other button is a notepaper pill, except the stars you tap to rate and a quiet link: small, muted and underlined, for something you may never do, like editing your note.
2. Every piece has a rim and round corners: 24px for plates, 16px for messages, full pills for buttons and fields.
3. A page under a parent page, such as a recipe under Recipes, starts with a back link to that parent, naming it. Pages the tab bar or top bar links to, like Recipes, Calendar, Discover and Settings, have none: the bars are always there, and a back link to one fixed page would point the wrong way for someone who came from another.
4. Text in fields is at least 16px, so iPhone doesn't zoom. Tap targets are at least 44px. The focus ring stays visible.
5. A field with an error has `aria-invalid="true"` and an `aria-describedby` that points to its message.
6. A new part goes on the parts page in the same change.
