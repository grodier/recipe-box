import "./tokens.css";
import "./styles.css";

export function markScripted(root: HTMLElement): void {
  root.classList.add("js");
}

// Mobile Safari applies :active only when a touch listener exists, so without
// one buttons don't press into their shadow when tapped.
export function enableTouchActive(doc: Document): void {
  doc.addEventListener("touchstart", () => {}, { passive: true });
}

markScripted(document.documentElement);
enableTouchActive(document);
