import { Container, Graphics, Text } from "pixi.js";
import { INTERPOLATION_DURATION, MONSTER_RADIUS, TILE_SIZE } from "../constants";
import type {
  AuthoritativeMonsterState,
  GameplayMap,
  LocalMonsterRenderState,
  Vec2
} from "../../shared/types";
import { setDisplayPosition } from "../map/coordinates";

export type MonsterRenderState = AuthoritativeMonsterState | LocalMonsterRenderState;

export type MonsterView = {
  container: Container;
  selection: Graphics;
  label: Text;
  hpFill: Graphics;
  statusLayer: Container;
  snapshot: MonsterRenderState;
  startPosition: Vec2;
  targetPosition: Vec2;
  interpolationTimer: number;
  isInterpolating: boolean;
};

export function createMonsterView(
  entityLayer: Container,
  map: GameplayMap,
  snapshot: MonsterRenderState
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
  const label = createMonsterLabel(displayMonsterName(snapshot.monsterType));
  label.y = -35;
  const statusLayer = new Container();

  container.addChild(selection, body, label, hpBack, hpFill, statusLayer);
  setDisplayPosition(container, map, snapshot.position);
  entityLayer.addChild(container);

  const view: MonsterView = {
    container,
    selection,
    label,
    hpFill,
    statusLayer,
    snapshot,
    startPosition: { ...snapshot.position },
    targetPosition: { ...snapshot.position },
    interpolationTimer: 0,
    isInterpolating: false
  };
  updateMonsterHealth(view);
  updateMonsterStatuses(view);

  return view;
}

export function updateMonsterViewForSnapshot(
  view: MonsterView,
  map: GameplayMap,
  snapshot: MonsterRenderState
) {
  view.snapshot = snapshot;
  view.label.text = displayMonsterName(snapshot.monsterType);
  view.startPosition = currentMonsterWorldPosition(map, view);
  view.targetPosition = { ...snapshot.position };
  view.interpolationTimer = 0;
  view.isInterpolating = distance(view.startPosition, view.targetPosition) > 0.001;
  updateMonsterHealth(view);
  updateMonsterStatuses(view);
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

function updateMonsterStatuses(view: MonsterView) {
  for (const child of view.statusLayer.removeChildren()) {
    child.destroy();
  }

  const effectTypes = uniqueActiveEffectTypes(view.snapshot.activeEffects ?? []);
  effectTypes.forEach((effectType, index) => {
    const badge = new Graphics();
    const count = effectTypes.length;
    const x = (index - (count - 1) / 2) * 13;
    badge
      .circle(x, -51, 5)
      .fill(statusColor(effectType))
      .stroke({ color: 0x111827, width: 2 });
    view.statusLayer.addChild(badge);
  });
}

export function setMonsterSelected(view: MonsterView, selected: boolean) {
  view.selection.visible = selected;
}

export function removeMonsterView(view: MonsterView) {
  view.container.destroy({ children: true });
}

export function isDeadMonster(snapshot: MonsterRenderState) {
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
    case "crystal_dummy":
      return 0x67e8f9;
    case "slime":
      return 0x84cc16;
    case "wolf":
      return 0x94a3b8;
    default:
      return 0xf97316;
  }
}

function uniqueActiveEffectTypes(effects: MonsterRenderState["activeEffects"]) {
  const effectTypes: string[] = [];
  for (const effect of effects) {
    if (effectTypes.includes(effect.effectType)) {
      continue;
    }
    effectTypes.push(effect.effectType);
  }
  return effectTypes;
}

function statusColor(effectType: string) {
  switch (effectType) {
    case "burn":
      return 0xf97316;
    case "slow":
      return 0x38bdf8;
    case "root":
      return 0x65a30d;
    default:
      return 0xe5e7eb;
  }
}

function createMonsterLabel(text: string) {
  const label = new Text({
    text,
    style: {
      fill: "#fde68a",
      fontSize: 11,
      fontWeight: "800",
      stroke: { color: "#111827", width: 3 }
    }
  });
  label.anchor.set(0.5, 1);
  return label;
}

function displayMonsterName(monsterType: string) {
  if (!monsterType) {
    return "Monster";
  }

  return monsterType
    .split("_")
    .filter(Boolean)
    .map((part) => part[0].toUpperCase() + part.slice(1))
    .join(" ");
}

function distance(a: Vec2, b: Vec2) {
  return Math.hypot(a.x - b.x, a.y - b.y);
}

function lerp(a: number, b: number, t: number) {
  return a + (b - a) * t;
}
