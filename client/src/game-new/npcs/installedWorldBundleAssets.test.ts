import { access, readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { actionNPCVisual } from "./actionNPCVisuals";
import { instructorVisual } from "./instructorVisuals";
import { merchantNPCVisual } from "./merchantNPCVisuals";
import { questGiverVisual } from "./questGiverVisuals";

type InstalledRegistryProjection = {
  registry: {
    items: Array<{ itemId: string }>;
    npcs: Array<{ npcId: string; visualId: string }>;
  };
};

const installedBundlePath = fileURLToPath(
  new URL("../../../../server/data/world/nahuin-world.json", import.meta.url)
);
const itemAssetDirectory = fileURLToPath(
  new URL("../../../public/assets/items/", import.meta.url)
);

describe("installed World Bundle client assets", () => {
  it("resolves every authored item and NPC visual without fallback rendering", async () => {
    const bundle = JSON.parse(
      await readFile(installedBundlePath, "utf8")
    ) as InstalledRegistryProjection;

    for (const item of bundle.registry.items) {
      await expect(
        access(`${itemAssetDirectory}${item.itemId}.png`)
      ).resolves.toBeUndefined();
    }

    for (const npc of bundle.registry.npcs) {
      expect(
        supportsInstalledNPCVisual(npc.visualId),
        `${npc.npcId} uses unsupported visual ${npc.visualId}`
      ).toBe(true);
    }
  });
});

function supportsInstalledNPCVisual(visualId: string): boolean {
  return (
    visualId === "rookguard_gateway_crystal" ||
    visualId === "rookguard_crys" ||
    actionNPCVisual(visualId) !== undefined ||
    instructorVisual(visualId) !== undefined ||
    merchantNPCVisual(visualId) !== undefined ||
    questGiverVisual(visualId) !== undefined
  );
}
