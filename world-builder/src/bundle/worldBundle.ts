import type { GameplayMap, MapTile } from "../maps/types";
import { validateGameplayMap } from "../maps/validateMap";

const TILE_SIZE = 64;
const MAX_SAFE_MAP_DIMENSION = Math.floor(
  Number.MAX_SAFE_INTEGER / TILE_SIZE
);
const ZONE_ID_PATTERN = /^[a-z][a-z0-9_]*$/;
const SHA256_PATTERN = /^[0-9a-f]{64}$/;

export const WORLD_BUNDLE_SCHEMA_VERSION = 1 as const;
export const WORLD_BUNDLE_ZONE_IDS = [
  "rookguard_zone1",
  "rookguard_zone2",
  "zone_1"
] as const;

export type WorldBundleV1 = {
  schemaVersion: typeof WORLD_BUNDLE_SCHEMA_VERSION;
  revision: string;
  checksum: string;
  maps: GameplayMap[];
};

export type WorldBundleArtifact = {
  bundle: WorldBundleV1;
  canonicalPayload: string;
  json: string;
  filename: string;
  totalTileCount: number;
};

export type LegacyWorldBundleArtifact = WorldBundleArtifact;

export type Sha256Hex = (value: string) => Promise<string>;

export async function createWorldBundle(
  inputMaps: readonly unknown[],
  hash: Sha256Hex = sha256Hex
): Promise<WorldBundleArtifact> {
  const maps = validateAndCanonicalizeWorldMaps(inputMaps);
  const checksumPayload = {
    schemaVersion: WORLD_BUNDLE_SCHEMA_VERSION,
    maps
  };
  const canonicalPayload = JSON.stringify(checksumPayload);
  const digest = (await hash(canonicalPayload)).toLowerCase();
  if (!SHA256_PATTERN.test(digest)) {
    throw new Error("SHA-256 hashing returned an invalid digest.");
  }

  const contentId = digest.slice(0, 12);
  const revision = `world-${contentId}`;
  const bundle: WorldBundleV1 = {
    schemaVersion: WORLD_BUNDLE_SCHEMA_VERSION,
    revision,
    checksum: `sha256:${digest}`,
    maps
  };

  return {
    bundle,
    canonicalPayload,
    json: `${JSON.stringify(bundle, null, 2)}\n`,
    filename: `nahuin-world-${contentId}.json`,
    totalTileCount: maps.reduce((total, map) => total + map.tiles.length, 0)
  };
}

export const createLegacyWorldBundle = createWorldBundle;

export function validateAndCanonicalizeWorldMaps(
  inputMaps: readonly unknown[]
): GameplayMap[] {
  const maps = inputMaps.map((input, index) =>
    validateAndCanonicalizeMap(input, index)
  );
  const byZoneId = new Map<string, GameplayMap>();

  for (const map of maps) {
    if (byZoneId.has(map.zoneId)) {
      throw new Error(`World Bundle contains duplicate zone "${map.zoneId}".`);
    }
    byZoneId.set(map.zoneId, map);
  }

  const expected = new Set<string>(WORLD_BUNDLE_ZONE_IDS);
  const missing = WORLD_BUNDLE_ZONE_IDS.filter(
    (zoneId) => !byZoneId.has(zoneId)
  );
  const unexpected = [...byZoneId.keys()]
    .filter((zoneId) => !expected.has(zoneId))
    .sort();

  if (missing.length > 0 || unexpected.length > 0) {
    const details = [
      missing.length > 0 ? `missing ${missing.join(", ")}` : "",
      unexpected.length > 0 ? `unexpected ${unexpected.join(", ")}` : ""
    ]
      .filter(Boolean)
      .join("; ");
    throw new Error(
      `World Bundle must contain exactly the three owned zones (${details}).`
    );
  }

  return [...byZoneId.values()].sort((left, right) =>
    left.zoneId < right.zoneId ? -1 : left.zoneId > right.zoneId ? 1 : 0
  );
}

export async function sha256Hex(value: string): Promise<string> {
  const subtle = globalThis.crypto?.subtle;
  if (!subtle) {
    throw new Error("This browser does not provide Web Crypto SHA-256.");
  }

  const digest = await subtle.digest("SHA-256", new TextEncoder().encode(value));
  return [...new Uint8Array(digest)]
    .map((byte) => byte.toString(16).padStart(2, "0"))
    .join("");
}

function validateAndCanonicalizeMap(
  input: unknown,
  index: number
): GameplayMap {
  const record = readRecord(input, `World Bundle map ${index}`);
  const zoneId = record.zoneId;
  if (typeof zoneId !== "string" || !ZONE_ID_PATTERN.test(zoneId)) {
    throw new Error(
      `World Bundle map ${index} has malformed zoneId; use lowercase letters, numbers, and underscores.`
    );
  }

  const map = validateGameplayMap(input, zoneId);
  validateSafeDimension(map.width, "width", zoneId);
  validateSafeDimension(map.height, "height", zoneId);

  return {
    zoneId: map.zoneId,
    width: map.width,
    height: map.height,
    originX: map.originX,
    originY: map.originY,
    tiles: map.tiles
      .map(canonicalTile)
      .sort((left, right) => left.y - right.y || left.x - right.x)
  };
}

function canonicalTile(tile: MapTile): MapTile {
  return {
    x: tile.x,
    y: tile.y,
    tileId: tile.tileId,
    walkable: tile.walkable
  };
}

function validateSafeDimension(
  value: number,
  field: "width" | "height",
  zoneId: string
) {
  if (!Number.isSafeInteger(value)) {
    throw new Error(
      `Map "${zoneId}" field "${field}" must be a safe integer.`
    );
  }
  if (value > MAX_SAFE_MAP_DIMENSION) {
    throw new Error(
      `Map "${zoneId}" field "${field}" is too large for 64-pixel map coordinates.`
    );
  }
}

function readRecord(
  value: unknown,
  label: string
): Record<string, unknown> {
  if (typeof value !== "object" || value === null || Array.isArray(value)) {
    throw new Error(`${label} must be a JSON object.`);
  }
  return value as Record<string, unknown>;
}
