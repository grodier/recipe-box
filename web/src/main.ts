export function markScripted(root: HTMLElement): void {
  root.classList.add("js");
}

// Mobile Safari applies :active only when a touch listener exists, so without
// one buttons don't darken when tapped.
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

// Why: the server reads it to know what day it is for the reader.
export function saveTimeZone(doc: Document, timeZone: string): void {
  doc.cookie = `timezone=${timeZone}; path=/; max-age=31536000; samesite=lax`;
}

function localDay(now: Date, daysAgo = 0): string {
  return new Date(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate() - daysAgo)).toISOString().slice(0, 10);
}

export function useLocalToday(root: ParentNode, now: Date): void {
  for (const el of root.querySelectorAll<HTMLInputElement>("input[data-local-today]")) {
    // Why: going back to the page restores a date they picked.
    if (el.value === el.defaultValue) el.value = localDay(now);
  }
}

export function enableDayButtons(root: ParentNode, now: () => Date): void {
  for (const days of root.querySelectorAll<HTMLElement>(".days")) {
    const input = days.parentElement!.querySelector<HTMLInputElement>("input[type=date]")!;
    const buttons = [...days.querySelectorAll("button")];
    const dateOf = (b: HTMLButtonElement) => b.dataset.date ?? localDay(now(), Number(b.dataset.daysAgo));
    const markChosen = () => {
      for (const b of buttons) b.setAttribute("aria-pressed", String(dateOf(b) === input.value));
    };
    for (const b of buttons) {
      b.addEventListener("click", () => {
        input.value = dateOf(b);
        markChosen();
      });
    }
    input.addEventListener("input", markChosen);
    markChosen();
  }
}

export function submitOnChange(root: ParentNode): void {
  for (const el of root.querySelectorAll<HTMLSelectElement>("select[data-submit-on-change]")) {
    el.addEventListener("change", () => el.form?.requestSubmit());
  }
}

markScripted(document.documentElement);
enableTouchActive(document);
showLocalDates(document, new Date());
saveTimeZone(document, Intl.DateTimeFormat().resolvedOptions().timeZone);
useLocalToday(document, new Date());
enableDayButtons(document, () => new Date());
submitOnChange(document);
