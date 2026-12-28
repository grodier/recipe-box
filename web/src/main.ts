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

// Why: photos are on other sites and can disappear. Without the broken image, a
// tile shows its pot and a recipe's page shows no photo.
export function removeBrokenPhotos(root: ParentNode): void {
  for (const img of root.querySelectorAll<HTMLImageElement>("img.photo")) {
    if (img.complete && img.naturalWidth === 0) img.remove();
    else img.addEventListener("error", () => img.remove());
  }
}

function dateFieldValue(now: Date): string {
  return new Date(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate())).toISOString().slice(0, 10);
}

export function dayInWords(day: string, today: string): string {
  if (!day) return "No date picked";
  const daysAgo = (Date.parse(today) - Date.parse(day)) / 86_400_000;
  if (daysAgo === 0) return "Today";
  const weekday = new Intl.DateTimeFormat("en-GB", { weekday: "long", timeZone: "UTC" }).format(new Date(day));
  if (daysAgo < 0) return `${weekday}, in the future`;
  if (daysAgo === 1) return `Yesterday, ${weekday}`;
  if (daysAgo <= 31) return `${weekday}, ${daysAgo} days ago`;
  return `${weekday}, over a ${daysAgo <= 366 ? "month" : "year"} ago`;
}

export function showDayInWords(root: ParentNode, now: () => Date): void {
  for (const line of root.querySelectorAll<HTMLElement>("[data-day-in-words]")) {
    const input = line.parentElement!.querySelector<HTMLInputElement>("input[type=date]")!;
    const words = line.querySelector("span")!;
    const useToday = line.querySelector("button")!;
    const update = () => {
      const today = dateFieldValue(now());
      words.textContent = dayInWords(input.value, today);
      useToday.hidden = input.value === today;
    };
    useToday.addEventListener("click", () => {
      input.value = dateFieldValue(now());
      update();
      // Why: the button just hid, which would drop the keyboard's place on the page.
      words.focus();
    });
    input.addEventListener("input", update);
    // Why: after Back, Chromium puts back the date they picked without an input event.
    addEventListener("pageshow", update);
    // Why: a form left open past midnight would still call yesterday "Today".
    document.addEventListener("visibilitychange", update);
    update();
    line.hidden = false;
  }
}

export function submitOnChange(root: ParentNode): void {
  for (const el of root.querySelectorAll<HTMLSelectElement>("select[data-submit-on-change]")) {
    el.addEventListener("change", () => el.form?.requestSubmit());
  }
}

export function closeMenuFromKeyboard(doc: Document): void {
  const openMenu = () => doc.querySelector<HTMLDetailsElement>("details[data-menu][open]");
  doc.addEventListener("keydown", (event) => {
    const menu = openMenu();
    if (event.key !== "Escape" || !menu) return;
    menu.open = false;
    menu.querySelector("summary")!.focus();
  });
  // Why: the open menu covers the links after it, where Tab would go unseen.
  doc.addEventListener("focusin", (event) => {
    const menu = openMenu();
    if (menu && !menu.contains(event.target as Node)) menu.open = false;
  });
}

markScripted(document.documentElement);
enableTouchActive(document);
showLocalDates(document, new Date());
saveTimeZone(document, Intl.DateTimeFormat().resolvedOptions().timeZone);
showDayInWords(document, () => new Date());
submitOnChange(document);
closeMenuFromKeyboard(document);
removeBrokenPhotos(document);
