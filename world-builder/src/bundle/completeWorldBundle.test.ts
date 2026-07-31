import { createHash } from "node:crypto";
import { describe, expect, it } from "vitest";
import rookguardZone1 from "../maps/data/rookguard_zone1.json";
import rookguardZone2 from "../maps/data/rookguard_zone2.json";
import zone1 from "../maps/data/zone_1.json";
import registry from "../registry/data/registry.json";
import monsterLairs from "../world/data/monster-lairs.json";
import npcPlacements from "../world/data/npc-placements.json";
import {
  createCompleteWorldBundle
} from "./completeWorldBundle";
import { createWorldBundle } from "./worldBundle";

describe("complete World Bundle construction", () => {
  it("contains every canonical saved-content section in fixed root order", async () => {
    const input = savedContent();
    input.maps.reverse();
    input.registry.items.reverse();
    input.npcPlacements.placements.reverse();
    input.monsterLairs.lairs.reverse();
    const authoredLocationOrder =
      input.monsterLairs.lairs[0]!.locations.map(
        ({ locationId }) => locationId
      );

    const artifact = await createCompleteWorldBundle(input);

    expect(Object.keys(artifact.bundle)).toEqual([
      "schemaVersion",
      "revision",
      "checksum",
      "maps",
      "registry",
      "npcPlacements",
      "monsterLairs"
    ]);
    expect(artifact.bundle.schemaVersion).toBe(2);
    expect(artifact.bundle.maps.map(({ zoneId }) => zoneId)).toEqual([
      "rookguard_zone1",
      "rookguard_zone2",
      "zone_1"
    ]);
    expect(
      artifact.bundle.registry.items.map(({ itemId }) => itemId)
    ).toEqual(
      [...artifact.bundle.registry.items]
        .map(({ itemId }) => itemId)
        .sort()
    );
    expect(
      artifact.bundle.npcPlacements.placements.map(
        ({ placementId }) => placementId
      )
    ).toEqual(
      [...artifact.bundle.npcPlacements.placements]
        .map(({ placementId }) => placementId)
        .sort()
    );
    expect(
      artifact.bundle.monsterLairs.lairs.map(({ lairId }) => lairId)
    ).toEqual(
      [...artifact.bundle.monsterLairs.lairs]
        .map(({ lairId }) => lairId)
        .sort()
    );
    const matchingLair = artifact.bundle.monsterLairs.lairs.find(
      ({ lairId }) => lairId === input.monsterLairs.lairs[0]!.lairId
    );
    expect(
      matchingLair?.locations.map(({ locationId }) => locationId)
    ).toEqual(authoredLocationOrder);
    expect(artifact.json.endsWith("\n")).toBe(true);
    expect(artifact.json.endsWith("\n\n")).toBe(false);
  });

  it("is byte deterministic and matches an independent SHA-256 calculation", async () => {
    const first = await createCompleteWorldBundle(savedContent());
    const second = await createCompleteWorldBundle(savedContent());
    const independent = createHash("sha256")
      .update(first.canonicalPayload, "utf8")
      .digest("hex");

    expect(second).toEqual(first);
    expect(first.bundle.checksum).toBe(`sha256:${independent}`);
    expect(first.bundle.revision).toBe(
      `world-${independent.slice(0, 12)}`
    );
    expect(first.filename).toBe(
      `nahuin-world-${independent.slice(0, 12)}.json`
    );
  });

  it("reports aggregate counts from every exported section", async () => {
    const input = savedContent();
    const artifact = await createCompleteWorldBundle(input);
    const locations = input.monsterLairs.lairs.flatMap(
      ({ locations }) => locations
    );
    const populations = locations.flatMap(
      ({ populations }) => populations
    );

    expect(artifact.summary).toEqual({
      mapCount: input.maps.length,
      tileCount: input.maps.reduce(
        (total, map) => total + map.tiles.length,
        0
      ),
      npcDefinitionCount: input.registry.npcs.length,
      itemDefinitionCount: input.registry.items.length,
      monsterDefinitionCount: input.registry.monsters.length,
      questDefinitionCount: input.registry.quests.length,
      npcPlacementCount: input.npcPlacements.placements.length,
      monsterLairCount: input.monsterLairs.lairs.length,
      respawnLocationCount: locations.length,
      monsterPopulationCount: populations.length,
      spawnPointCount: populations.reduce(
        (total, population) => total + population.spawnPoints.length,
        0
      )
    });
  });

  it("changes the content address for changes in every content section", async () => {
    const baseline = await createCompleteWorldBundle(savedContent());
    const changedMap = savedContent();
    const zone = changedMap.maps.find(({ zoneId }) => zoneId === "zone_1")!;
    const grass = zone.tiles.find(({ tileId }) => tileId === "grass")!;
    grass.tileId = "dirt";
    grass.walkable = true;

    const changedRegistry = savedContent();
    changedRegistry.registry.items[0]!.description += " Updated.";

    const changedPlacements = savedContent();
    changedPlacements.npcPlacements.placements[0]!.placementId += "_changed";

    const changedLairs = savedContent();
    const anchor = changedLairs.monsterLairs.lairs[0]!.position;
    anchor.x = anchor.x === 0 ? 1 : 0;

    for (const changed of [
      changedMap,
      changedRegistry,
      changedPlacements,
      changedLairs
    ]) {
      const artifact = await createCompleteWorldBundle(changed);
      expect(artifact.bundle.checksum).not.toBe(baseline.bundle.checksum);
      expect(artifact.bundle.revision).not.toBe(baseline.bundle.revision);
    }
  });

  it("rejects cross-content errors and invalid hashing", async () => {
    const missingNPC = savedContent();
    missingNPC.npcPlacements.placements[0]!.npcId = "missing_npc";
    await expect(
      createCompleteWorldBundle(missingNPC)
    ).rejects.toThrow(/missing NPC definition/);

    const missingMonster = savedContent();
    missingMonster.monsterLairs.lairs[0]!.locations[0]!
      .populations[0]!.monsterId = "missing_monster";
    await expect(
      createCompleteWorldBundle(missingMonster)
    ).rejects.toThrow(/missing monster definition/);

    await expect(
      createCompleteWorldBundle(savedContent(), async () => "bad")
    ).rejects.toThrow(/invalid digest/);
  });

  it("leaves the legacy v1 output independent from non-map content", async () => {
    const before = savedContent();
    const after = savedContent();
    after.registry.items[0]!.description += " Not part of v1.";
    after.npcPlacements.placements[0]!.placementId += "_not_in_v1";
    after.monsterLairs.lairs[0]!.position.x += 1;

    const first = await createWorldBundle(before.maps);
    const second = await createWorldBundle(after.maps);

    expect(second.json).toBe(first.json);
    expect(second.bundle.checksum).toBe(first.bundle.checksum);
  });
});

function savedContent() {
  return structuredClone({
    maps: [rookguardZone1, rookguardZone2, zone1],
    registry,
    npcPlacements,
    monsterLairs
  });
}
