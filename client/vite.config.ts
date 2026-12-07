import { defineConfig } from "vite";

const target = process.env.NAHUIN_SERVER_URL ?? "http://localhost:8080";

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: false,
    proxy: {
      "/dev": {
        target,
        changeOrigin: true
      },
      "/healthz": {
        target,
        changeOrigin: true
      },
      "/world-bundle": {
        target,
        changeOrigin: true
      },
      "/ws": {
        target,
        ws: true,
        changeOrigin: true
      }
    }
  }
});
