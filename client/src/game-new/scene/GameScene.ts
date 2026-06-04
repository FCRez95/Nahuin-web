import type { Ticker } from "pixi.js";
import type {
  GameplayMap,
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
  setDisplayPosition,
  type WalkabilityIndex
} from "../map/coordinates";
import { loadMap } from "../map/loadMap";
import { renderMap } from "../map/renderMap";
import { MonsterController } from "../monsters/MonsterController";
import type { MonsterView } from "../monsters/monsterViews";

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
