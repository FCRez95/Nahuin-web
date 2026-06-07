import type { GameplayMap } from "../../shared/types";

export async function loadMap(mapPath = "/maps/zone_1.json"): Promise<GameplayMap> {
  const response = await fetch(mapPath);
  if (!response.ok) {
    throw new Error(`Failed to load map ${mapPath}: ${response.status}`);
  }

  return (await response.json()) as GameplayMap;
}

export function mapPathForZone(zoneId: string) {
  return `/maps/${encodeURIComponent(zoneId)}.json`;
}
