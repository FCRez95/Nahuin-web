import { Container, Graphics, Sprite, type Ticker } from "pixi.js";
import type {
  AuthoritativeMonsterState,
  GameplayMap,
  LocalMonsterRenderState,
  LocalPlayerState,
  LootContainerPayload,
  PlayerCorrectionMessage,
  PublicPlayerState,
  SelfPlayerSnapshot,
  SelfPlayerState,
  PlayerSnapshot,
  PlayerLeftMessage,
  Vec2,
  MonsterStateMessage,
  WorldSnapshotMessage
} from "../../shared/types";
import { createPixiGameApp, type PixiGameApp } from "../app/createPixiGameApp";
import { loadGameAssets, type GameAssets } from "../assets/loadGameAssets";
import { CameraController } from "../camera/CameraController";
import { TILE_SIZE } from "../constants";
import {
  renderInitialSnapshot
} from "../entities/renderInitialSnapshot";
import {
  createPlayerView,
  removePlayerView,
  setPlayerViewPosition,
  setPlayerViewVitals,
  updatePlayerInterpolation,
  updatePlayerViewMetadata,
  updatePlayerViewForSnapshot,
  type PlayerView
} from "../entities/playerViews";
import {
  createWalkabilityIndex,
  distance,
  setDisplayPosition,
  stageToWorld,
  type WalkabilityIndex
} from "../map/coordinates";
import { loadMap, mapPathForZone } from "../map/loadMap";
import { renderMap } from "../map/renderMap";
import { FloatingTextController } from "../effects/FloatingTextController";
import { LootSceneController } from "../loot/LootSceneController";
import { MonsterController } from "../monsters/MonsterController";
import { NPCSceneController, type NPCView } from "../npcs/NPCSceneController";
import {
  createMonsterView,
  isDeadMonster,
  removeMonsterView,
  setMonsterHealth,
  setMonsterSelected,
  type MonsterView
} from "../monsters/monsterViews";

const ROOKGUARD_STAGE_ONE_ZONE_ID = "rookguard_zone1";
const ROOKGUARD_STAGE_ONE_CRYSTAL_CELL: Vec2 = { x: 9, y: 5 };
const ROOKGUARD_CRYSTAL_VISUAL_SCALE = 3;

export type SceneMovementState = {
  player: LocalPlayerState;
  map: GameplayMap;
  walkabilityIndex: WalkabilityIndex;
  monsters: Map<string, MonsterView>;
  players: Map<string, PlayerView>;
  npcs: Map<string, NPCView>;
};

export class GameScene {
  private pixi?: PixiGameApp;
  private assets?: GameAssets;
  private map?: GameplayMap;
  private walkabilityIndex?: WalkabilityIndex;
  private camera?: CameraController;
  private floatingTexts?: FloatingTextController;
  private lootController?: LootSceneController;
  private monsterController?: MonsterController;
  private npcController?: NPCSceneController;
  private player?: LocalPlayerState;
  private publicPlayerStates = new Map<string, PublicPlayerState>();
  private authoritativeMonsterStates = new Map<string, AuthoritativeMonsterState>();
  private playerView?: PlayerView;
  private remotePlayers = new Map<string, PlayerView>();
  private monsters = new Map<string, MonsterView>();
  private localMonsterIds = new Set<string>();
  private tutorialTargetGraphic?: Graphics;
  private gatewayCrystalVisual?: Container;
  private removeResizeHandler?: () => void;

  async load(stage: HTMLElement) {
    const pixi = await createPixiGameApp(stage);
    this.pixi = pixi;

    this.assets = await loadGameAssets();
  }

  destroy() {
    this.removeResizeHandler?.();
    this.removeResizeHandler = undefined;
    this.clearTutorialTargetTile();
    this.clearGatewayCrystalVisual();
    this.floatingTexts?.destroy();
    this.floatingTexts = undefined;
    this.lootController?.destroy();
    this.lootController = undefined;
    this.npcController?.destroy();
    this.npcController = undefined;
    this.pixi?.destroy();
    this.pixi = undefined;
    this.assets = undefined;
    this.map = undefined;
    this.walkabilityIndex = undefined;
    this.camera = undefined;
    this.monsterController = undefined;
    this.player = undefined;
    this.publicPlayerStates.clear();
    this.authoritativeMonsterStates.clear();
    this.playerView = undefined;
    this.remotePlayers.clear();
    this.monsters.clear();
    this.localMonsterIds.clear();
  }

