import type { GameplayMap, MapTile } from "../../shared/types";

export const WORLD_BUNDLE_SCHEMA_VERSION = 1 as const;
export const WORLD_BUNDLE_ZONE_IDS = [
  "rookguard_zone1",
  "rookguard_zone2",
  "zone_1"
] as const;

export type ClientWorldMapBundleV1 = {
  schemaVersion: typeof WORLD_BUNDLE_SCHEMA_VERSION;
  worldRevision: string;
  checksum: string;
  maps: GameplayMap[];
};

const TILE_SIZE = 64;
const MAX_SAFE_MAP_DIMENSION = Math.floor(Number.MAX_SAFE_INTEGER / TILE_SIZE);
const ZONE_ID_PATTERN = /^[a-z][a-z0-9_]*$/;
const REVISION_PATTERN = /^world-[0-9a-f]{12}$/;
const CHECKSUM_PATTERN = /^sha256:[0-9a-f]{64}$/;
const SUPPORTED_TERRAIN = new Set(["dirt", "grass", "sand", "stone", "water"]);

type Sha256Hex = (value: string) => Promise<string>;
type FetchWorldBundle = (
  input: RequestInfo | URL,
  init?: RequestInit
) => Promise<Response>;

export class WorldBundleRegistry {
  readonly schemaVersion = WORLD_BUNDLE_SCHEMA_VERSION;
  readonly worldRevision: string;
  readonly checksum: string;
  private readonly mapsByZone: ReadonlyMap<string, GameplayMap>;

  constructor(
    worldRevision: string,
    checksum: string,
    maps: readonly GameplayMap[]
  ) {
    this.worldRevision = worldRevision;
    this.checksum = checksum;
    this.mapsByZone = new Map(maps.map((map) => [map.zoneId, map]));
  }

  mapForZone(zoneId: string): GameplayMap {
    const map = this.mapsByZone.get(zoneId);
    if (!map) {
      throw new Error(
        `Active World Bundle does not contain snapshot zone "${zoneId}".`
      );
    }
    return map;
  }

  mapCount() {
    return this.mapsByZone.size;
  }
}

export interface WorldBundleRepository {
  load(): Promise<WorldBundleRegistry>;
}

export class HttpWorldBundleRepository implements WorldBundleRepository {
  private loadPromise?: Promise<WorldBundleRegistry>;

  constructor(
    private readonly fetchWorldBundle: FetchWorldBundle = (input, init) =>
      globalThis.fetch(input, init),
    private readonly url = "/world-bundle"
  ) {}

  load(): Promise<WorldBundleRegistry> {
    this.loadPromise ??= this.fetchAndValidate();
    return this.loadPromise;
  }

  private async fetchAndValidate() {
    const response = await this.fetchWorldBundle(this.url, {
      cache: "no-store"
    });
    if (!response.ok) {
      throw new Error(
        `Failed to load World Bundle: HTTP ${response.status}.`
      );
    }

    let input: unknown;
    try {
      input = JSON.parse(await response.text());
    } catch {
      throw new Error("World Bundle response is not valid JSON.");
    }
    return validateWorldBundle(input);
  }
}

export async function validateWorldBundle(
  input: unknown,
  hash: Sha256Hex = sha256Hex
): Promise<WorldBundleRegistry> {
  const bundle = record(input, "World Bundle");
  exactFields(bundle, "World Bundle", [
    "schemaVersion",
    "worldRevision",
    "checksum",
    "maps"
  ]);
  if (bundle.schemaVersion !== WORLD_BUNDLE_SCHEMA_VERSION) {
    throw new Error(
      `Unsupported World Bundle schemaVersion ${String(bundle.schemaVersion)}.`
    );
  }
  if (
    typeof bundle.worldRevision !== "string" ||
    !REVISION_PATTERN.test(bundle.worldRevision)
  ) {
    throw new Error("World Bundle worldRevision is malformed.");
  }
  if (
    typeof bundle.checksum !== "string" ||
    !CHECKSUM_PATTERN.test(bundle.checksum)
  ) {
    throw new Error("World Bundle checksum is malformed.");
  }
  if (!Array.isArray(bundle.maps)) {
    throw new Error('World Bundle field "maps" must be an array.');
  }

  const maps = bundle.maps.map(validateMap);
  if (maps.length !== WORLD_BUNDLE_ZONE_IDS.length) {
    throw new Error("World Bundle v1 must contain exactly three maps.");
  }
  for (let index = 0; index < WORLD_BUNDLE_ZONE_IDS.length; index += 1) {
    const expectedZoneId = WORLD_BUNDLE_ZONE_IDS[index];
    if (maps[index]?.zoneId !== expectedZoneId) {
      throw new Error(
        `World Bundle map ${index} must be canonical zone "${expectedZoneId}".`
      );
    }
  }

  const canonicalPayload = JSON.stringify({
    schemaVersion: WORLD_BUNDLE_SCHEMA_VERSION,
    worldRevision: bundle.worldRevision,
    maps
  });
  const digest = (await hash(canonicalPayload)).toLowerCase();
  if (!/^[0-9a-f]{64}$/.test(digest)) {
    throw new Error("World Bundle SHA-256 returned an invalid digest.");
  }
  const expectedChecksum = `sha256:${digest}`;
  if (bundle.checksum !== expectedChecksum) {
    throw new Error(
      "World Bundle checksum does not match its revision and map content."
    );
  }

  return new WorldBundleRegistry(
    bundle.worldRevision,
    bundle.checksum,
    maps
  );
}

