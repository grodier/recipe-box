export function markScripted(root: HTMLElement): void {
  root.classList.add("js");
}

// Mobile Safari applies :active only when a touch listener exists, so without
// one buttons don't press into their shadow when tapped.
export function enableTouchActive(doc: Document): void {
  doc.addEventListener("touchstart", () => {}, { passive: true });
}

// The server writes a saved time's UTC date; this shows it in the reader's
// time zone, as "17 December", with the year only when it isn't this year.
export function localDate(when: Date, now: Date, timeZone?: string): string {
  const year = (d: Date) => new Intl.DateTimeFormat("en-GB", { year: "numeric", timeZone }).format(d);
  const thisYear = year(when) === year(now);
  return new Intl.DateTimeFormat("en-GB", {
    day: "numeric",
    month: "long",
    year: thisYear ? undefined : "numeric",
    timeZone,
  }).format(when);
}

export function showLocalDates(root: ParentNode, now: Date, timeZone?: string): void {
  for (const el of root.querySelectorAll<HTMLTimeElement>("time[data-local-date]")) {
    const when = new Date(el.dateTime);
    if (!Number.isNaN(when.getTime())) el.textContent = localDate(when, now, timeZone);
  }
}

markScripted(document.documentElement);
enableTouchActive(document);
showLocalDates(document, new Date());
