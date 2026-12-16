export function markScripted(root: HTMLElement): void {
  root.classList.add("js");
}

markScripted(document.documentElement);
