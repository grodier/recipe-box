# Style

The look is a starting point and is expected to change. See it all at `/dev/parts` (development only). Every colour, shadow and tilt lives in `web/src/tokens.css`; a test (`web/src/tokens.test.ts`) fails on a raw colour, a raw shadow or an off-token angle in any other stylesheet, and on a dark-mode rule.

## Colour jobs

- Powder blue: the main button, and nothing else that acts.
- Camp green: where you are, and what is done. Never a button.
- Tomato: section labels only.
- Enamel red: errors and delete.
- Notepaper: plates and every other button.
- Walnut: muted text. Deep blue: links.

## Shapes

- Every piece has a 2px ink rim. Plates have 24px corners; buttons and fields are pills.
- Plates and buttons stand on a hard shadow, down and right (3px, 2px). Tapped, a button moves down by its shadow and the shadow goes. Fields, messages and labels have no shadow.
- Tilt: only photos and star stamps lean, by the `--tilt-` tokens. Everything else sits straight.
- Overlap: a label, title plate or stamp crosses the edge under it by `--overlap`. Nothing covers text or another tap target.

## Rules

1. One blue button per screen. Every other button is a notepaper pill.
2. Pages below a main page start with a back link.
3. Inputs are 16px or larger, tap targets 44px or more, and the focus ring stays visible.
4. A field with an error carries `aria-invalid` and points to its message with `aria-describedby`.
5. Add a new part to the parts page in the same change.
