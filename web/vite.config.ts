import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      // In development the page and the server have different ports. The browser sees only the port of Vite.
      "/api": "http://127.0.0.1:8080",
    },
  },
  test: {
    environment: "jsdom",
    // Without this, a test that reads a style file gets an empty text.
    css: true,
    setupFiles: "./src/testWindow.ts",
  },
});
