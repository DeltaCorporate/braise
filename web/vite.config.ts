import preact from "@preact/preset-vite";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [preact()],
  build: {
    outDir: "../internal/webui/dist",
    emptyOutDir: true,
    // Everything stays a file: the CSP refuses data: scripts and styles.
    assetsInlineLimit: 0,
    modulePreload: { polyfill: false },
  },
  server: {
    port: 5180,
    proxy: { "/api": { target: "https://localhost:8443", secure: false, ws: true } },
  },
});
