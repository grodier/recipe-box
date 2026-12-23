// E: Month | Week. G: month plus its week, no switch. H: Month | List, newest first. (F was dropped after the first review.)
const cls = (...a) => a.filter(Boolean).join(" ");
const count = (cooks) => { const p = cooks.filter((c) => c.planned).length, n = cooks.length - p; return [n && `${n} cook${n > 1 ? "s" : ""}`, p && `${p} planned`].filter(Boolean).join(", "); };
const isWeek = () => S.view === "week" && "ej".includes(S.layout);
const isList = () => S.view === "list" && S.layout === "h";
const canAdd = (d) => !isFuture(d) || S.plans;
const label = (d) => [D.long(d), count(cooksOn(d)) || (isFuture(d) ? "" : "no cooks"), d === S.day && "selected"].filter(Boolean).join(", ");
const addText = (d) => (isFuture(d) ? "Plan a meal" : "Log a cook");
const emptyText = (d) => (!isFuture(d) ? (d === TODAY ? "Nothing logged yet today." : "Nothing logged.") : S.plans ? "Nothing planned." : "You can log this day once it’s cooked.");

function header() {
  const week = isWeek(), step = (k) => go({ day: week ? D.add(S.day, 7 * k) : D.addMonths(S.day, k), picker: false });
  const arrow = (k) => `<a class="btn btn--secondary round" href="#" ${step(k)} aria-label="${k < 0 ? "Previous" : "Next"} ${week ? "week" : "month"}">${icon(k < 0 ? "prev" : "next", 20)}</a>`;
  const tab = (v, t) => `<a href="#" ${go({ view: v, picker: false })}${S.view === v ? ' aria-current="page"' : ""}>${t}</a>`;
  const today = S.day === TODAY ? `<span class="btn btn--secondary" aria-disabled="true">Today</span>` : `<a class="btn btn--secondary" href="#" ${go({ day: TODAY, picker: false })}>Today</a>`;
  const spaces = `<select id="space" aria-label="Spaces"><option value="">All spaces</option>${SPACES.map((x) => `<option value="${x.key}"${x.key === S.space ? " selected" : ""}>${x.name}</option>`).join("")}</select>`;
  const name = week ? D.weekName(S.day) : D.monthName(S.day);
  const [y, m] = S.day.split("-");
  const jump = S.layout === "f"
    ? `<h1 class="visually-hidden">Calendar, ${name}</h1><select id="jump-m" aria-label="Month">${[...Array(12)].map((_, i) => `<option value="${i + 1}"${i + 1 === +m ? " selected" : ""}>${D.fmt(`2026-${String(i + 1).padStart(2, "0")}-01`, { month: "long" })}</option>`).join("")}</select><select id="jump-y" aria-label="Year">${[2025, 2026, 2027].map((n) => `<option${n === +y ? " selected" : ""}>${n}</option>`).join("")}</select><span class="push"></span>`
    : `<h1><a class="head__jump" role="button" aria-expanded="${S.picker}" href="#" ${go({ picker: !S.picker, year: +y })}>${name}${icon("down", 20)}</a></h1>`;
  const views = S.layout === "g" ? "" : `<nav class="filter" aria-label="View">${tab("month", "Month")}${S.layout === "h" ? tab("list", "List") : tab("week", "Week")}</nav>`;
  return `<div class="top"><div class="head">${jump}${arrow(-1)}${arrow(1)}</div><div class="tools">${views}${spaces}${today}</div></div>${S.layout === "f" && week ? `<h2 class="month-name">${name}</h2>` : ""}`;
}
function cell(d) {
  const cooks = cooksOn(d), week = isWeek(), out = !week && d.slice(0, 7) !== S.day.slice(0, 7), n = cooks.length;
  const cap = week ? 9 : n > 3 ? 2 : 3;
  const names = cooks.slice(0, cap).map((c) => `<span class="${cls("name", c.planned && "name--planned")}">${esc(c.title)}</span>`).join("") + (n > cap ? `<span class="name name--more">+${n - cap} more</span>` : "");
  return `<td><a class="${cls("day", out && "day--out", isFuture(d) && "day--future", d === S.day && "day--on")}" href="#" ${go({ day: d })} aria-label="${label(d)}"${d === TODAY ? ' aria-current="date"' : ""}><span class="day__n">${D.day(d)}</span><span class="dots">${cooks.slice(0, 3).map((c) => `<span class="${cls("dot", c.planned && "dot--planned")}"></span>`).join("")}${n > 3 ? `+${n - 3}` : ""}</span><span class="${cls("names", n > 2 && !week && "many")}">${names}</span></a></td>`;
}
function grid() {
  const weeks = isWeek() ? [D.week(S.day)] : D.monthWeeks(S.day);
  const head = weeks[0].map((d) => `<th scope="col"><span aria-hidden="true">${D.fmt(d, { weekday: "short" })}</span><span class="visually-hidden">${D.fmt(d, { weekday: "long" })}</span></th>`).join("");
  const rows = weeks.map((w) => `<tr>${w.map(cell).join("")}</tr>` + (S.layout === "f" && w.includes(S.day) ? `<tr class="open"><td colspan="7"><div class="open__in"><h2>${D.long(S.day)}</h2>${dayBody(S.day)}</div></td></tr>` : "")).join("");
  return `<div class="plate grid"><table class="${cls("cal", isWeek() && "cal--week")}"><thead><tr>${head}</tr></thead><tbody>${rows}</tbody></table></div>`;
}
// editIn "cook": the row opens the cook, and Edit is on that page. "row": a quiet Edit link on your own.
const row = (c) => `<li class="cook"><span class="cook__body"><a class="cook__title" href="#" ${cookGo(c)}>${esc(c.title)}</a><span class="cook__meta">${c.planned ? '<span class="planned">Planned</span>' : ""}<span>${spaceName(c.space)}</span>${starsHTML(c.stars)}</span></span>${S.editIn === "cook" ? `<span class="cook__chev" aria-hidden="true">›</span>` : c.mine ? `<a class="quiet-link" href="#" ${editGo(c)} aria-label="Edit ${esc(c.title)}">Edit</a>` : ""}</li>`;
const list = (cooks) => `<ul class="cooks">${cooks.map(row).join("")}</ul>`;
const dayBody = (d) => { const cooks = cooksOn(d); return `${cooks.length ? list(cooks) : `<p class="none">${emptyText(d)}</p>`}${canAdd(d) ? `<a class="add" href="#" ${logGo(d)}>${icon("plus", 20)}${addText(d)} on this day</a>` : ""}`; };
const panel = () => `<h2 class="section-label">${D.long(S.day)}</h2><section class="plate">${dayBody(S.day)}</section>`;
const weekList = (days = D.week(S.day), add = true) => `<div class="plate week">${days.map((d) => { const cooks = cooksOn(d);
  return `<section class="${cls("wday", d === S.day && "wday--on", isFuture(d) && "wday--future")}"><a class="wday__date" href="#" ${go({ day: d })} aria-label="${label(d)}"${d === TODAY ? ' aria-current="date"' : ""}>${D.fmt(d, { weekday: "short" })}<b>${D.day(d)}</b></a><div>${cooks.length ? list(cooks) : `<p class="none">${isFuture(d) && !S.plans ? "" : emptyText(d)}</p>`}</div>${!add ? "" : canAdd(d) ? `<a class="wday__add" href="#" ${logGo(d)} aria-label="${addText(d)} on ${D.long(d)}">${icon("plus", 20)}</a>` : "<span></span>"}</section>`; }).join("")}</div>`;
