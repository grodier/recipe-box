// Shared by every variant: sample data, date helpers, the app's bars, the log/edit form, routing.
const TODAY = "2026-12-23";
const SPACES = [{ key: "self", name: "Personal" }, { key: "home", name: "Rodier kitchen" }, { key: "club", name: "Soup club" }];
const D = {
  parse: (s) => new Date(s + "T00:00:00Z"),
  str: (d) => d.toISOString().slice(0, 10),
  add: (s, n) => { const d = D.parse(s); d.setUTCDate(d.getUTCDate() + n); return D.str(d); },
  addMonths: (s, n) => { const d = D.parse(s), day = d.getUTCDate(); d.setUTCDate(1); d.setUTCMonth(d.getUTCMonth() + n);
    const last = new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + 1, 0)).getUTCDate(); d.setUTCDate(Math.min(day, last)); return D.str(d); },
  fmt: (s, o) => new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", ...o }).format(D.parse(s)),
  day: (s) => D.parse(s).getUTCDate(),
  // Weeks start on START (0 Sunday, 1 Monday).
  weekStart: (s) => D.add(s, -((D.parse(s).getUTCDay() - START + 7) % 7)),
  week: (s) => { const a = D.weekStart(s); return [...Array(7)].map((_, i) => D.add(a, i)); },
  // Whole weeks covering the month: 4 to 6 rows of 7 dates.
  monthWeeks: (s) => { const m = s.slice(0, 7), out = []; let w = D.weekStart(m + "-01"); do { out.push(D.week(w)); w = D.add(w, 7); } while (w.slice(0, 7) <= m && w.slice(0, 7) === m); return out; },
  monthName: (s) => D.fmt(s, { month: "long", year: "numeric" }),
  long: (s) => D.fmt(s, { weekday: "long", day: "numeric", month: "long" }),
  weekName: (s) => { const w = D.week(s), a = w[0], b = w[6]; return a.slice(0, 7) === b.slice(0, 7) ? `${D.day(a)}–${D.fmt(b, { day: "numeric", month: "long" })}` : `${D.fmt(a, { day: "numeric", month: "short" })} – ${D.fmt(b, { day: "numeric", month: "short" })}`; },
};
const START = +(new URLSearchParams(location.search).get("start") ?? 1);
const DISHES = [["Chicken thighs with lemon", "home"], ["Miso salmon", "home"], ["Weeknight dal", "home"], ["Sheet-pan gnocchi with sausage", "home"], ["Smash burgers", "home"], ["Pasta e ceci", "home"], ["Thai basil chicken", "home"], ["Overnight focaccia", "self"], ["Kimchi fried rice", "self"], ["French onion soup", "club"], ["Leek and potato soup", "club"], ["Hot and sour soup", "club"], ["Roast squash with tahini and crispy chickpeas", "home"], ["Buttermilk pancakes", "self"]];
let COOKS = [];
{ let seed = 7; const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647;
  let id = 0;
  for (let d = "2025-03-01"; d <= "2026-12-22"; d = D.add(d, 1)) {
    const n = rnd() < 0.42 ? 0 : rnd() < 0.8 ? 1 : 2;
    for (let i = 0; i < n; i++) { const [title, space] = DISHES[Math.floor(rnd() * DISHES.length)];
      const mine = space === "self" || rnd() < 0.6;
      COOKS.push({ id: ++id, date: d, title, space, mine, stars: rnd() < 0.8 ? 2 + Math.floor(rnd() * 4) : 0, note: rnd() < 0.35 ? "Doubled the garlic, less salt." : "" }); } }
  // A known busy week and a day in two spaces, so every variant shows them.
  COOKS = COOKS.filter((c) => !["2026-12-14", "2026-12-19", "2026-12-20", "2026-12-23"].includes(c.date));
  const add = (date, title, space, mine, stars, note = "") => COOKS.push({ id: ++id, date, title, space, mine, stars, note });
  add("2026-12-14", "Chicken thighs with lemon", "home", true, 5, "Doubled the garlic, less salt.");
  add("2026-12-14", "French onion soup", "club", false, 4);
  add("2026-12-19", "Buttermilk pancakes", "self", true, 4); add("2026-12-19", "Smash burgers", "home", false, 5); add("2026-12-19", "Overnight focaccia", "self", true, 3); add("2026-12-19", "Weeknight dal", "home", true, 0);
}
const PLANS = [["2026-12-24", "Roast squash with tahini and crispy chickpeas", "home"], ["2026-12-26", "Leek and potato soup", "club"], ["2026-12-27", "Miso salmon", "home"], ["2026-12-30", "Weeknight dal", "home"]].map(([date, title, space], i) => ({ id: "p" + i, date, title, space, mine: true, stars: 0, note: "", planned: true }));
const S = { view: "month", day: TODAY, space: "", plans: false, picker: false, page: "calendar", layout: "j", lines: "lighter", editIn: "cook", cook: null, edit: null, msg: "" };
const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);
const spaceName = (k) => SPACES.find((s) => s.key === k).name;
const cooksOn = (date) => [...COOKS, ...(S.plans ? PLANS : [])].filter((c) => c.date === date && (!S.space || c.space === S.space));
const isFuture = (date) => date > TODAY;
const starsHTML = (n) => (n ? `<span class="stars"><span class="stars__value">${n}</span> <span aria-hidden="true">★</span></span>` : "");
const ICON = {
  recipes: '<rect x="3" y="7" width="18" height="13" rx="2.5"/><path d="M7 7V4.5h10V7"/><path d="M8 12h8"/>',
  calendar: '<rect x="3" y="5" width="18" height="16" rx="2.5"/><path d="M3 10h18M8 3v4M16 3v4"/><path d="M8 14h.01M12 14h.01M16 14h.01M8 17.5h.01M12 17.5h.01"/>',
  discover: '<circle cx="12" cy="12" r="9"/><path d="M15.5 8.5l-2 5-5 2 2-5z"/>', plus: '<path d="M12 5v14M5 12h14"/>', prev: '<path d="M15 5l-7 7 7 7"/>', next: '<path d="M9 5l7 7-7 7"/>', down: '<path d="M6 9l6 6 6-6"/>' };