async function sha256Hex(value: string) {
  const subtle = globalThis.crypto?.subtle;
  if (!subtle) {
    throw new Error("This browser does not provide Web Crypto SHA-256.");
  }
  const digest = await subtle.digest(
    "SHA-256",
    new TextEncoder().encode(value)
  );
  return [...new Uint8Array(digest)]
    .map((byte) => byte.toString(16).padStart(2, "0"))
    .join("");
}

function validateMap(input: unknown, index: number): GameplayMap {
  const value = record(input, `World Bundle map ${index}`);
  exactFields(value, `World Bundle map ${index}`, [
    "zoneId",
    "width",
    "height",
    "originX",
    "originY",
    "tiles"
  ]);
  if (
    typeof value.zoneId !== "string" ||
    !ZONE_ID_PATTERN.test(value.zoneId)
  ) {
    throw new Error(`World Bundle map ${index} has malformed zoneId.`);
  }
  const width = positiveSafeDimension(value.width, "width", value.zoneId);
  const height = positiveSafeDimension(value.height, "height", value.zoneId);
  const originX = integer(value.originX, "originX", value.zoneId);
  const originY = integer(value.originY, "originY", value.zoneId);
  if (originX !== 0 || originY !== 0) {
    throw new Error(
      `World Bundle map "${value.zoneId}" has unsupported origin.`
    );
  }
  if (!Array.isArray(value.tiles)) {
    throw new Error(
      `World Bundle map "${value.zoneId}" field "tiles" must be an array.`
    );
  }

  const occupied = new Set<string>();
  let previous: MapTile | undefined;
  const tiles = value.tiles.map((tile, tileIndex) => {
    const validated = validateTile(
      tile,
      tileIndex,
      value.zoneId as string,
      width,
      height,
      occupied
    );
    if (
      previous &&
      (validated.y < previous.y ||
        (validated.y === previous.y && validated.x < previous.x))
    ) {
      throw new Error(
        `World Bundle map "${value.zoneId}" tiles are not in canonical y/x order.`
      );
    }
    previous = validated;
    return validated;
  });

  return {
    zoneId: value.zoneId,
    width,
    height,
    originX,
    originY,
    tiles
  };
}

function validateTile(
  input: unknown,
  index: number,
  zoneId: string,
  width: number,
  height: number,
  occupied: Set<string>
): MapTile {
  const value = record(input, `World Bundle map "${zoneId}" tile ${index}`);
  exactFields(value, `World Bundle map "${zoneId}" tile ${index}`, [
    "x",
    "y",
    "tileId",
    "walkable"
  ]);
  const x = integer(value.x, `tile ${index} x`, zoneId);
  const y = integer(value.y, `tile ${index} y`, zoneId);
  if (x < 0 || x >= width || y < 0 || y >= height) {
    throw new Error(
      `World Bundle map "${zoneId}" tile (${x}, ${y}) is out of bounds.`
    );
  }
  const cell = `${x},${y}`;
  if (occupied.has(cell)) {
    throw new Error(
      `World Bundle map "${zoneId}" contains duplicate tile coordinate (${x}, ${y}).`
    );
  }
  occupied.add(cell);
  if (
    typeof value.tileId !== "string" ||
    !SUPPORTED_TERRAIN.has(value.tileId)
  ) {
    throw new Error(
      `World Bundle map "${zoneId}" tile (${x}, ${y}) has unsupported terrain.`
    );
  }
  if (typeof value.walkable !== "boolean") {
    throw new Error(
      `World Bundle map "${zoneId}" tile (${x}, ${y}) walkable must be boolean.`
    );
  }
  return {
    x,
    y,
    tileId: value.tileId,
    walkable: value.walkable
  };
}

function positiveSafeDimension(
  input: unknown,
  field: string,
  zoneId: string
) {
  const value = integer(input, field, zoneId);
  if (value <= 0 || value > MAX_SAFE_MAP_DIMENSION) {
    throw new Error(
      `World Bundle map "${zoneId}" ${field} is not a safe positive dimension.`
    );
  }
  return value;
}

function integer(input: unknown, field: string, zoneId: string) {
  if (
    typeof input !== "number" ||
    !Number.isSafeInteger(input)
  ) {
    throw new Error(
      `World Bundle map "${zoneId}" ${field} must be a safe integer.`
    );
  }
  return input;
}

function record(
  input: unknown,
  label: string
): Record<string, unknown> {
  if (typeof input !== "object" || input === null || Array.isArray(input)) {
    throw new Error(`${label} must be a JSON object.`);
  }
  return input as Record<string, unknown>;
}

function exactFields(
  value: Record<string, unknown>,
  label: string,
  expected: readonly string[]
) {
  const actual = Object.keys(value).sort();
  const canonical = [...expected].sort();
  if (
    actual.length !== canonical.length ||
    actual.some((field, index) => field !== canonical[index])
  ) {
    throw new Error(`${label} does not contain the exact v1 fields.`);
  }
}
