import { Container, Sprite, Texture } from "pixi.js";
import { TILE_SIZE } from "../constants";
import type { GameplayMap, LootContainerPayload, Vec2 } from "../../shared/types";
import {
  distance,
  setDisplayPosition
} from "../map/coordinates";
import { validateLootSnapshot } from "./lootSnapshot";

export type LootView = {
  container: Container;
  sprite: Sprite;
  payload: LootContainerPayload;
};

export type LootSceneControllerOptions = {
  lootLayer: Container;
  lootTexture: Texture;
  map: GameplayMap;
};

export class LootSceneController {
  private readonly loot = new Map<string, LootView>();

  constructor(private readonly options: LootSceneControllerOptions) {}

  applyContainer(payload: LootContainerPayload) {
    const existing = this.loot.get(payload.containerId);
    if (existing) {
      existing.payload = payload;
      setDisplayPosition(existing.container, this.options.map, payload.position);
      return existing;
    }

    const container = new Container();
    const sprite = new Sprite(this.options.lootTexture);
    sprite.anchor.set(0.5);
    sprite.width = TILE_SIZE;
    sprite.height = TILE_SIZE;
    container.addChild(sprite);
    setDisplayPosition(container, this.options.map, payload.position);
    this.options.lootLayer.addChild(container);

    const view: LootView = {
      container,
      sprite,
      payload
    };
    this.loot.set(payload.containerId, view);
    return view;
  }

  removeContainer(containerId: string) {
    const view = this.loot.get(containerId);
    if (!view) {
      return false;
    }

    view.container.destroy({ children: true });
    this.loot.delete(containerId);
    return true;
  }

  replace(containers: LootContainerPayload[]) {
    validateLootSnapshot(containers);
    const incomingIds = new Set(containers.map((container) => container.containerId));
    for (const containerId of this.loot.keys()) {
      if (!incomingIds.has(containerId)) {
        this.removeContainer(containerId);
      }
    }
    for (const container of containers) {
      this.applyContainer(container);
    }
  }

  findAt(position: Vec2) {
    for (const view of this.loot.values()) {
      if (distance(position, view.payload.position) < 0.65) {
        return view;
      }
    }

    return undefined;
  }

  container(containerId: string) {
    return this.loot.get(containerId);
  }

  destroy() {
    for (const view of this.loot.values()) {
      view.container.destroy({ children: true });
    }
    this.loot.clear();
  }
}
