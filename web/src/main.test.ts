import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import {
  removeBrokenPhotos,
  closeMenuFromKeyboard,
  dayInWords,
  enableTouchActive,
  localDate,
  markScripted,
  saveTimeZone,
  showDayInWords,
  showLocalDates,
  submitOnChange,
} from "./main";

test("markScripted adds the js class", () => {
  const root = document.createElement("html");
  markScripted(root);
  expect(root.classList.contains("js")).toBe(true);
});

test("enableTouchActive listens for touches without blocking scrolling", () => {
  const doc = document.implementation.createHTMLDocument();
  const listen = vi.spyOn(doc, "addEventListener");
  enableTouchActive(doc);
  expect(listen).toHaveBeenCalledWith("touchstart", expect.any(Function), { passive: true });
});

test("localDate shows the day in the reader's time zone, not UTC's", () => {
  const savedAt = new Date("2026-12-17T03:30:00Z");
  const now = new Date("2026-12-20T12:00:00Z");
  expect(localDate(savedAt, now, "Europe/London")).toBe("17 December");
  expect(localDate(savedAt, now, "America/Los_Angeles")).toBe("16 December");
});

test("localDate adds the year only when it isn't this year", () => {
  const now = new Date("2027-03-01T12:00:00Z");
  expect(localDate(new Date("2026-12-17T12:00:00Z"), now, "UTC")).toBe("17 December 2026");
  expect(localDate(new Date("2027-01-02T12:00:00Z"), now, "UTC")).toBe("2 January");
});

test("showLocalDates rewrites marked times and leaves others alone", () => {
  const root = document.createElement("div");
  root.innerHTML =
    '<time datetime="2026-12-17T03:30:00Z" data-local-date>17 December</time>' +
    '<time datetime="2026-12-17">17 December</time>';
  showLocalDates(root, new Date("2026-12-20T12:00:00Z"), "America/Los_Angeles");
  const [marked, unmarked] = root.querySelectorAll("time");
  expect(marked.textContent).toBe("16 December");
  expect(unmarked.textContent).toBe("17 December");
});

test("saveTimeZone saves the time zone in a cookie", () => {
  saveTimeZone(document, "America/New_York");
  expect(document.cookie).toContain("timezone=America/New_York");
});

test.each([
  ["2027-01-01", "Today"],
  ["2026-12-31", "Yesterday, Thursday"],
  ["2026-12-14", "Monday, 18 days ago"],
  ["2026-12-01", "Tuesday, 31 days ago"],
  ["2026-11-30", "Monday, over a month ago"],
  ["2025-12-31", "Wednesday, over a month ago"],
  ["2025-12-30", "Tuesday, over a year ago"],
  ["2027-01-02", "Saturday, in the future"],
  ["", "No date picked"],
])("dayInWords calls %s %s on 1 January 2027", (day, words) => {
  expect(dayInWords(day, "2027-01-01")).toBe(words);
});

test("the line under a date follows it, and Use today shows only on another day", () => {
  vi.stubEnv("TZ", "America/Los_Angeles");
  const root = document.createElement("div");
  root.innerHTML =
    '<div><input type="date" value="2027-01-02">' +
    '<p data-day-in-words hidden><span tabindex="-1"></span><button type="button">Use today</button></p></div>';
  document.body.append(root);
  const input = root.querySelector("input")!;
  const line = root.querySelector("p")!;
  const words = line.querySelector("span")!;
  const useToday = line.querySelector("button")!;
  let now = new Date("2027-01-02T03:30:00Z");
  showDayInWords(root, () => now);
  expect(line.hidden).toBe(false);
  expect(words.textContent).toBe("Saturday, in the future");
  expect(useToday.hidden).toBe(false);
  input.value = "2026-12-14";
  input.dispatchEvent(new Event("input"));
  expect(words.textContent).toBe("Monday, 18 days ago");
  expect(useToday.hidden).toBe(false);
  useToday.click();
  expect(input.value).toBe("2027-01-01");
  expect(words.textContent).toBe("Today");
  expect(useToday.hidden).toBe(true);
  expect(document.activeElement).toBe(words);
  input.value = "2026-12-31";
  dispatchEvent(new Event("pageshow"));
  expect(words.textContent).toBe("Yesterday, Thursday");
  now = new Date("2027-01-03T03:30:00Z");
  document.dispatchEvent(new Event("visibilitychange"));
  expect(words.textContent).toBe("Thursday, 2 days ago");
  root.remove();
  vi.unstubAllEnvs();
});

test("submitOnChange submits the form when the marked menu changes", () => {
  const form = document.createElement("form");
  form.innerHTML =
    "<select data-submit-on-change><option>Personal</option></select><select><option>Dal</option></select>";
  const submit = vi.spyOn(form, "requestSubmit").mockImplementation(() => {});
  submitOnChange(form);
  const [space, recipe] = form.querySelectorAll("select");
  recipe.dispatchEvent(new Event("change"));
  expect(submit).not.toHaveBeenCalled();
  space.dispatchEvent(new Event("change"));
  expect(submit).toHaveBeenCalledOnce();
});

test("removeBrokenPhotos removes a photo that already failed or fails later, and no other", () => {
  const root = document.createElement("div");
  root.innerHTML =
    '<img class="photo" src="/gone.jpg"><img class="photo" src="/late.jpg"><img class="photo" src="/dal.jpg">';
  const [gone, late, dal] = root.querySelectorAll("img");
  const loaded = (img: HTMLImageElement, complete: boolean, naturalWidth: number) =>
    Object.defineProperties(img, { complete: { value: complete }, naturalWidth: { value: naturalWidth } });
  loaded(gone, true, 0);
  loaded(late, false, 0);
  loaded(dal, true, 400);
  removeBrokenPhotos(root);
  late.dispatchEvent(new Event("error"));
  expect([...root.children]).toEqual([dal]);
});

describe("the open space menu", () => {
  const root = document.createElement("div");
  const at = (name: string) => [...root.querySelectorAll("a")].find((a) => a.textContent === name)!;
  const press = (key: string) =>
    document.activeElement!.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true }));
  let menu: HTMLDetailsElement;
  closeMenuFromKeyboard(document);

  beforeEach(() => {
    root.innerHTML =
      '<a href="/calendar?year=2026">December 2026</a>' +
      '<details data-menu open><summary tabindex="0">All spaces</summary><a href="/calendar?space=self">Personal</a></details>' +
      '<a href="/calendar">Today</a>';
    document.body.append(root);
    menu = root.querySelector("details")!;
    at("Personal").focus();
  });
  afterEach(() => root.remove());

  test("closes on Escape, with the keyboard back on what opened it", () => {
    press("ArrowDown");
    expect(menu.open).toBe(true);
    press("Escape");
    expect(menu.open).toBe(false);
    expect(document.activeElement).toBe(menu.querySelector("summary"));
  });

  test("stays open while the keyboard is in it", () => {
    menu.querySelector("summary")!.focus();
    expect(menu.open).toBe(true);
  });

  test.each(["December 2026", "Today"])("closes when the keyboard moves on to %s, and leaves it there", (name) => {
    at(name).focus();
    expect(menu.open).toBe(false);
    expect(document.activeElement).toBe(at(name));
  });

  test("leaves the keyboard alone on Escape once it's closed", () => {
    at("Today").focus();
    press("Escape");
    expect(document.activeElement).toBe(at("Today"));
  });
});
