import { describe, expect, it } from "vitest";
import type { GameplayMap } from "../maps/types";
import {
  isDraftDirty,
  paintDraftCells,
  resetMapDraft
} from "./draft";
import { MapDraftSession } from "./session";

describe("MapDraftSession", () => {
  it("returns the same per-map draft while keeping maps independent", () => {
    const session = new MapDraftSession();
    const first = session.addSnapshot(exampleMap("first"));
    const second = session.addSnapshot(exampleMap("second"));

    paintDraftCells(first, [{ x: 1, y: 1 }], "water");
    paintDraftCells(second, [{ x: 2, y: 2 }], "stone");

    expect(session.get("first")).toBe(first);
    expect(session.addSnapshot(exampleMap("first"))).toBe(first);
    expect(first.tiles.has("2,2")).toBe(false);
    expect(second.tiles.has("1,1")).toBe(false);
    expect(session.hasDirtyDrafts()).toBe(true);
  });

  it("resetting one current map leaves another draft dirty", () => {
    const session = new MapDraftSession();
    const first = session.addSnapshot(exampleMap("first"));
    const second = session.addSnapshot(exampleMap("second"));
    paintDraftCells(first, [{ x: 1, y: 1 }], "water");
    paintDraftCells(second, [{ x: 2, y: 2 }], "stone");

    resetMapDraft(first);

    expect(isDraftDirty(first)).toBe(false);
    expect(isDraftDirty(second)).toBe(true);
    expect(session.hasDirtyDrafts()).toBe(true);
  });
});

function exampleMap(zoneId: string): GameplayMap {
  return {
    zoneId,
    width: 4,
    height: 3,
    originX: 0,
    originY: 0,
    tiles: [{ x: 0, y: 0, tileId: "grass", walkable: true }]
  };
}
