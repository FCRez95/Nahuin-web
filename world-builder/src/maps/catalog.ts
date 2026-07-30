import type { GameplayMap } from "./types";
import { validateGameplayMap } from "./validateMap";

type MapModule = {
  default: unknown;
};

export type MapCatalogEntry = {
  zoneId: string;
  displayName: string;
  load: () => Promise<GameplayMap>;
};

function catalogEntry(
  zoneId: string,
  displayName: string,
  importer: () => Promise<MapModule>
): MapCatalogEntry {
  return {
    zoneId,
    displayName,
    load: async () => {
      const module = await importer();
      return validateGameplayMap(module.default, zoneId);
    }
  };
}

export const MAP_CATALOG: readonly MapCatalogEntry[] = [
  catalogEntry(
    "rookguard_zone1",
    "RookGuard Gateway Crystal",
    () => import("./data/rookguard_zone1.json")
  ),
  catalogEntry(
    "rookguard_zone2",
    "RookGuard Gateway Crystal — Stage 2",
    () => import("./data/rookguard_zone2.json")
  ),
  catalogEntry("zone_1", "Zone 1", () => import("./data/zone_1.json"))
];
