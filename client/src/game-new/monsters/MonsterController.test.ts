import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Container } from "pixi.js";
import type { GameplayMap, MonsterSnapshot } from "../../shared/types";
import { MonsterController } from "./MonsterController";
import type { MonsterView } from "./monsterViews";

const monsterViewMocks = vi.hoisted(() => ({
  create: vi.fn(),
  remove: vi.fn(),
  update: vi.fn(),
  interpolate: vi.fn()
}));

vi.mock("./monsterViews", () => ({
  createMonsterView: monsterViewMocks.create,
  isDeadMonster: (snapshot: { currentHp: number; state: string }) =>
    snapshot.currentHp <= 0 || snapshot.state === "dead",
  removeMonsterView: monsterViewMocks.remove,
  updateMonsterInterpolation: monsterViewMocks.interpolate,
  updateMonsterViewForSnapshot: monsterViewMocks.update
}));

describe("MonsterController.applySnapshots", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    monsterViewMocks.create.mockImplementation(
      (_layer: Container, _map: GameplayMap, snapshot: MonsterSnapshot) =>
        monsterView(snapshot)
    );
  });

  it("removes server views omitted from the complete roster and preserves local views", () => {
    const omitted = monsterView(monsterSnapshot("omitted"));
    const local = monsterView(monsterSnapshot("local"));
    const monsters = new Map<string, MonsterView>([
      ["omitted", omitted],
      ["local", local]
    ]);
    const controller = monsterController(monsters);

    controller.applySnapshots([], new Set(["local"]));

    expect([...monsters.keys()]).toEqual(["local"]);
    expect(monsterViewMocks.remove).toHaveBeenCalledTimes(1);
    expect(monsterViewMocks.remove).toHaveBeenCalledWith(omitted);
  });

  it("creates incoming live views and updates existing live views", () => {
    const existing = monsterView(monsterSnapshot("existing", { x: 1, y: 1 }));
    const monsters = new Map<string, MonsterView>([["existing", existing]]);
    const controller = monsterController(monsters);
    const updated = monsterSnapshot("existing", { x: 2, y: 3 });
    const created = monsterSnapshot("created", { x: 4, y: 5 });

    controller.applySnapshots([updated, created]);

    expect(monsterViewMocks.update).toHaveBeenCalledWith(existing, gameplayMap, updated);
    expect(monsterViewMocks.create).toHaveBeenCalledWith(entityLayer, gameplayMap, created);
    expect(monsters.get("created")?.snapshot).toEqual(created);
  });

  it("destroys and removes a dead snapshot", () => {
    const dead = monsterView(monsterSnapshot("dead"));
    const monsters = new Map<string, MonsterView>([["dead", dead]]);
    const controller = monsterController(monsters);

    controller.applySnapshots([
      {
        ...monsterSnapshot("dead"),
        currentHp: 0,
        state: "dead"
      }
    ]);

    expect(monsters.has("dead")).toBe(false);
    expect(monsterViewMocks.remove).toHaveBeenCalledTimes(1);
    expect(monsterViewMocks.remove).toHaveBeenCalledWith(dead);
  });
});

const entityLayer = {} as Container;
const gameplayMap = {
  zoneId: "test",
  width: 10,
  height: 10,
  originX: 0,
  originY: 0,
  tiles: []
} as GameplayMap;

function monsterController(monsters: Map<string, MonsterView>) {
  return new MonsterController({
    entityLayer,
    map: gameplayMap,
    monsters
  });
}

function monsterSnapshot(monsterId: string, position = { x: 1, y: 1 }): MonsterSnapshot {
  return {
    monsterId,
    monsterType: "slime",
    position,
    currentHp: 10,
    maxHp: 10,
    state: "idle",
    activeEffects: []
  };
}

function monsterView(snapshot: MonsterSnapshot) {
  return { snapshot } as MonsterView;
}
