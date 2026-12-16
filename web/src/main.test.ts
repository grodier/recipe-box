import { expect, test, vi } from "vitest";
import { enableTouchActive, markScripted } from "./main";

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
