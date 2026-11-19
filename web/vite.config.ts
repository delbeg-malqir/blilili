import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig(({ command }) => ({
  plugins: [react()],
  base: command === "build" ? "/static/" : "/",
  build: {
    outDir: process.env.WEB_OUT || "../internal/web/static",
    emptyOutDir: false,
    assetsDir: "app",
    target: "es2020",
    sourcemap: false,
  },
  server: {
    port: 5173,
    proxy: {
      "/api": "http://127.0.0.1:8787",
      "/healthz": "http://127.0.0.1:8787",
      "/static": "http://127.0.0.1:8787",
      "/admin": "http://127.0.0.1:8787",
    },
  },
}));
