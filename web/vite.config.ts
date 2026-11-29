import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// During `npm run dev`, forward API calls to the Go server on :8080.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
});