const icon = (n, s = 24) => `<svg class="icon" viewBox="0 0 24 24" width="${s}" height="${s}" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICON[n]}</svg>`;
const LOGO = '<svg class="logo" viewBox="0 0 40 40" width="40" height="40" aria-hidden="true"><g transform="rotate(-6 19 13)"><rect class="logo__card" x="9" y="5" width="20" height="16" rx="2" stroke-width="2.5"/><path class="logo__line" d="M14 11h9M14 15h6" stroke-width="2" stroke-linecap="round"/></g><rect class="logo__box" x="4" y="16" width="32" height="20" rx="4" stroke-width="2.5"/><rect class="logo__lid" x="4" y="16" width="32" height="6" rx="3" stroke-width="2.5"/><rect class="logo__card" x="16" y="26" width="8" height="4" rx="2" stroke-width="2"/></svg>';
// Any element with data-go='{"day":"2026-12-14"}' merges that into S and redraws. An <a href="#"> or <button>.
const go = (o) => `data-go="${esc(JSON.stringify(o))}"`;
const filterHTML = () => `<nav class="filter" aria-label="Spaces"><a href="#" ${go({ space: "" })}${S.space ? "" : ' aria-current="page"'}>All</a>${SPACES.map((s) => `<a href="#" ${go({ space: s.key })}${S.space === s.key ? ' aria-current="page"' : ""}>${s.name}</a>`).join("")}</nav>`;
const logGo = (date) => go({ page: "form", edit: null, formDate: date });
const editGo = (c) => go({ page: "form", edit: c.id });
function formHTML() {
  const c = [...COOKS, ...PLANS].find((c) => c.id === S.edit), date = c?.date ?? S.formDate ?? TODAY;
  return `<p><a class="back" href="#" ${go({ page: "calendar" })}><span class="back__name">Calendar</span></a></p><h1>${c ? "Edit cook" : "Log a cook"}</h1>
  <form class="plate form" id="cook-form"><div class="field"><label for="f-r">Recipe</label>${c ? `<span>${esc(c.title)}</span>` : `<select id="f-r">${DISHES.map(([t]) => `<option>${esc(t)}</option>`).join("")}</select>`}</div>
  <div class="field"><label for="f-d">Date</label><input id="f-d" type="date" value="${date}" max="${S.plans ? "" : TODAY}" required>${c ? "" : `<div class="days">${[...new Set([TODAY, D.add(TODAY, -1), S.day, date])].filter((d) => S.plans || !isFuture(d)).map((d) => `<button type="button" data-day="${d}" aria-pressed="${d === date}">${d === TODAY ? "Today" : d === D.add(TODAY, -1) ? "Yesterday" : D.fmt(d, { weekday: "short", day: "numeric", month: "short" })}</button>`).join("")}</div>`}</div>
  <p class="actions"><button class="btn">Save</button><a class="btn btn--secondary" href="#" ${go({ page: "calendar" })}>Cancel</a>${c ? `<button type="button" class="btn btn--delete" id="f-del">Delete</button>` : ""}</p></form>`;
}
const cookGo = (c) => go({ page: "cook", cook: c.id, day: c.date });
function cookHTML() {
  const c = [...COOKS, ...PLANS].find((c) => c.id === S.cook);
  if (!c) return "";
  return `<p><a class="back" href="#" ${go({ page: "calendar", day: c.date })}><span class="back__name">${D.fmt(c.date, { day: "numeric", month: "long" })}</span></a></p><h1>${D.long(c.date)}</h1><p class="byline">${esc(c.title)} · ${spaceName(c.space)}</p>
  <p class="rate" aria-label="Your stars">${[1, 2, 3, 4, 5].map((n) => `<button class="rate__star${n <= c.stars ? " rate__star--on" : ""}" aria-label="${n} stars">★</button>`).join("")}</p>
  <h2 class="section-label">Notes</h2><div class="plate"><p>${c.note ? esc(c.note) : "No notes yet."}</p></div>${c.mine ? `<p class="cook-edit"><a class="quiet-link" href="#" ${editGo(c)}>Edit cook</a></p>` : ""}`;
}
function recipesHTML() {
  return `<div class="page-head"><h1>Recipes</h1><a class="btn btn--secondary" href="#">Add recipe</a></div>${filterHTML()}<ul class="list">${DISHES.filter((d) => !S.space || d[1] === S.space).slice(0, 8).map(([t, s]) => { const n = COOKS.filter((c) => c.title === t).length;
    return `<li><a class="list__link" href="#"><span class="photo photo--thumb photo--none" aria-hidden="true"></span><span class="list__title">${esc(t)}</span><span class="list__meta"><span class="list__source">seriouseats.com</span><span class="list__cooks"><span class="list__count">cooked ${n} times</span> · last ${D.fmt(COOKS.filter((c) => c.title === t).map((c) => c.date).sort().at(-1), { day: "numeric", month: "long" })}</span><span class="list__spaces">${spaceName(s)}</span></span></a></li>`; }).join("")}</ul>`;
}
let renderVariant = () => "";
function draw() {
  const app = document.body, link = (n, t, cls) => `<a href="#" ${n === "discover" ? "" : go({ page: n })}${(S.page === "recipes" ? "recipes" : "calendar") === n ? ' aria-current="page"' : ""}>${cls ? `<span class="tabbar__pill">${icon(n)}</span>` : icon(n)}${t}</a>`;
  const links = (cls) => link("recipes", "Recipes", cls) + link("calendar", "Calendar", cls) + link("discover", "Discover", cls);
  const form = S.page === "form";
  app.innerHTML = `<header class="topbar"><a class="topbar__brand" href="#">${LOGO}<span>Recipe box</span></a><nav class="topbar__links" aria-label="Main">${links()}</nav>${form ? "" : `<a class="btn topbar__log" href="#" ${logGo(TODAY)}>${icon("plus", 20)}Log a cook</a>`}<a class="topbar__account" href="#"><span class="avatar">G</span><span class="topbar__name">George</span></a></header>${S.msg ? `<p class="alert alert--success" role="status">${esc(S.msg)}</p>` : ""}<main>${form ? formHTML() : S.page === "cook" ? cookHTML() : S.page === "recipes" ? recipesHTML() : renderVariant()}</main><nav class="tabbar" aria-label="Main">${links(true)}</nav>`;
  S.msg = "";
  document.body.className = `page--app lines-${S.lines} layout-${S.layout} on-${S.page}`;
  document.getElementById("cook-form")?.addEventListener("submit", (e) => { e.preventDefault(); const date = document.getElementById("f-d").value, c = [...COOKS, ...PLANS].find((c) => c.id === S.edit);
    if (c) c.date = date; else { const [title, space] = DISHES[document.getElementById("f-r").selectedIndex]; const o = { id: "n" + Date.now(), date, title, space, mine: true, stars: 0, note: "", planned: isFuture(date) }; (o.planned ? PLANS : COOKS).push(o); }
    set({ page: "calendar", day: date, msg: "Cook saved." }); });
  const fd = document.getElementById("f-d"), marks = () => document.querySelectorAll("[data-day]").forEach((b) => b.setAttribute("aria-pressed", b.dataset.day === fd.value));
  fd?.addEventListener("input", marks); document.querySelectorAll("[data-day]").forEach((b) => b.addEventListener("click", () => { fd.value = b.dataset.day; marks(); }));
  document.getElementById("f-del")?.addEventListener("click", () => { COOKS = COOKS.filter((c) => c.id !== S.edit); set({ page: "calendar", msg: "Cook deleted." }); });
  app.dispatchEvent(new Event("drawn"));
}
// Keeps focus on the same control across a redraw.
function set(o) { const a = document.activeElement, key = a?.id ? "#" + a.id : a?.getAttribute?.("aria-label"); Object.assign(S, o); draw();
  const next = key && (key[0] === "#" ? document.querySelector(key) : [...document.querySelectorAll("main [aria-label]")].find((e) => e.getAttribute("aria-label").replace(", selected", "") === key.replace(", selected", ""))); next?.focus({ preventScroll: true }); }
document.addEventListener("click", (e) => { const el = e.target.closest("[data-go]"); if (el) { e.preventDefault(); const top = scrollY; const o = JSON.parse(el.dataset.go); set(o); if (o.page) scrollTo(0, 0); else scrollTo(0, top); } else if (e.target.closest('a[href="#"]')) e.preventDefault(); });
// Screenshots and links preset state: x.html?view=week&day=2026-12-14&picker=1&plans=1&space=home
function start(render, defaults = {}) { renderVariant = render; Object.assign(S, defaults); const q = new URLSearchParams(location.search);
  for (const k of ["view", "day", "space", "layout", "lines", "page", "editIn"]) if (q.has(k)) S[k] = q.get(k); S.picker = q.has("picker"); S.plans = q.has("plans"); if (q.has("cook")) S.cook = COOKS.find((c) => c.date === S.day)?.id; draw(); }
addEventListener("message", (e) => { if (e.data?.set) set(e.data.set); });
