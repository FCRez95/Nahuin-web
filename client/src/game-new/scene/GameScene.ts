import type { Ticker } from "pixi.js";
import type {
  GameplayMap,
  LootContainerPayload,
  PlayerCorrectionMessage,
  PlayerSnapshot,
  Vec2,
  MonsterStateMessage,
  WorldSnapshotMessage
} from "../../shared/types";
import { createPixiGameApp, type PixiGameApp } from "../app/createPixiGameApp";
import { loadGameAssets } from "../assets/loadGameAssets";
import { CameraController } from "../camera/CameraController";
import {
  renderInitialSnapshot,
  type PlayerView,
} from "../entities/renderInitialSnapshot";
import {
  createWalkabilityIndex,
  distance,
  stageToWorld,
  setDisplayPosition,
  type WalkabilityIndex
} from "../map/coordinates";
import { loadMap } from "../map/loadMap";
import { renderMap } from "../map/renderMap";
import { FloatingTextController } from "../effects/FloatingTextController";
import { LootSceneController } from "../loot/LootSceneController";
import { MonsterController } from "../monsters/MonsterController";
import {
  isDeadMonster,
  removeMonsterView,
  setMonsterHealth,
  setMonsterSelected,
  type MonsterView
} from "../monsters/monsterViews";

export type SceneMovementState = {
  player: PlayerSnapshot;
  map: GameplayMap;
  walkabilityIndex: WalkabilityIndex;
  monsters: Map<string, MonsterView>;
};

export class GameScene {
  private pixi?: PixiGameApp;
  private map?: GameplayMap;
  private walkabilityIndex?: WalkabilityIndex;
  private camera?: CameraController;
  private floatingTexts?: FloatingTextController;
  private lootController?: LootSceneController;
  private monsterController?: MonsterController;
  private player?: PlayerSnapshot;
  private playerView?: PlayerView;
  private monsters = new Map<string, MonsterView>();
  private removeResizeHandler?: () => void;

  async load(stage: HTMLElement) {
    const pixi = await createPixiGameApp(stage);
    this.pixi = pixi;

    const [assets, map] = await Promise.all([
      loadGameAssets(),
      loadMap()
    ]);

    this.map = map;
    this.walkabilityIndex = createWalkabilityIndex(map);
    this.camera = new CameraController(pixi, map);
    this.floatingTexts = new FloatingTextController(pixi.effectLayer, map);
    this.lootController = new LootSceneController({
      lootLayer: pixi.lootLayer,
      lootTexture: assets.lootTexture,
      map
    });

    renderMap(pixi.tileLayer, map, assets);
    this.monsterController = new MonsterController({
      entityLayer: pixi.entityLayer,
      map,
      monsters: this.monsters
    });
    this.updateCamera();
    this.bindCameraResize(pixi);
  }

  destroy() {
    this.removeResizeHandler?.();
    this.removeResizeHandler = undefined;
    this.pixi?.destroy();
    this.pixi = undefined;
    this.map = undefined;
    this.walkabilityIndex = undefined;
    this.camera = undefined;
    this.floatingTexts?.destroy();
    this.floatingTexts = undefined;
    this.lootController?.destroy();
    this.lootController = undefined;
    this.monsterController = undefined;
    this.player = undefined;
    this.playerView = undefined;
    this.monsters.clear();
  }

  applyWorldSnapshot(snapshot: WorldSnapshotMessage["payload"]) {
    if (!this.pixi || !this.map) {
      return;
    }

    const views = renderInitialSnapshot(this.pixi.entityLayer, this.map, snapshot);
    this.player = snapshot.player;
    this.playerView = views.player;
    this.monsters = views.monsters;
    this.monsterController?.replace(this.monsters);
    this.updateCamera();
  }

  applyMonsterState(message: MonsterStateMessage) {
    this.monsterController?.applySnapshots(message.payload.monsters);
  }

  applyPlayerCorrection(message: PlayerCorrectionMessage) {
    if (!this.player || !this.playerView || !this.map) {
      return;
    }

    if (message.payload.playerId !== this.player.playerId) {
      return;
    }

    this.movePlayerTo({
      x: message.payload.x,
      y: message.payload.y
    });
  }

