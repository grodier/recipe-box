import { expect, test, vi } from "vitest";
import {
  enableDateButtons,
  enableTouchActive,
  localDate,
  markScripted,
  saveTimeZone,
  showLocalDates,
  submitOnChange,
  useLocalToday,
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

test("useLocalToday corrects the server's day to the reader's, and keeps a date they picked", () => {
  vi.stubEnv("TZ", "America/Los_Angeles");
  const root = document.createElement("div");
  root.innerHTML =
    '<input type="date" value="2026-12-08" data-local-today>'.repeat(2) + '<input type="date" value="2026-12-08">';
  const [fresh, picked, asked] = root.querySelectorAll("input");
  picked.value = "2026-12-05";
  useLocalToday(root, new Date("2026-12-08T07:30:00Z"));
  expect(fresh.value).toBe("2026-12-07");
  expect(picked.value).toBe("2026-12-05");
  expect(asked.value).toBe("2026-12-08");
  vi.unstubAllEnvs();
});

test("date buttons set the date and mark the one it matches", () => {
  vi.stubEnv("TZ", "America/Los_Angeles");
  const root = document.createElement("div");
  root.innerHTML =
    '<div><input type="date" value="2027-01-01"><div data-date-buttons><button data-days-ago="0">Today</button>' +
    '<button data-days-ago="1">Yesterday</button><button data-date="2026-12-14">Mon 14 Dec</button></div></div>';
  const input = root.querySelector("input")!;
  const [today, yesterday, selected] = root.querySelectorAll("button");
  const chosen = () => [...root.querySelectorAll('[aria-pressed="true"]')].map((b) => b.textContent);
  enableDateButtons(root, () => new Date("2027-01-02T03:30:00Z"));
  expect(chosen()).toEqual(["Today"]);
  yesterday.click();
  expect(input.value).toBe("2026-12-31");
  expect(chosen()).toEqual(["Yesterday"]);
  selected.click();
  expect(input.value).toBe("2026-12-14");
  expect(chosen()).toEqual(["Mon 14 Dec"]);
  input.value = "2026-12-20";
  input.dispatchEvent(new Event("input"));
  expect(chosen()).toEqual([]);
  today.click();
  expect(input.value).toBe("2027-01-01");
  input.value = "2026-12-14";
  dispatchEvent(new Event("pageshow"));
  expect(chosen()).toEqual(["Mon 14 Dec"]);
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