  async applyWorldSnapshot(snapshot: WorldSnapshotMessage["payload"]) {
    await this.loadSnapshotMap(snapshot.zoneId);

    if (!this.pixi || !this.map) {
      return;
    }

    const views = renderInitialSnapshot(this.pixi.entityLayer, this.map, snapshot);
    this.establishAuthoritativeBaseline(
      snapshot.player,
      snapshot.players,
      snapshot.monsters
    );
    this.playerView = views.player;
    this.remotePlayers = views.players;
    this.monsters = views.monsters;
    this.npcController?.replace(snapshot.npcs);
    this.localMonsterIds.clear();
    this.monsterController?.replace(this.monsters);
    this.updateCamera();
  }

  applyPlayerSnapshot(snapshot: PlayerSnapshot | undefined) {
    if (!snapshot || !this.map || !this.player || snapshot.playerId !== this.player.playerId) {
      return undefined;
    }

    this.player = {
      playerId: snapshot.playerId,
      name: snapshot.name,
      zoneId: snapshot.zoneId,
      position: { ...snapshot.position },
      level: snapshot.characterLevel.level,
      currentHp: snapshot.currentHp,
      maxHp: snapshot.stats.maxHp,
      currentMana: snapshot.currentMana,
      maxMana: snapshot.stats.maxMana,
      movementSpeedBasis: snapshot.stats.baseMovementSpeed,
      activeEffects: (snapshot.activeEffects ?? []).map((effect) => ({
        effectType: effect.effectType,
        elementMarkId: effect.elementMarkId,
        expiresAtUnix: effect.expiresAtUnix,
        movementSpeedPercent: effect.movementSpeedPercent
      }))
    };
    if (this.playerView) {
      updatePlayerViewForSnapshot(this.playerView, this.map, this.player);
    }
    this.updateCamera();
    return this.player;
  }

  establishAuthoritativeBaseline(
    player: SelfPlayerSnapshot,
    players: PublicPlayerState[],
    monsters: AuthoritativeMonsterState[]
  ) {
    const publicStates = new Map<string, PublicPlayerState>();
    for (const state of players) {
      if (state.playerId === player.playerId || state.zoneId !== player.zoneId) {
        throw new Error("Invalid public player in authoritative baseline");
      }
      if (publicStates.has(state.playerId)) {
        throw new Error(`Duplicate public player ${state.playerId}`);
      }
      publicStates.set(state.playerId, state);
    }

    const monsterStates = new Map<string, AuthoritativeMonsterState>();
    for (const state of monsters) {
      if (state.zoneId !== player.zoneId) {
        throw new Error("Invalid monster zone in authoritative baseline");
      }
      if (monsterStates.has(state.monsterId)) {
        throw new Error(`Duplicate monster ${state.monsterId}`);
      }
      monsterStates.set(state.monsterId, state);
    }

    this.player = {
      ...player,
      position: { ...player.position },
      activeEffects: player.activeEffects.map((effect) => ({ ...effect }))
    };
    this.publicPlayerStates = publicStates;
    this.authoritativeMonsterStates = monsterStates;
  }

  applySelfPlayerState(state: SelfPlayerState) {
    const current = this.player;
    if (
      !current ||
      state.playerId !== current.playerId ||
      state.zoneId !== current.zoneId
    ) {
      throw new Error("Self player state does not match the active scene");
    }
    this.player = {
      ...state,
      position: { ...current.position },
      activeEffects: state.activeEffects.map((effect) => ({ ...effect }))
    };
    if (this.playerView) {
      updatePlayerViewMetadata(this.playerView, this.player);
    }
    return this.player;
  }

  applyPublicPlayerState(state: PublicPlayerState) {
    const current = this.player;
    if (
      !current ||
      state.playerId === current.playerId ||
      state.zoneId !== current.zoneId
    ) {
      throw new Error("Public player state does not match the active scene");
    }
    this.publicPlayerStates.set(state.playerId, {
      ...state,
      position: { ...state.position }
    });
    const applied = this.publicPlayerStates.get(state.playerId)!;
    this.applyRemotePlayerState(applied);
    return applied;
  }

  applyMonsterUpserts(states: AuthoritativeMonsterState[]) {
    const current = this.player;
    if (!current) {
      throw new Error("Monster state arrived before an authoritative baseline");
    }
    const seen = new Set<string>();
    for (const state of states) {
      if (state.zoneId !== current.zoneId || seen.has(state.monsterId)) {
        throw new Error("Monster state batch does not match the active scene");
      }
      seen.add(state.monsterId);
    }
    this.monsterController?.applyUpserts(states);
    for (const state of states) {
      this.authoritativeMonsterStates.set(state.monsterId, {
        ...state,
        position: { ...state.position },
        activeEffects: state.activeEffects.map((effect) => ({ ...effect }))
      });
    }
  }