  movePlayerTo(position: Vec2) {
    if (!this.player || !this.playerView || !this.map) {
      return false;
    }

    this.player.position = position;
    setDisplayPosition(this.playerView.container, this.map, this.player.position);
    this.updateCamera();
    return true;
  }

  movementState(): SceneMovementState | undefined {
    if (!this.player || !this.map || !this.walkabilityIndex) {
      return undefined;
    }

    return {
      player: this.player,
      map: this.map,
      walkabilityIndex: this.walkabilityIndex,
      monsters: this.monsters
    };
  }

  playerSnapshot() {
    return this.player;
  }

  screenToWorld(clientX: number, clientY: number): Vec2 | undefined {
    if (!this.pixi || !this.map) {
      return undefined;
    }

    const bounds = this.pixi.app.canvas.getBoundingClientRect();
    const screenPosition = {
      x: clientX - bounds.left,
      y: clientY - bounds.top
    };
    const stagePosition = {
      x: screenPosition.x - this.pixi.world.x,
      y: screenPosition.y - this.pixi.world.y
    };

    return stageToWorld(this.map, stagePosition);
  }

  findMonsterAt(position: Vec2) {
    let closest: MonsterView | undefined;
    let closestDistance = Number.POSITIVE_INFINITY;

    for (const monster of this.monsters.values()) {
      if (isDeadMonster(monster.snapshot)) {
        continue;
      }

      const monsterDistance = distance(position, monster.targetPosition);
      if (monsterDistance < 0.6 && monsterDistance < closestDistance) {
        closest = monster;
        closestDistance = monsterDistance;
      }
    }

    return closest;
  }

  monsterById(monsterId: string) {
    return this.monsters.get(monsterId);
  }

  applyLootContainer(payload: LootContainerPayload) {
    return this.lootController?.applyContainer(payload);
  }

  removeLootContainer(containerId: string) {
    return this.lootController?.removeContainer(containerId) ?? false;
  }

  findLootAt(position: Vec2) {
    return this.lootController?.findAt(position);
  }

  lootById(containerId: string) {
    return this.lootController?.container(containerId);
  }

  setSelectedMonster(monsterId?: string) {
    for (const monster of this.monsters.values()) {
      setMonsterSelected(monster, monster.snapshot.monsterId === monsterId);
    }
  }

  updateMonsterHealth(monsterId: string, currentHp: number, maxHp: number) {
    const monster = this.monsters.get(monsterId);
    if (!monster) {
      return undefined;
    }

    setMonsterHealth(monster, currentHp, maxHp);
    return monster;
  }

  removeMonster(monsterId: string) {
    const monster = this.monsters.get(monsterId);
    if (!monster) {
      return false;
    }

    removeMonsterView(monster);
    this.monsters.delete(monsterId);
    return true;
  }

  updatePlayerVitals(currentHp: number, maxHp: number) {
    if (!this.player) {
      return undefined;
    }

    this.player.currentHp = currentHp;
    this.player.stats.maxHp = maxHp;
    return this.player;
  }

  showFloatingText(position: Vec2, text: string, color: number) {
    this.floatingTexts?.show(position, text, color);
  }

  onTick(handler: (ticker: Ticker) => void) {
    if (!this.pixi) {
      throw new Error("Pixi scene is not loaded");
    }

    this.pixi.app.ticker.add(handler);
    return () => {
      this.pixi?.app.ticker.remove(handler);
    };
  }

  updateCamera() {
    this.camera?.update(this.playerView?.container);
  }

  tick(deltaSeconds: number) {
    this.monsterController?.tick(deltaSeconds);
    this.floatingTexts?.tick(deltaSeconds);
  }

  private bindCameraResize(pixi: PixiGameApp) {
    const updatePosition = () => {
      this.updateCamera();
    };

    pixi.app.renderer.on("resize", updatePosition);
    this.removeResizeHandler = () => {
      pixi.app.renderer.off("resize", updatePosition);
    };
  }
}
