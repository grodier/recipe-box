/// <reference types="vitest/config" />
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";

export default defineConfig({
  root: fileURLToPath(new URL(".", import.meta.url)),
  base: "/static/",
  build: {
    outDir: "dist",
    emptyOutDir: true,
    manifest: true,
    rolldownOptions: {
      // Stylesheets are entries of their own, never imported by scripts.
      input: ["src/styles.css", "src/main.ts"],
    },
  },
  test: {
    environment: "happy-dom",
  },
});