  removeAuthoritativeMonster(monsterId: string, zoneId: string) {
    const current = this.player;
    if (!current || zoneId !== current.zoneId) {
      throw new Error("Monster removal does not match the active scene");
    }
    this.monsterController?.remove(monsterId);
    return this.authoritativeMonsterStates.delete(monsterId);
  }

  authoritativePlayerState() {
    return this.player;
  }

  publicPlayerState(playerId: string) {
    return this.publicPlayerStates.get(playerId);
  }

  authoritativeMonsterState(monsterId: string) {
    return this.authoritativeMonsterStates.get(monsterId);
  }

  applyMonsterState(message: MonsterStateMessage) {
    this.applyMonsterUpserts(message.payload.monsters);
  }

  applyPlayerJoined(state: PublicPlayerState) {
    this.applyPublicPlayerState(state);
  }

  applyPlayerLeft(message: PlayerLeftMessage) {
    const view = this.remotePlayers.get(message.payload.playerId);
    if (view) {
      removePlayerView(view);
      this.remotePlayers.delete(message.payload.playerId);
    }
    this.publicPlayerStates.delete(message.payload.playerId);
  }

  applyPlayerCorrection(message: PlayerCorrectionMessage) {
    if (!this.player) {
      return;
    }

    if (message.payload.playerId !== this.player.playerId) {
      return;
    }

    const position = {
      x: message.payload.x,
      y: message.payload.y
    };
    this.player.position = position;
    if (this.playerView && this.map) {
      setPlayerViewPosition(this.playerView, this.map, position);
      this.updateCamera();
    }
  }

