import { expect, test } from "vitest";
import { markScripted } from "./main";

test("markScripted adds the js class", () => {
  const root = document.createElement("html");
  markScripted(root);
  expect(root.classList.contains("js")).toBe(true);
});
