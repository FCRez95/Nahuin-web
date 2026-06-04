import { Container, Graphics } from "pixi.js";
import { INTERPOLATION_DURATION, MONSTER_RADIUS, TILE_SIZE } from "../../game/constants";
import type { GameplayMap, MonsterSnapshot, Vec2 } from "../../shared/types";
import { setDisplayPosition } from "../map/coordinates";

export type MonsterView = {
  container: Container;
  selection: Graphics;
  hpFill: Graphics;
  snapshot: MonsterSnapshot;
  startPosition: Vec2;
  targetPosition: Vec2;
  interpolationTimer: number;
  isInterpolating: boolean;
};

export function createMonsterView(
  entityLayer: Container,
  map: GameplayMap,
  snapshot: MonsterSnapshot
) {
  if (isDeadMonster(snapshot)) {
    return undefined;
  }

  const container = new Container();
  const selection = new Graphics()
    .circle(0, 0, TILE_SIZE * 0.43)
    .stroke({ color: 0xfacc15, width: 3, alpha: 0.95 });
  selection.visible = false;

  const body = new Graphics()
    .circle(0, 0, TILE_SIZE * MONSTER_RADIUS)
    .fill(monsterColor(snapshot.monsterType))
    .stroke({ color: 0x111827, width: 3 });

  const hpBack = new Graphics()
    .roundRect(-20, -31, 40, 5, 2)
    .fill(0x1f2937)
    .stroke({ color: 0x020617, width: 1 });
  const hpFill = new Graphics();

  container.addChild(selection, body, hpBack, hpFill);
  setDisplayPosition(container, map, snapshot.position);
  entityLayer.addChild(container);

  const view: MonsterView = {
    container,
    selection,
    hpFill,
    snapshot,
    startPosition: { ...snapshot.position },
    targetPosition: { ...snapshot.position },
    interpolationTimer: 0,
    isInterpolating: false
  };
  updateMonsterHealth(view);

  return view;
}

export function updateMonsterViewForSnapshot(
  view: MonsterView,
  map: GameplayMap,
  snapshot: MonsterSnapshot
) {
  view.snapshot = snapshot;
  view.startPosition = currentMonsterWorldPosition(map, view);
  view.targetPosition = { ...snapshot.position };
  view.interpolationTimer = 0;
  view.isInterpolating = distance(view.startPosition, view.targetPosition) > 0.001;
  updateMonsterHealth(view);
}

export function updateMonsterInterpolation(
  view: MonsterView,
  map: GameplayMap,
  deltaSeconds: number
) {
  if (!view.isInterpolating) {
    return;
  }

  view.interpolationTimer += deltaSeconds;
  const t = Math.min(view.interpolationTimer / INTERPOLATION_DURATION, 1);
  const position = {
    x: lerp(view.startPosition.x, view.targetPosition.x, t),
    y: lerp(view.startPosition.y, view.targetPosition.y, t)
  };
  setDisplayPosition(view.container, map, position);

  if (t >= 1) {
    view.isInterpolating = false;
  }
}

export function updateMonsterHealth(view: MonsterView) {
  const ratio = view.snapshot.maxHp > 0
    ? Math.max(0, Math.min(view.snapshot.currentHp / view.snapshot.maxHp, 1))
    : 0;
  view.hpFill
    .clear()
      .roundRect(-20, -31, 40 * ratio, 5, 2)
      .fill(0xef4444);
}

export function setMonsterHealth(view: MonsterView, currentHp: number, maxHp: number) {
  view.snapshot.currentHp = currentHp;
  view.snapshot.maxHp = maxHp;
  updateMonsterHealth(view);
}

export function setMonsterSelected(view: MonsterView, selected: boolean) {
  view.selection.visible = selected;
}

export function removeMonsterView(view: MonsterView) {
  view.container.destroy({ children: true });
}

export function isDeadMonster(snapshot: MonsterSnapshot) {
  return snapshot.currentHp <= 0 || snapshot.state === "dead";
}

function currentMonsterWorldPosition(map: GameplayMap, view: MonsterView): Vec2 {
  return {
    x: view.container.x / TILE_SIZE - 0.5,
    y: map.height - view.container.y / TILE_SIZE - 0.5
  };
}

function monsterColor(monsterType: string) {
  switch (monsterType) {
    case "slime":
      return 0x84cc16;
    case "wolf":
      return 0x94a3b8;
    default:
      return 0xf97316;
  }
}

function distance(a: Vec2, b: Vec2) {
  return Math.hypot(a.x - b.x, a.y - b.y);
}

function lerp(a: number, b: number, t: number) {
  return a + (b - a) * t;
}