  movePlayerTo(position: Vec2) {
    if (!this.player || !this.playerView || !this.map) {
      return false;
    }

    this.player.position = position;
    setPlayerViewPosition(this.playerView, this.map, this.player.position);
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
      monsters: this.monsters,
      players: this.remotePlayers,
      npcs: this.npcController?.views() ?? new Map<string, NPCView>()
    };
  }

  playerSnapshot() {
    return this.player;
  }

  screenToWorld(screenX: number, screenY: number): Vec2 | undefined {
    if (!this.pixi || !this.map) {
      return undefined;
    }

    const screenPosition = {
      x: screenX,
      y: screenY
    };
    const stagePosition = {
      x: screenPosition.x - this.pixi.world.x,
      y: screenPosition.y - this.pixi.world.y
    };

    return stageToWorld(this.map, stagePosition);
  }

  setTutorialTargetTile(position: Vec2) {
    if (!this.pixi || !this.map) {
      return;
    }

    this.clearTutorialTargetTile();

    const inset = 4;
    const graphic = new Graphics()
      .rect(
        position.x * TILE_SIZE + inset,
        (this.map.height - 1 - position.y) * TILE_SIZE + inset,
        TILE_SIZE - inset * 2,
        TILE_SIZE - inset * 2
      )
      .fill({ color: 0xef4444, alpha: 0.38 })
      .stroke({ color: 0xfca5a5, width: 3, alpha: 0.95 });

    this.tutorialTargetGraphic = graphic;
    this.pixi.tutorialLayer.addChild(graphic);
  }

  clearTutorialTargetTile() {
    this.tutorialTargetGraphic?.removeFromParent();
    this.tutorialTargetGraphic?.destroy();
    this.tutorialTargetGraphic = undefined;
  }

  private renderGatewayCrystalVisual() {
    if (!this.pixi || !this.assets || !this.map) {
      return;
    }

    if (this.map.zoneId !== ROOKGUARD_STAGE_ONE_ZONE_ID) {
      return;
    }

    this.clearGatewayCrystalVisual();

    const container = new Container();
    const sprite = new Sprite(this.assets.gatewayCrystalTexture);
    sprite.anchor.set(0.5, 0.62);
    sprite.width = TILE_SIZE * ROOKGUARD_CRYSTAL_VISUAL_SCALE;
    sprite.height = TILE_SIZE * ROOKGUARD_CRYSTAL_VISUAL_SCALE;
    container.addChild(sprite);
    setDisplayPosition(container, this.map, ROOKGUARD_STAGE_ONE_CRYSTAL_CELL);

    this.gatewayCrystalVisual = container;
    this.pixi.objectLayer.addChild(container);
  }

  private clearGatewayCrystalVisual() {
    this.gatewayCrystalVisual?.removeFromParent();
    this.gatewayCrystalVisual?.destroy({ children: true });
    this.gatewayCrystalVisual = undefined;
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

  spawnLocalMonster(snapshot: LocalMonsterRenderState) {
    if (!this.pixi || !this.map) {
      return false;
    }

    this.removeMonster(snapshot.monsterId);
    const view = createMonsterView(this.pixi.entityLayer, this.map, snapshot);
    if (!view) {
      return false;
    }

    this.monsters.set(snapshot.monsterId, view);
    this.localMonsterIds.add(snapshot.monsterId);
    return true;
  }

  removeLocalMonster(monsterId: string) {
    this.localMonsterIds.delete(monsterId);
    return this.removeMonster(monsterId);
  }

  isLocalMonster(monsterId: string) {
    return this.localMonsterIds.has(monsterId);
  }

  applyLootContainer(payload: LootContainerPayload) {
    return this.lootController?.applyContainer(payload);
  }

  removeLootContainer(containerId: string) {
    return this.lootController?.removeContainer(containerId) ?? false;
  }

  replaceLootContainers(containers: LootContainerPayload[]) {
    this.lootController?.replace(containers);
  }

  findLootAt(position: Vec2) {
    return this.lootController?.findAt(position);
  }

  lootById(containerId: string) {
    return this.lootController?.container(containerId);
  }

  findNPCAt(position: Vec2) {
    return this.npcController?.findAt(position);
  }

  npcById(npcId: string) {
    return this.npcController?.npc(npcId);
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
    this.localMonsterIds.delete(monsterId);
    return true;
  }

  updatePlayerVitals(currentHp: number, maxHp: number) {
    if (!this.player) {
      return undefined;
    }

    this.player.currentHp = currentHp;
    this.player.maxHp = maxHp;
    return this.player;
  }

  updatePlayerActiveEffects(playerId: string, activeEffects: LocalPlayerState["activeEffects"]) {
    if (this.player?.playerId === playerId) {
      this.player.activeEffects = activeEffects;
      return this.player;
    }

    return undefined;
  }

  updateRemotePlayerVitals(playerId: string, currentHp: number, maxHp: number) {
    const view = this.remotePlayers.get(playerId);
    if (!view) {
      return undefined;
    }

    setPlayerViewVitals(view, currentHp, maxHp);
    const state = this.publicPlayerStates.get(playerId);
    if (!state) {
      return undefined;
    }
    state.alive = currentHp > 0;
    return state;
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
    this.tickRemotePlayers(deltaSeconds);
    this.floatingTexts?.tick(deltaSeconds);
  }

  private applyRemotePlayerState(snapshot: PublicPlayerState | undefined) {
    if (!snapshot || !this.pixi || !this.map) {
      return;
    }

    if (this.player && snapshot.playerId === this.player.playerId) {
      return;
    }

    const existing = this.remotePlayers.get(snapshot.playerId);
    if (existing) {
      updatePlayerViewForSnapshot(existing, this.map, snapshot);
      return;
    }

    const view = createPlayerView(this.pixi.entityLayer, this.map, snapshot, "remote");
    this.remotePlayers.set(snapshot.playerId, view);
  }

  private tickRemotePlayers(deltaSeconds: number) {
    if (!this.map) {
      return;
    }

    for (const player of this.remotePlayers.values()) {
      updatePlayerInterpolation(player, this.map, deltaSeconds);
    }
  }

  private async loadSnapshotMap(zoneId: string) {
    if (this.map?.zoneId === zoneId) {
      return;
    }

    if (!this.pixi || !this.assets) {
      return;
    }

    this.clearTutorialTargetTile();
    this.clearGatewayCrystalVisual();
    this.npcController?.destroy();
    this.npcController = undefined;
    this.localMonsterIds.clear();
    const map = await loadMap(mapPathForZone(zoneId));

    this.map = map;
    this.walkabilityIndex = createWalkabilityIndex(map);
    this.camera = new CameraController(this.pixi, map);
    this.floatingTexts?.destroy();
    this.floatingTexts = new FloatingTextController(this.pixi.effectLayer, map);
    this.lootController?.destroy();
    this.lootController = new LootSceneController({
      lootLayer: this.pixi.lootLayer,
      lootTexture: this.assets.lootTexture,
      map
    });
    this.npcController = new NPCSceneController({
      objectLayer: this.pixi.objectLayer,
      gatewayCrystalTexture: this.assets.gatewayCrystalTexture,
      map
    });

    renderMap(this.pixi.tileLayer, map, this.assets);
    this.renderGatewayCrystalVisual();
    this.monsterController = new MonsterController({
      entityLayer: this.pixi.entityLayer,
      map,
      monsters: this.monsters
    });

    if (!this.removeResizeHandler) {
      this.bindCameraResize(this.pixi);
    }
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
