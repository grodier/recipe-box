# Round 4 brief: one converged variant, K

Read variants/BRIEF-R2.md (app, rules, build and screenshot steps) and variants/BRIEF-R3.md (the List/Grid
switch markup); they still apply. This is the last round: the result becomes the starting style guide, so
consistency matters more than novelty. Work in variants/k/ only. Start by copying variants/i/ (the design)
into variants/k/, then bring in J's colours and H's list.

The owner's decisions:
- COLOURS from J, "Fridge door" (variants/j/style.css and PRINCIPLES.md): fridge cream ground #efe6d2 /
  #1f1c19, notepaper #fffcf5 / #2b2723 for plates and cards, kitchen tan #e2cfaf / #15110d (J uses it round
  the column on a computer and behind tab and switch trays), E's rim, text, walnut, powder blue, deep blue,
  green, ember and red, plus sage #a9cf9f and tomato #e8826a as accents. Take J's exact tokens for light and
  dark. Don't bring J's magnets, tape or fridge door framing: those are J's design, not its colours.
- DESIGN from I, "Picnic": bold 2px rims, the hard offset "sticker" shadow that presses flat on tap, section
  labels across the top edge of the plate below, rimmed snapshot photos, the stars stamp, cooks as cards.
  I's butter labels have no colour in J's palette: pick one J colour for every section label and use it
  everywhere.
- THE LIST from H, "Tidy enamel" (variants/h/pages/box.html and its CSS): one plate, soft dashed lines
  between rows, a small rimmed photo inside the row, stars on the title's line in a right-hand column, and
  "cooked N times" in full text colour with source and date muted. Keep I's grid view for Grid.
- The owner's one criticism of I: "sometimes things are too skewed and have too much overlap. Could be more
  constrained or consistent." So:
  - Tilt: decorative things only (photos and the stars stamp). Use a small fixed set of angles defined as
    tokens, at most 1.5°, assigned by a rule (e.g. alternating by nth-child), never ad hoc per element.
    The hero photo may tilt by the smallest step. Labels, plates, cards, rows, buttons, tabs, fields: 0°.
  - Overlap: one overlap token used for every layered thing (labels on plates, the stamp on a corner, the
    title plate on the hero). Nothing overlaps text or another tappable thing. List rows don't overlap the
    plate edge. Cooks don't overlap each other; separate them by the normal gap.
  - Shadows: one sticker-shadow token for plates and one smaller for buttons, nothing else.
  PRINCIPLES.md must list these tokens and rules plainly, since later pages will follow them.

Pages: box (list default, grid on switch), recipe, cook-form, login, specimen and calendar (calendar: apply
the style only; its design isn't being decided). "The parts" (specimen) should show every component in its
final form: it becomes the reference for the style guide.

Reply in at most 200 words: tokens (colours, tilt, overlap, shadow), what you changed from I, contrast
ratios, and anything that fought you.
