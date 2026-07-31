import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import { mapRepositoryPlugin } from "./src/repository/viteMapRepositoryPlugin";

export default defineConfig({
  plugins: [
    mapRepositoryPlugin(
      fileURLToPath(new URL("./src/maps/data", import.meta.url)),
      fileURLToPath(
        new URL("./src/registry/data/registry.json", import.meta.url)
      ),
      fileURLToPath(
        new URL("./src/world/data/npc-placements.json", import.meta.url)
      ),
      fileURLToPath(
        new URL("./src/world/data/monster-lairs.json", import.meta.url)
      )
    )
  ],
  server: {
    host: "127.0.0.1",
    port: 5174,
    strictPort: true,
    watch: {
      ignored: [
        "**/src/maps/data/*.json",
        "**/src/registry/data/registry.json",
        "**/src/world/data/npc-placements.json",
        "**/src/world/data/monster-lairs.json"
      ]
    }
  }
});
