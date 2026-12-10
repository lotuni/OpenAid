import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  server: {
    // バックエンド(Go + Echo)へのプロキシ用。ポートは必要に応じて変更
    proxy: { "/api": "http://localhost:8080" },
  },
});
