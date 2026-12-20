// Baseline: today's top bar, with no way to Calendar. For checking the harness.
import { page, recipesBody, calendarBody, SPACE, avatar } from "../harness.mjs";
export const id = "z-today";
export const name = "Today";
const top = `<header class="topbar"><a class="topbar__space" href="#">${SPACE}</a>
<a class="topbar__account" href="#">${avatar()}<span class="topbar__name">George</span></a></header>`;
export const pages = {
  recipes: page({ title: "Recipes", tag: "today", top, body: recipesBody() }),
  calendar: page({ title: "Calendar", tag: "today", top, body: calendarBody() }),
};
