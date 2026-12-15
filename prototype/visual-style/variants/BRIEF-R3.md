# Round 3 brief (shared by every round-3 variant)

Read variants/BRIEF-R2.md for the app, the rules and the build/screenshot steps; they all still apply.
This round starts from variant E, "Enamelware" (variants/e/: style.css, PRINCIPLES.md, _topbar.html if any,
pages/, fonts/). Copy E into your own folder first and work from that copy. Never edit variants/e.

The owner's feedback on round 2:
- They really like E's colours and style, especially the bold black outline (the 2px dark rims). Keep E's
  palette and the rims as the anchor. Small palette additions are fine; don't drift away from it.
- They're unsure E's two-across card grid is as easy to get around as a list. Maybe both, with a switch.
  So: the box page shows recipes as a LIST by default, with a List/Grid switch that changes the same items to
  a grid. Use exactly this markup in the box page's toolbar, next to search and sort, and style it:
    <fieldset class="view-switch">
      <legend class="visually-hidden">Show recipes as</legend>
      <input type="radio" name="view" id="view-list" value="list" checked /><label for="view-list">List</label>
      <input type="radio" name="view" id="view-grid" value="grid" /><label for="view-grid">Grid</label>
    </fieldset>
  Switch the layout with CSS only, e.g. `main:has(#view-grid:checked) .list { ... }`. The list must be fast
  to scan: title, source, times cooked and stars readable at a glance, and the whole row easy to tap.
  The screenshot script also shoots the grid (box-grid-*.png) by clicking the Grid label.
- They enjoyed "the layering and things being slightly askew here and there" (from G, "Recipe tin": tilted
  snapshot photos, stamps and labels overlapping edges, cards layered on each other). Bring some of that in.
  Keep navigation easy: anything you tap (buttons, tabs, fields, list rows) sits straight and lines up; only
  decorative things tilt, and only by 1–3 degrees.

Your PRINCIPLES.md should say how much tilt and layering is allowed and where, so later pages can follow it.
Reply as in round 2, and also say how the list and grid differ.