// G on a phone: the tapped day first, then the rest of its week, skipping empty days.
const restOfWeek = () => { const days = D.week(S.day).filter((d) => d !== S.day && cooksOn(d).length); return `<div class="rest"><h2 class="list-title">${days.length ? "Also" : "Nothing else"} in ${D.weekName(S.day)}</h2>${days.length ? weekList(days, false) : ""}</div>`; };
// H: eight weeks up to the end of the month shown, newest first, planned meals on top.
function diary() {
  const end = S.day.slice(0, 7) === TODAY.slice(0, 7) ? (S.plans ? D.add(TODAY, 14) : TODAY) : D.add(D.addMonths(S.day.slice(0, 7) + "-01", 1), -1);
  let w = D.weekStart(end), out = "";
  for (let i = 0; i < 8; i++, w = D.add(w, -7)) { const days = D.week(w).filter((d) => d <= end && cooksOn(d).length).reverse(); if (days.length) out += `<h2>${D.weekName(w)}</h2>${weekList(days, false)}`; }
  return `<div class="diary">${out}<p class="diary__more"><a class="btn btn--secondary" href="#" ${go({ day: D.addMonths(S.day.slice(0, 7) + "-01", -2) })}>Older cooks</a></p></div>`;
}
function picker() {
  const y = S.year ?? +S.day.slice(0, 4), arrow = (k) => `<a class="btn btn--secondary round" href="#" ${go({ year: y + k })} aria-label="${k < 0 ? "Previous" : "Next"} year">${icon(k < 0 ? "prev" : "next", 20)}</a>`;
  return `<section class="plate picker" aria-label="Jump to a month"><div class="picker__year">${arrow(-1)}<h2>${y}</h2>${arrow(1)}</div><ul>${[...Array(12)].map((_, i) => { const m = `${y}-${String(i + 1).padStart(2, "0")}`, n = COOKS.filter((c) => c.date.startsWith(m) && (!S.space || c.space === S.space)).length;
    return `<li><a href="#" ${go({ day: m === TODAY.slice(0, 7) ? TODAY : m + "-01", picker: false })}${m === S.day.slice(0, 7) ? ' aria-current="true"' : ""}>${D.fmt(m + "-01", { month: "long" }).slice(0, 3)}<small>${n || "–"}</small></a></li>`; }).join("")}</ul></section>`;
}
document.addEventListener("change", (e) => {
  if (e.target.id === "space") set({ space: e.target.value });
  if (/^jump/.test(e.target.id)) { const [y, m] = S.day.split("-"); set({ day: D.addMonths(S.day, (document.getElementById("jump-y").value - y) * 12 + (document.getElementById("jump-m").value - m)) }); }
});
start(() => {
  if (S.picker) return header() + picker();
  if (S.layout === "f") return `${header()}<div class="body">${isWeek() ? `<div class="wide-only">${grid()}</div><div class="phone-only">${weekList()}</div>` : grid()}</div>`;
  // J: E on a phone; on a computer the month with that week beside it, so no switch is needed.
  if (S.layout === "j") { const phone = isWeek() ? weekList() : `${grid()}<div class="panel">${panel()}</div>`; const v = S.view; S.view = "month"; const wide = `${grid()}<div class="panel"><h2 class="list-title">${D.weekName(S.day)}</h2>${weekList()}</div>`; S.view = v;
    return `${header()}<div class="phone-only">${phone}</div><div class="body wide-only">${wide}</div>`; }
  if (isList()) return header() + diary();
  if (S.layout === "g") return `${header()}<div class="body">${grid()}<div class="panel phone-only">${panel()}${restOfWeek()}</div><div class="panel wide-only"><h2 class="list-title">${D.weekName(S.day)}</h2>${weekList()}</div></div>`;
  return `${header()}<div class="body">${isWeek() ? `<div class="wide-only">${grid()}</div><div class="panel wide-only">${panel()}</div><div class="phone-only">${weekList()}</div>` : `${grid()}<div class="panel">${panel()}</div>`}</div>`;
});
