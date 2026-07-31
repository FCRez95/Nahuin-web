import embeddedRegistry from "../registry/data/registry.json";
import embeddedMonsterLairs from "../world/data/monster-lairs.json";
import embeddedNPCPlacements from "../world/data/npc-placements.json";
import type { MapSource } from "../maps/mapSource";
import {
  validateAndCanonicalizeSavedWorldContent,
  type SavedWorldContentV2,
  type WorldContentSource
} from "./savedWorldContent";

const CONTENT_ENDPOINT = "/__world-builder/content";

export class DevelopmentWorldContentSource implements WorldContentSource {
  async loadAllContent() {
    const response = await fetch(CONTENT_ENDPOINT, { cache: "no-store" });
    const body = (await response.json().catch(() => undefined)) as
      | ({ error?: unknown } & Partial<SavedWorldContentV2>)
      | undefined;
    if (!response.ok) {
      const detail =
        typeof body?.error === "string"
          ? body.error
          : `${response.status} ${response.statusText}`;
      throw new Error(`World content repository request failed: ${detail}`);
    }
    return validateAndCanonicalizeSavedWorldContent(body);
  }
}

export class EmbeddedWorldContentSource implements WorldContentSource {
  constructor(private readonly mapSource: MapSource) {}

  async loadAllContent() {
    return validateAndCanonicalizeSavedWorldContent({
      maps: await this.mapSource.loadAll(),
      registry: embeddedRegistry,
      npcPlacements: embeddedNPCPlacements,
      monsterLairs: embeddedMonsterLairs
    });
  }
}
