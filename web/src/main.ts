import "./styles.css";

// markScripted adds the "js" class to root, so CSS can style what only works
// with the script running.
export function markScripted(root: HTMLElement): void {
  root.classList.add("js");
}

markScripted(document.documentElement);
