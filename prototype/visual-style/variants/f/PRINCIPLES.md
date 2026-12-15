# F: Lamplight

A kitchen at night under one warm lamp. Dark mode is the main design; light mode is the same room in morning daylight.

## Palette

| Name | Dark | Light | Job |
|---|---|---|---|
| Night / Linen | #0e1310 | #eee5d3 | Page ground |
| Hearth / Paper | #171e1a | #f9f4ea | Inputs, the note, calendar days |
| Parchment / Ink | #ecdfc5 | #1a1e1b | Body text and titles |
| Tan / Walnut | #b0a487 | #5d5746 | Meta, hints, placeholders |
| Seam | #2b352f | #dacfb9 | Hairlines, outlines, the timeline line |
| Sage | #9cbb96 | #45664a | The filled button, timeline dots, first avatar |
| Sky | #a9cde3 | #255f82 | Links, chips, the current tab, ticked choices |
| Sky wash | #1c2b33 | #d6e6ef | Fill behind Sky things and calendar cooks |
| Lamp | #f0b55c | #a0650f | Stars, today, the newest cook, the glow |
| Ember | #f0907c | #a8362a | Errors and delete |

The glow is one radial gradient at the top of the page: amber at night, warm white by day. It costs nothing to draw.

## Type

- Iowan Old Style (on every iPhone and Mac; the Apple Books reading face) for dish names, headings, the note and what people said. It reads like a cookbook in your lap.
- SF Pro Rounded (`ui-rounded`) for everything you tap or scan: buttons, tabs, labels, meta, inputs. Soft edges suit the lamplight.
- No bundled font, so 0 KB. Screenshots fall back to Liberation Serif and Inter.
- Body text is 17px, meta 15px, list titles 19px, section headings 24px, page titles 38px.

## Rules

1. Lamp is light, not paint. Amber goes on stars and on at most one "now" thing per screen: today, the newest cook, the brand dot. Never on buttons or body text.
2. Sage means do, Sky means here. One filled Sage button per screen; the rest are outlined. Sky marks links, the current tab and anything selected.
3. Serif for what you'd read aloud, rounded for what you tap.
4. Records are not boxed. Cooks sit on a timeline (dot and line); recipes are roomy rows with a hairline between. Only the note and inputs get a filled panel.
5. Soft shapes. 14px corners on controls, thumbs and photos; 22px on the big photo; full pills for tabs, people and chips. Spacing steps are 4, 8, 12, 16, 24, 32, 48 and 64px; sections sit 48px apart.
6. Night first. Design each screen dark, then check it by day: same roles, deeper Sage and Sky, darker Lamp so stars keep 3:1.
