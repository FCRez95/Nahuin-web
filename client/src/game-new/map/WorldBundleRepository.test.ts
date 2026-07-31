import { describe, expect, it, vi } from "vitest";
import { readFile } from "node:fs/promises";
import type { GameplayMap } from "../../shared/types";
import {
  HttpWorldBundleRepository,
  validateWorldBundle,
  WORLD_BUNDLE_ZONE_IDS
} from "./WorldBundleRepository";

describe("World Bundle validation", () => {
  it("validates a projection of the installed private server artifact independently", async () => {
    const source = JSON.parse(await readFile(
      new URL(
        "../../../../server/data/world/nahuin-world.json",
        import.meta.url
      ),
      "utf8"
    ));
    const artifact = await validArtifact(source.maps, source.revision);
    const bundle = await validateWorldBundle(artifact);

    expect(bundle.worldRevision).toBe("world-bb8e724a8ed1");
    expect(bundle.mapForZone("rookguard_zone2")).toMatchObject({
      width: 180,
      height: 120
    });
  });

  it("validates, indexes, and verifies a canonical sparse bundle", async () => {
    const artifact = await validArtifact();
    const bundle = await validateWorldBundle(artifact);

    expect(bundle.mapCount()).toBe(3);
    expect(bundle.worldRevision).toBe(artifact.worldRevision);
    expect(bundle.mapForZone("rookguard_zone2")).toMatchObject({
      zoneId: "rookguard_zone2",
      width: 2,
      height: 2
    });
    expect(() => bundle.mapForZone("unknown")).toThrow(
      'does not contain snapshot zone "unknown"'
    );
  });

  it.each([
    ["unknown bundle field", (value: any) => (value.createdAt = "never"), /exact v1 fields/],
    ["unsupported schema", (value: any) => (value.schemaVersion = 2), /Unsupported/],
    ["malformed revision", (value: any) => (value.worldRevision = "latest"), /worldRevision is malformed/],
    ["malformed checksum", (value: any) => (value.checksum = "nope"), /checksum is malformed/],
    ["missing zone", (value: any) => value.maps.pop(), /exactly three maps/],
    [
      "duplicate zone",
      (value: any) => (value.maps[1].zoneId = value.maps[0].zoneId),
      /must be canonical zone/
    ],
    [
      "noncanonical map order",
      (value: any) => ([value.maps[0], value.maps[1]] = [value.maps[1], value.maps[0]]),
      /must be canonical zone/
    ],
    ["unknown map field", (value: any) => (value.maps[0].name = "map"), /exact v1 fields/],
    ["unsafe dimension", (value: any) => (value.maps[0].width = Number.MAX_SAFE_INTEGER), /safe positive dimension/],
    ["nonzero origin", (value: any) => (value.maps[0].originY = 1), /unsupported origin/],
    [
      "out of bounds",
      (value: any) => (value.maps[0].tiles[0].x = value.maps[0].width),
      /out of bounds/
    ],
    [
      "duplicate cell",
      (value: any) => value.maps[0].tiles.push({ ...value.maps[0].tiles[0] }),
      /duplicate tile/
    ],
    [
      "bad tile order",
      (value: any) => value.maps[0].tiles.unshift({
        x: 1,
        y: 1,
        tileId: "dirt",
        walkable: true
      }),
      /canonical y\/x order/
    ],
    [
      "unsupported terrain",
      (value: any) => (value.maps[0].tiles[0].tileId = "lava"),
      /unsupported terrain/
    ],
    [
      "nonboolean walkability",
      (value: any) => (value.maps[0].tiles[0].walkable = "yes"),
      /walkable must be boolean/
    ],
    [
      "unknown tile field",
      (value: any) => (value.maps[0].tiles[0].layer = 1),
      /exact v1 fields/
    ]
  ])("rejects %s", async (_name, mutate, expected) => {
    const artifact = await validArtifact();
    mutate(artifact);
    await expect(validateWorldBundle(artifact)).rejects.toThrow(expected);
  });

  it("binds the checksum to both maps and the full world revision", async () => {
    const checksumMismatch = await validArtifact();
    checksumMismatch.maps[0]!.tiles[0]!.tileId = "sand";
    await expect(validateWorldBundle(checksumMismatch)).rejects.toThrow(
      "checksum does not match"
    );

    const revisionMismatch = await validArtifact();
    revisionMismatch.worldRevision = "world-000000000000";
    await expect(validateWorldBundle(revisionMismatch)).rejects.toThrow(
      "checksum does not match"
    );
  });

  it("rejects a private complete v2 artifact at the public client boundary", async () => {
    const source = JSON.parse(await readFile(
      new URL(
        "../../../../server/data/world/nahuin-world.json",
        import.meta.url
      ),
      "utf8"
    ));

    await expect(validateWorldBundle(source)).rejects.toThrow(
      "exact v1 fields"
    );
  });
});

describe("HttpWorldBundleRepository", () => {
  it("invokes the browser fetch implementation with its required global receiver", async () => {
    const artifact = await validArtifact();
    const browserFetch = vi.fn(function (
      this: typeof globalThis,
      _input: RequestInfo | URL,
      _init?: RequestInit
    ) {
      if (this !== globalThis) {
        throw new TypeError("Illegal invocation");
      }
      return Promise.resolve(
        new Response(JSON.stringify(artifact), { status: 200 })
      );
    });
    vi.stubGlobal("fetch", browserFetch);

    try {
      const repository = new HttpWorldBundleRepository();
      await expect(repository.load()).resolves.toMatchObject({
        worldRevision: artifact.worldRevision
      });
      expect(browserFetch).toHaveBeenCalledTimes(1);
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("fetches and validates once with cache bypass", async () => {
    const artifact = await validArtifact();
    const fetcher = vi.fn(async () =>
      new Response(JSON.stringify(artifact), { status: 200 })
    );
    const repository = new HttpWorldBundleRepository(fetcher);

    const first = repository.load();
    const second = repository.load();
    expect(await first).toBe(await second);
    expect(fetcher).toHaveBeenCalledTimes(1);
    expect(fetcher).toHaveBeenCalledWith("/world-bundle", {
      cache: "no-store"
    });
  });

  it("reports HTTP and malformed JSON failures", async () => {
    const failed = new HttpWorldBundleRepository(async () =>
      new Response("down", { status: 503 })
    );
    await expect(failed.load()).rejects.toThrow("HTTP 503");

    const malformed = new HttpWorldBundleRepository(async () =>
      new Response("{", { status: 200 })
    );
    await expect(malformed.load()).rejects.toThrow("not valid JSON");
  });
});

async function validArtifact(
  inputMaps: GameplayMap[] = WORLD_BUNDLE_ZONE_IDS.map(fixtureMap),
  worldRevision = "world-123456789abc"
) {
  const maps = structuredClone(inputMaps);
  const payload = JSON.stringify({
    schemaVersion: 1,
    worldRevision,
    maps
  });
  const digest = await sha256(payload);
  return {
    schemaVersion: 1,
    worldRevision,
    checksum: `sha256:${digest}`,
    maps
  };
}

function fixtureMap(zoneId: string): GameplayMap {
  return {
    zoneId,
    width: 2,
    height: 2,
    originX: 0,
    originY: 0,
    tiles: [{
      x: 0,
      y: 0,
      tileId: "dirt",
      walkable: true
    }]
  };
}

async function sha256(value: string) {
  const bytes = await crypto.subtle.digest(
    "SHA-256",
    new TextEncoder().encode(value)
  );
  return [...new Uint8Array(bytes)]
    .map((byte) => byte.toString(16).padStart(2, "0"))
    .join("");
}
