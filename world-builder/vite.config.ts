import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import { mapRepositoryPlugin } from "./src/repository/viteMapRepositoryPlugin";

export default defineConfig({
  plugins: [
    mapRepositoryPlugin(
      fileURLToPath(new URL("./src/maps/data", import.meta.url))
    )
  ],
  server: {
    host: "127.0.0.1",
    port: 5174,
    strictPort: true,
    watch: {
      ignored: ["**/src/maps/data/*.json"]
    }
  }
});
