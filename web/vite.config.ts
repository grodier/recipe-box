/// <reference types="vitest/config" />
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";

// Vite only builds (vite build, vite build --watch): Go renders every page and
// serves the build under /static, reading .vite/manifest.json to link each
// file by its hashed name (internal/assets).
export default defineConfig({
  root: fileURLToPath(new URL(".", import.meta.url)),
  base: "/static/",
  build: {
    outDir: "dist",
    emptyOutDir: true,
    manifest: true,
    rolldownOptions: {
      input: ["src/main.ts"],
    },
  },
  test: {
    environment: "happy-dom",
  },
});
