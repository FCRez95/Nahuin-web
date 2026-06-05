import {
  Application,
  Assets,
  Container,
  Graphics,
  Sprite,
  Text,
  Texture,
  type FederatedPointerEvent,
  type Ticker
} from "pixi.js";
import {
  DAMAGE_OFFSET_Y,
  DEFAULT_LOAD_TEST_CAST_RATIO,
  FLOATING_TEXT_LIFETIME,
  INTERPOLATION_DURATION,
  LOAD_TEST_DEFAULT_COUNT,
  LOAD_TEST_EFFECT_INTERVAL_MAX,
  LOAD_TEST_EFFECT_INTERVAL_MIN,
  LOAD_TEST_MAX_COUNT,
  LOAD_TEST_MONSTER_SPEED,
  MIN_POSITION_SEND_DISTANCE,
  MONSTER_RADIUS,
  PLAYER_RADIUS,
  POSITION_SEND_INTERVAL_MS,
  TILE_SIZE
} from "./constants";
import { bindTouchJoystick } from "../input/bindTouchJoystick";
import type {
  AttackResultMessage,
  DevPlayerResponse,
  FloatingText,
  GameplayMap,
  LootContainerMessage,
  LootContainerPayload,
  LootContainerRemovedMessage,
  LootView,
  MonsterAttackResultMessage,
  MonsterSnapshot,
  MonsterStateMessage,
  MonsterView,
  PlayerCorrectionMessage,
  PlayerState,
  ServerMessage,
  SpellCreatedMessage,
  SpellCreationFailedMessage,
  SpellResultMessage,
  Vec2,
  WorldSnapshotMessage
} from "../shared/types";
import { createGameShell } from "../ui/createGameShell";

export class NahuinWebClient {
  private app!: Application;
  private readonly root = document.querySelector<HTMLDivElement>("#app");
  private readonly world = new Container();
  private readonly tileLayer = new Container();
  private readonly lootLayer = new Container();
  private readonly entityLayer = new Container();
  private readonly effectLayer = new Container();
  private readonly monsters = new Map<string, MonsterView>();
  private readonly loot = new Map<string, LootView>();
  private readonly floatingTexts: FloatingText[] = [];
  private readonly keys = new Set<string>();
  private readonly walkableByCell = new Map<string, boolean>();
  private readonly joystickVector: Vec2 = { x: 0, y: 0 };
  private readonly frameSamples: number[] = [];
  private player!: PlayerState;
  private playerContainer!: Container;
  private playerBody!: Graphics;
  private playerHpFill!: HTMLDivElement;
  private playerManaFill!: HTMLDivElement;
  private playerNameEl!: HTMLDivElement;
  private hpValueEl!: HTMLDivElement;
  private manaValueEl!: HTMLDivElement;
  private connectionEl!: HTMLSpanElement;
  private connectionDotEl!: HTMLSpanElement;
  private selectedTargetEl!: HTMLButtonElement;
  private spellCastButton!: HTMLButtonElement;
  private lootPanel!: HTMLDivElement;
  private lootList!: HTMLDivElement;
  private pickAllButton!: HTMLButtonElement;
  private closeLootButton!: HTMLButtonElement;
  private toastStack!: HTMLDivElement;
  private joystickEl!: HTMLDivElement;
  private joystickKnobEl!: HTMLDivElement;
  private perfPanel!: HTMLDivElement;
  private perfModeEl!: HTMLElement;
  private perfFpsEl!: HTMLElement;
  private perfFrameEl!: HTMLElement;
  private socket?: WebSocket;
  private map!: GameplayMap;
  private terrainTextures!: Record<string, Texture>;
  private lootTexture!: Texture;
  private selectedLootId?: string;
  private lastPositionSendAt = 0;
  private lastSentPosition: Vec2 = { x: 0, y: 0 };
  private loadTestCount = 0;
  private loadTestCastRatio = DEFAULT_LOAD_TEST_CAST_RATIO;
  private loadTestElapsed = 0;
  private perfElapsed = 0;
  private spellPrepared = false;

  async start() {
    this.configureLoadTest();
    this.buildShell();
    this.map = await this.loadMap();
    await this.bootstrapPixi();
    await this.loadAssets();
    this.renderMap();
    this.bindInputs();
    this.player = await this.loadPlayer();
    this.createPlayer();
    if (this.loadTestCount > 0) {
      this.startLoadTest();
    } else {
      this.connect();
    }
    this.app.ticker.add((ticker) => this.tick(ticker));
  }

  private configureLoadTest() {
    const params = new URLSearchParams(window.location.search);
    const rawLoadTest = params.get("loadTest");
    if (rawLoadTest !== null) {
      const parsedCount = rawLoadTest === "" || rawLoadTest === "true"
        ? LOAD_TEST_DEFAULT_COUNT
        : Number(rawLoadTest);
      this.loadTestCount = this.clamp(
        Number.isFinite(parsedCount) ? Math.floor(parsedCount) : LOAD_TEST_DEFAULT_COUNT,
        0,
        LOAD_TEST_MAX_COUNT
      );
    }

    const parsedCastRatio = Number(params.get("casts") ?? DEFAULT_LOAD_TEST_CAST_RATIO);
    this.loadTestCastRatio = this.clamp(
      Number.isFinite(parsedCastRatio) ? parsedCastRatio : DEFAULT_LOAD_TEST_CAST_RATIO,
      0,
      1
    );
  }

  private buildShell() {
    if (!this.root) {
      throw new Error("Missing #app root");
    }

    const shell = createGameShell(this.root, this.loadTestCount > 0);
    this.playerHpFill = shell.playerHpFill;
    this.playerManaFill = shell.playerManaFill;
    this.playerNameEl = shell.playerNameEl;
    this.hpValueEl = shell.hpValueEl;
    this.manaValueEl = shell.manaValueEl;
    this.connectionEl = shell.connectionEl;
    this.connectionDotEl = shell.connectionDotEl;
    this.selectedTargetEl = shell.selectedTargetEl;
    this.spellCastButton = shell.spellCastButton;
    this.lootPanel = shell.lootPanel;
    this.lootList = shell.lootList;
    this.pickAllButton = shell.pickAllButton;
    this.closeLootButton = shell.closeLootButton;
    this.toastStack = shell.toastStack;
    this.joystickEl = shell.joystickEl;
    this.joystickKnobEl = shell.joystickKnobEl;
    this.perfPanel = shell.perfPanel;
    this.perfModeEl = shell.perfModeEl;
    this.perfFpsEl = shell.perfFpsEl;
    this.perfFrameEl = shell.perfFrameEl;

    shell.prepareSpellButton.addEventListener("click", () => {
      this.send({
        type: "create_spell",
        payload: {
          playerId: this.player.playerId,
          marks: ["fire", "attack"],
          manaCharged: 10
        }
      });
    });

    this.spellCastButton.addEventListener("click", () => {
      this.send({
        type: "spell_cast",
        payload: {
          playerId: this.player.playerId
        }
      });
    });

    this.pickAllButton.addEventListener("click", () => {
      if (!this.selectedLootId) {
        return;
      }

      this.send({
        type: "pickup_loot",
        payload: {
          playerId: this.player.playerId,
          containerId: this.selectedLootId,
          pickupAll: true
        }
      });
    });

    this.closeLootButton.addEventListener("click", () => {
      this.selectedLootId = undefined;
      this.lootPanel.classList.add("is-hidden");
    });
  }

  private async bootstrapPixi() {
    this.app = new Application();
    await this.app.init({
      resizeTo: window,
      antialias: false,
      background: "#11161d",
      resolution: Math.min(window.devicePixelRatio || 1, 2),
      autoDensity: true
    });

    this.app.canvas.className = "game-canvas";
    this.root?.prepend(this.app.canvas);
    this.world.addChild(this.tileLayer, this.lootLayer, this.entityLayer, this.effectLayer);
    this.app.stage.addChild(this.world);
  }

  private async loadMap() {
    const response = await fetch("/maps/zone_1.json");
    if (!response.ok) {
      throw new Error(`Failed to load map: ${response.status}`);
    }

    const gameplayMap = (await response.json()) as GameplayMap;
    this.walkableByCell.clear();
    for (const tile of gameplayMap.tiles) {
      this.walkableByCell.set(`${tile.x},${tile.y}`, tile.walkable);
    }
    return gameplayMap;
  }

  private async loadAssets() {
    const [grass, dirt, sand, stone, water, lootBag] = await Promise.all([
      Assets.load<Texture>("/assets/terrain/grass.png"),
      Assets.load<Texture>("/assets/terrain/dirt.png"),
      Assets.load<Texture>("/assets/terrain/sand.png"),
      Assets.load<Texture>("/assets/terrain/stone.png"),
      Assets.load<Texture>("/assets/terrain/water.png"),
      Assets.load<Texture>("/assets/items/loot_bag.png")
    ]);

    this.terrainTextures = {
      grass,
      dirt,
      sand,
      stone,
      water
    };
    this.lootTexture = lootBag;
  }

  private renderMap() {
    this.tileLayer.removeChildren();

    for (const tile of this.map.tiles) {
      const texture = this.terrainTextures[tile.tileId] ?? this.terrainTextures.grass;
      const sprite = new Sprite(texture);
      sprite.width = TILE_SIZE;
      sprite.height = TILE_SIZE;
      sprite.x = tile.x * TILE_SIZE;
      sprite.y = (this.map.height - 1 - tile.y) * TILE_SIZE;
      sprite.alpha = tile.walkable ? 1 : 0.86;
      this.tileLayer.addChild(sprite);
    }
  }

  private async loadDevPlayer() {
    this.setConnection("Loading player", false);
    const response = await fetch("/dev/player");
    if (!response.ok) {
      throw new Error(`Failed to load dev player: ${response.status}`);
    }

    const bootstrap = (await response.json()) as DevPlayerResponse;
    return {
      ...bootstrap,
      currentHp: bootstrap.stats.maxHp,
      currentMana: bootstrap.stats.maxMana
    };
  }

  private async loadPlayer() {
    if (this.loadTestCount <= 0) {
      return this.loadDevPlayer();
    }

    return this.createFallbackPlayer();
  }

  private createFallbackPlayer(): PlayerState {
    const position = this.loadTestPlayerPosition();
    return {
      playerId: "web_load_test_player",
      name: "LoadTester",
      zoneId: "zone_1",
      position,
      characterLevel: {
        level: 2,
        currentExperience: 0,
        experienceToNext: 100
      },
      stats: {
        maxHp: 100,
        maxMana: 100,
        baseAttackPower: 1,
        baseAttackInterval: 3,
        baseAttackRange: 1,
        baseMovementSpeed: 1,
        baseDodgeChance: 0.02,
        baseBlockChance: 0.02,
        baseDefense: 1,
        hpRegen: 0.5,
        manaRegen: 0.5,
        skills: {
          running: {
            level: 1,
            currentExperience: 0,
            experienceToNext: 100
          }
        }
      },
      currentHp: 100,
      currentMana: 100
    };
  }

  private loadTestPlayerPosition() {
    return {
      x: Math.floor(this.map.width / 2),
      y: Math.floor(this.map.height / 2)
    };
  }

  private createPlayer() {
    this.playerContainer = new Container();
    this.playerBody = new Graphics()
      .circle(0, 0, TILE_SIZE * 0.28)
      .fill(0x2dd4bf)
      .stroke({ color: 0x042f2e, width: 3 });

    const name = new Text({
      text: this.player.name,
      style: {
        fill: "#e0f2fe",
        fontSize: 13,
        fontWeight: "700",
        stroke: { color: "#082f49", width: 3 }
      }
    });
    name.anchor.set(0.5, 1);
    name.y = -TILE_SIZE * 0.38;

    this.playerContainer.addChild(this.playerBody, name);
    this.entityLayer.addChild(this.playerContainer);
    this.setDisplayPosition(this.playerContainer, this.player.position);
    this.lastSentPosition = { ...this.player.position };
    this.updateHud();
  }

  private connect() {
    this.setConnection("Connecting", false);
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    this.socket = new WebSocket(`${protocol}//${window.location.host}/ws`);

    this.socket.addEventListener("open", () => {
      this.setConnection("Online", true);
      this.send({ type: "ping", payload: "hello from web" });
      this.send({ type: "enter_world", payload: this.player.playerId });
    });

    this.socket.addEventListener("message", (event) => {
      this.handleServerMessage(String(event.data));
    });

    this.socket.addEventListener("close", () => {
      this.setConnection("Offline", false);
    });

    this.socket.addEventListener("error", () => {
      this.setConnection("Error", false);
      this.toast("WebSocket error");
    });
  }

  private bindInputs() {
    window.addEventListener("keydown", (event) => {
      this.keys.add(event.key.toLowerCase());
    });

    window.addEventListener("keyup", (event) => {
      this.keys.delete(event.key.toLowerCase());
    });

    this.app.stage.eventMode = "static";
    this.app.stage.hitArea = this.app.screen;
    this.app.stage.on("pointerdown", (event: FederatedPointerEvent) => {
      const point = event.getLocalPosition(this.world);
      const worldPoint = this.stageToWorld(point.x, point.y);
      const loot = this.findLootAt(worldPoint);
      if (loot) {
        this.openLoot(loot.payload.containerId);
        return;
      }

      const monster = this.findMonsterAt(worldPoint);
      if (monster) {
        this.selectMonster(monster.snapshot.monsterId);
        return;
      }

      this.clearTarget();
    });

    bindTouchJoystick(this.joystickEl, this.joystickKnobEl, this.joystickVector);
  }

  private tick(ticker: Ticker) {
    const deltaSeconds = ticker.deltaMS / 1000;
    this.updatePlayerMovement(deltaSeconds);
    this.updateLoadTestMonsters(deltaSeconds);
    this.updateMonsters(deltaSeconds);
    this.updateFloatingTexts(deltaSeconds);
    this.updateCamera();
    this.updatePerfMetrics(ticker.deltaMS);
  }

  private updatePlayerMovement(deltaSeconds: number) {
    if (!this.player || !this.playerContainer) {
      return;
    }

    const input = this.readInput();
    if (input.x === 0 && input.y === 0) {
      return;
    }

    const movementSpeed = this.getFinalMovementSpeed();
    const nextPosition = {
      x: this.player.position.x + input.x * movementSpeed * deltaSeconds,
      y: this.player.position.y + input.y * movementSpeed * deltaSeconds
    };

    if (!this.canPlayerMoveTo(nextPosition)) {
      return;
    }

    this.player.position = nextPosition;
    this.setDisplayPosition(this.playerContainer, this.player.position);
    this.trySendPlayerPosition();
  }

  private readInput() {
    let x = 0;
    let y = 0;

    if (this.keys.has("arrowleft") || this.keys.has("a")) {
      x -= 1;
    }

    if (this.keys.has("arrowright") || this.keys.has("d")) {
      x += 1;
    }

    if (this.keys.has("arrowdown") || this.keys.has("s")) {
      y -= 1;
    }

    if (this.keys.has("arrowup") || this.keys.has("w")) {
      y += 1;
    }

    if (Math.hypot(this.joystickVector.x, this.joystickVector.y) > 0.02) {
      x += this.joystickVector.x;
      y += this.joystickVector.y;
    }

    if (x === 0 && y === 0) {
      return { x, y };
    }

    const length = Math.hypot(x, y);
    return {
      x: x / length,
      y: y / length
    };
  }

  private getFinalMovementSpeed() {
    const levelBonus = Math.max(this.player.characterLevel.level - 1, 0);
    const levelMovementBonus = Math.min(levelBonus * 0.02, 1.5);
    const levelAdjustedMovementSpeed = this.player.stats.baseMovementSpeed + levelMovementBonus;
    const runningLevel = this.player.stats.skills?.running?.level ?? 0;
    const runningSpeedBonus = Math.min(runningLevel * 0.02, 1.5);
    return levelAdjustedMovementSpeed * (1 + runningSpeedBonus);
  }

  private canPlayerMoveTo(position: Vec2) {
    if (!this.isWalkablePosition(position, PLAYER_RADIUS)) {
      return false;
    }

    for (const monster of this.monsters.values()) {
      if (monster.snapshot.currentHp <= 0 || monster.snapshot.state === "dead") {
        continue;
      }

      const distance = this.distance(position, monster.targetPosition);
      if (distance < PLAYER_RADIUS + MONSTER_RADIUS) {
        return false;
      }
    }

    return true;
  }

  private isWalkablePosition(position: Vec2, radius: number) {
    const points: Vec2[] = [
      position,
      { x: position.x + radius, y: position.y },
      { x: position.x - radius, y: position.y },
      { x: position.x, y: position.y + radius },
      { x: position.x, y: position.y - radius },
      { x: position.x + radius, y: position.y + radius },
      { x: position.x + radius, y: position.y - radius },
      { x: position.x - radius, y: position.y + radius },
      { x: position.x - radius, y: position.y - radius }
    ];

    return points.every((point) => {
      const cellX = Math.floor(point.x + 0.5);
      const cellY = Math.floor(point.y + 0.5);
      return this.walkableByCell.get(`${cellX},${cellY}`) === true;
    });
  }

  private trySendPlayerPosition() {
    const now = performance.now();
    if (now - this.lastPositionSendAt < POSITION_SEND_INTERVAL_MS) {
      return;
    }

    if (this.distance(this.player.position, this.lastSentPosition) < MIN_POSITION_SEND_DISTANCE) {
      return;
    }

    this.lastPositionSendAt = now;
    this.lastSentPosition = { ...this.player.position };
    this.send({
      type: "player_position",
      payload: {
        playerId: this.player.playerId,
        x: this.player.position.x,
        y: this.player.position.y
      }
    });
  }

  private handleServerMessage(raw: string) {
    let message: ServerMessage;
    try {
      message = JSON.parse(raw) as ServerMessage;
    } catch {
      this.toast("Invalid server message");
      return;
    }

    switch (message.type) {
      case "world_snapshot":
        this.applyWorldSnapshot(message as WorldSnapshotMessage);
        break;
      case "monster_state":
        this.applyMonsterState(message as MonsterStateMessage);
        break;
      case "attack_result":
        this.applyAttackResult(message as AttackResultMessage);
        break;
      case "monster_attack_result":
        this.applyMonsterAttackResult(message as MonsterAttackResultMessage);
        break;
      case "player_position_correction":
        this.applyPlayerCorrection(message as PlayerCorrectionMessage);
        break;
      case "loot_container_spawned":
      case "loot_container_updated":
        this.applyLootContainer(message as LootContainerMessage);
        break;
      case "loot_container_removed":
        this.removeLootContainer((message as LootContainerRemovedMessage).payload.containerId);
        break;
      case "spell_created":
        this.spellPrepared = true;
        this.spellCastButton.disabled = !this.player.selectedTargetId;
        this.toast((message as SpellCreatedMessage).payload.displayName);
        break;
      case "spell_creation_failed":
        this.toast((message as SpellCreationFailedMessage).payload.reason);
        break;
      case "spell_result":
        this.applySpellResult(message as SpellResultMessage);
        break;
      case "character_level_up":
        this.showFloatingText(this.player.position, "LEVEL UP", 0xfacc15);
        break;
      case "skill_level_up":
        this.showFloatingText(this.player.position, "SKILL UP", 0x38bdf8);
        break;
      default:
        break;
    }
  }

  private applyWorldSnapshot(message: WorldSnapshotMessage) {
    if (this.loadTestCount > 0) {
      return;
    }

    for (const monster of this.monsters.values()) {
      monster.container.destroy({ children: true });
    }
    this.monsters.clear();

    for (const snapshot of message.payload.monsters) {
      this.spawnMonster(snapshot);
    }

    this.toast(`${message.payload.zoneId}: ${message.payload.monsters.length} monsters`);
  }

  private applyMonsterState(message: MonsterStateMessage) {
    if (this.loadTestCount > 0) {
      return;
    }

    for (const snapshot of message.payload.monsters) {
      const monster = this.monsters.get(snapshot.monsterId);
      if (!monster) {
        this.spawnMonster(snapshot);
        continue;
      }

      monster.snapshot = snapshot;
      monster.startPosition = { ...this.getMonsterDisplayPosition(monster) };
      monster.targetPosition = { ...snapshot.position };
      monster.interpolationTimer = 0;
      monster.isInterpolating = this.distance(monster.startPosition, monster.targetPosition) > 0.001;
      this.updateMonsterHealth(monster);

      if (snapshot.currentHp <= 0 || snapshot.state === "dead") {
        this.removeMonster(snapshot.monsterId);
      }
    }
  }

  private spawnMonster(snapshot: MonsterSnapshot) {
    if (snapshot.currentHp <= 0 || snapshot.state === "dead") {
      return;
    }

    const container = new Container();
    const selection = new Graphics()
      .circle(0, 0, TILE_SIZE * 0.36)
      .stroke({ color: 0xfacc15, width: 3 });
    selection.visible = false;

    const body = this.createMonsterBody(snapshot.monsterType);
    const hpBack = new Graphics()
      .roundRect(-20, -31, 40, 5, 2)
      .fill(0x1f2937)
      .stroke({ color: 0x020617, width: 1 });
    const hpFill = new Graphics();
    const nameText = new Text({
      text: snapshot.monsterType,
      style: {
        fill: "#f8fafc",
        fontSize: 12,
        fontWeight: "700",
        stroke: { color: "#111827", width: 3 }
      }
    });
    nameText.anchor.set(0.5, 1);
    nameText.y = -34;

    container.addChild(selection, body, hpBack, hpFill, nameText);
    this.entityLayer.addChild(container);

    const view: MonsterView = {
      container,
      body,
      selection,
      hpFill,
      nameText,
      snapshot,
      startPosition: { ...snapshot.position },
      targetPosition: { ...snapshot.position },
      interpolationTimer: 0,
      isInterpolating: false
    };
    this.monsters.set(snapshot.monsterId, view);
    this.setDisplayPosition(container, snapshot.position);
    this.updateMonsterHealth(view);
    return view;
  }

  private startLoadTest() {
    this.setConnection("Load test", false);
    this.perfModeEl.textContent = "Preparing";
    this.player.position = this.loadTestPlayerPosition();
    this.setDisplayPosition(this.playerContainer, this.player.position);
    this.lastSentPosition = { ...this.player.position };

    for (const monster of this.monsters.values()) {
      monster.container.destroy({ children: true });
    }
    this.monsters.clear();

    const casterTarget = Math.floor(this.loadTestCount * this.loadTestCastRatio);

    for (let index = 0; index < this.loadTestCount; index += 1) {
      const monsterType = index % 5 === 0 ? "wolf" : "slime";
      const maxHp = monsterType === "wolf" ? 70 : 40;
      const position = this.randomLoadTestPosition(index);
      const view = this.spawnMonster({
        monsterId: `load_${index + 1}`,
        monsterType,
        position,
        currentHp: maxHp,
        maxHp,
        state: "idle"
      });

      if (!view) {
        continue;
      }

      const angle = (index * 2.399963229728653 + Math.random() * 0.4) % (Math.PI * 2);
      const speed = LOAD_TEST_MONSTER_SPEED * (0.65 + Math.random() * 0.7);
      view.loadVelocity = {
        x: Math.cos(angle) * speed,
        y: Math.sin(angle) * speed
      };
      view.loadCaster = index < casterTarget;
      view.loadNextCastAt = this.randomLoadEffectTime();
    }

    this.toast(`Load test: ${this.monsters.size} monsters`);
    this.updateSelection();
  }

  private randomLoadTestPosition(seed: number) {
    const viewportWidth = this.app.screen.width / TILE_SIZE;
    const viewportHeight = this.app.screen.height / TILE_SIZE;
    const center = this.loadTestPlayerPosition();
    const minX = Math.max(1, center.x - viewportWidth * 0.46);
    const maxX = Math.min(this.map.width - 2, center.x + viewportWidth * 0.46);
    const minY = Math.max(1, center.y - viewportHeight * 0.46);
    const maxY = Math.min(this.map.height - 2, center.y + viewportHeight * 0.46);

    for (let attempt = 0; attempt < 60; attempt += 1) {
      const x = minX + Math.random() * Math.max(maxX - minX, 1);
      const y = minY + Math.random() * Math.max(maxY - minY, 1);
      const position = { x, y };
      if (this.isWalkablePosition(position, MONSTER_RADIUS)) {
        return position;
      }
    }

    return {
      x: 1 + (seed % Math.max(this.map.width - 2, 1)),
      y: 1 + (Math.floor(seed / Math.max(this.map.width - 2, 1)) % Math.max(this.map.height - 2, 1))
    };
  }

  private updateLoadTestMonsters(deltaSeconds: number) {
    if (this.loadTestCount <= 0) {
      return;
    }

    this.loadTestElapsed += deltaSeconds;
    const center = this.loadTestPlayerPosition();
    const maxDistanceFromCenter = Math.max(
      this.app.screen.width / TILE_SIZE,
      this.app.screen.height / TILE_SIZE
    ) * 0.52;

    for (const monster of this.monsters.values()) {
      if (!monster.loadVelocity) {
        continue;
      }

      const current = monster.targetPosition;
      let nextPosition = {
        x: current.x + monster.loadVelocity.x * deltaSeconds,
        y: current.y + monster.loadVelocity.y * deltaSeconds
      };

      const outOfArena = this.distance(nextPosition, center) > maxDistanceFromCenter;
      if (outOfArena || !this.isWalkablePosition(nextPosition, MONSTER_RADIUS)) {
        const angle = Math.atan2(center.y - current.y, center.x - current.x) +
          (Math.random() - 0.5) * Math.PI * 0.75;
        const speed = LOAD_TEST_MONSTER_SPEED * (0.65 + Math.random() * 0.7);
        monster.loadVelocity = {
          x: Math.cos(angle) * speed,
          y: Math.sin(angle) * speed
        };
        nextPosition = {
          x: current.x + monster.loadVelocity.x * deltaSeconds,
          y: current.y + monster.loadVelocity.y * deltaSeconds
        };
      }

      monster.targetPosition = nextPosition;
      monster.startPosition = nextPosition;
      this.setDisplayPosition(monster.container, nextPosition);

      if (monster.loadCaster && (monster.loadNextCastAt ?? 0) <= this.loadTestElapsed) {
        monster.loadNextCastAt = this.loadTestElapsed + this.randomLoadEffectTime();
        this.drawSpellArc(nextPosition, this.player.position);
        this.showFloatingText(nextPosition, String(1 + Math.floor(Math.random() * 9)), 0xfef08a);
      }
    }
  }

  private randomLoadEffectTime() {
    return LOAD_TEST_EFFECT_INTERVAL_MIN +
      Math.random() * (LOAD_TEST_EFFECT_INTERVAL_MAX - LOAD_TEST_EFFECT_INTERVAL_MIN);
  }

  private createMonsterBody(monsterType: string) {
    const body = new Graphics();
    if (monsterType === "wolf") {
      body
        .poly([
          -TILE_SIZE * 0.3,
          0,
          0,
          -TILE_SIZE * 0.24,
          TILE_SIZE * 0.32,
          0,
          0,
          TILE_SIZE * 0.24
        ])
        .fill(0xb45309)
        .stroke({ color: 0x431407, width: 3 });
      return body;
    }

    body
      .ellipse(0, 1, TILE_SIZE * 0.28, TILE_SIZE * 0.23)
      .fill(0x65a30d)
      .stroke({ color: 0x1a2e05, width: 3 });
    return body;
  }

  private updateMonsters(deltaSeconds: number) {
    for (const monster of this.monsters.values()) {
      if (!monster.isInterpolating) {
        continue;
      }

      monster.interpolationTimer += deltaSeconds;
      const t = Math.min(monster.interpolationTimer / INTERPOLATION_DURATION, 1);
      const position = {
        x: this.lerp(monster.startPosition.x, monster.targetPosition.x, t),
        y: this.lerp(monster.startPosition.y, monster.targetPosition.y, t)
      };
      this.setDisplayPosition(monster.container, position);

      if (t >= 1) {
        monster.isInterpolating = false;
      }
    }
  }

  private updateMonsterHealth(monster: MonsterView) {
    const ratio = monster.snapshot.maxHp > 0
      ? Math.max(0, Math.min(monster.snapshot.currentHp / monster.snapshot.maxHp, 1))
      : 0;
    monster.hpFill
      .clear()
      .roundRect(-20, -31, 40 * ratio, 5, 2)
      .fill(0xef4444);
  }

  private applyAttackResult(message: AttackResultMessage) {
    const target = this.monsters.get(message.payload.targetId);
    if (!message.payload.accepted) {
      this.toast(message.payload.reason ?? "Attack rejected");
      return;
    }

    if (!target) {
      return;
    }

    if (message.payload.dodged || message.payload.blocked) {
      this.showFloatingText(
        target.targetPosition,
        message.payload.dodged ? "DODGED" : "BLOCKED",
        0xfacc15
      );
      return;
    }

    target.snapshot.currentHp = message.payload.monsterCurrentHp;
    target.snapshot.maxHp = message.payload.monsterMaxHp;
    this.updateMonsterHealth(target);
    this.showFloatingText(target.targetPosition, String(message.payload.damage), 0xffedd5);

    if (message.payload.killed) {
      this.removeMonster(message.payload.targetId);
    }
  }

  private applySpellResult(message: SpellResultMessage) {
    const target = this.monsters.get(message.payload.targetId);
    if (!target) {
      return;
    }

    target.snapshot.currentHp = message.payload.monsterCurrentHp;
    target.snapshot.maxHp = message.payload.monsterMaxHp;
    this.updateMonsterHealth(target);
    this.drawSpellArc(this.player.position, target.targetPosition);
    this.showFloatingText(target.targetPosition, String(message.payload.damage), 0xfef08a);

    if (message.payload.killed) {
      this.removeMonster(message.payload.targetId);
    }
  }

  private applyMonsterAttackResult(message: MonsterAttackResultMessage) {
    if (message.payload.playerId !== this.player.playerId) {
      return;
    }

    if (message.payload.dodged || message.payload.blocked) {
      this.showFloatingText(
        this.player.position,
        message.payload.dodged ? "DODGED" : "BLOCKED",
        0x93c5fd
      );
      return;
    }

    this.player.currentHp = message.payload.playerCurrentHp;
    this.player.stats.maxHp = message.payload.playerMaxHp;
    this.updateHud();
    this.showFloatingText(this.player.position, String(message.payload.damage), 0xfca5a5);
  }

  private applyPlayerCorrection(message: PlayerCorrectionMessage) {
    if (message.payload.playerId !== this.player.playerId) {
      return;
    }

    this.player.position = {
      x: message.payload.x,
      y: message.payload.y
    };
    this.lastSentPosition = { ...this.player.position };
    this.setDisplayPosition(this.playerContainer, this.player.position);
    this.toast(message.payload.reason);
  }

  private removeMonster(monsterId: string) {
    const monster = this.monsters.get(monsterId);
    if (!monster) {
      return;
    }

    monster.container.destroy({ children: true });
    this.monsters.delete(monsterId);

    if (this.player.selectedTargetId === monsterId) {
      this.player.selectedTargetId = undefined;
      this.updateSelection();
    }
  }

  private applyLootContainer(message: LootContainerMessage) {
    const existing = this.loot.get(message.payload.containerId);
    if (existing) {
      existing.payload = message.payload;
      if (this.selectedLootId === message.payload.containerId) {
        this.renderLootPanel(message.payload);
      }
      return;
    }

    const container = new Container();
    const sprite = new Sprite(this.lootTexture);
    sprite.anchor.set(0.5);
    sprite.width = TILE_SIZE * 0.46;
    sprite.height = TILE_SIZE * 0.46;
    container.addChild(sprite);
    this.setDisplayPosition(container, message.payload.position);
    this.lootLayer.addChild(container);
    this.loot.set(message.payload.containerId, {
      container,
      sprite,
      payload: message.payload
    });
  }

  private removeLootContainer(containerId: string) {
    const loot = this.loot.get(containerId);
    if (!loot) {
      return;
    }

    loot.container.destroy({ children: true });
    this.loot.delete(containerId);

    if (this.selectedLootId === containerId) {
      this.selectedLootId = undefined;
      this.lootPanel.classList.add("is-hidden");
    }
  }

  private openLoot(containerId: string) {
    const loot = this.loot.get(containerId);
    if (!loot) {
      return;
    }

    this.selectedLootId = containerId;
    this.renderLootPanel(loot.payload);
    this.lootPanel.classList.remove("is-hidden");
  }

  private renderLootPanel(payload: LootContainerPayload) {
    this.lootList.innerHTML = "";
    for (const item of payload.items ?? []) {
      const row = document.createElement("div");
      row.className = "loot-item";
      row.innerHTML = `<span>${item.name}</span><span>${item.quantity}</span>`;
      this.lootList.appendChild(row);
    }
  }

  private selectMonster(monsterId: string) {
    this.player.selectedTargetId = monsterId;
    this.updateSelection();
    this.send({
      type: "select_target",
      payload: {
        playerId: this.player.playerId,
        targetId: monsterId
      }
    });
  }

  private clearTarget() {
    if (!this.player.selectedTargetId) {
      return;
    }

    this.player.selectedTargetId = undefined;
    this.updateSelection();
    this.send({
      type: "clear_target",
      payload: {
        playerId: this.player.playerId
      }
    });
  }

  private updateSelection() {
    for (const monster of this.monsters.values()) {
      monster.selection.visible = monster.snapshot.monsterId === this.player.selectedTargetId;
    }

    const selected = this.player.selectedTargetId
      ? this.monsters.get(this.player.selectedTargetId)
      : undefined;
    this.selectedTargetEl.textContent = selected
      ? selected.snapshot.monsterId
      : "No target";
    this.selectedTargetEl.disabled = !selected;
    this.spellCastButton.disabled = !selected || !this.spellPrepared;
  }

  private findMonsterAt(position: Vec2) {
    let closest: MonsterView | undefined;
    let closestDistance = Number.POSITIVE_INFINITY;

    for (const monster of this.monsters.values()) {
      const distance = this.distance(position, monster.targetPosition);
      if (distance < 0.6 && distance < closestDistance) {
        closest = monster;
        closestDistance = distance;
      }
    }

    return closest;
  }

  private findLootAt(position: Vec2) {
    for (const loot of this.loot.values()) {
      if (this.distance(position, loot.payload.position) < 0.65) {
        return loot;
      }
    }

    return undefined;
  }

  private showFloatingText(position: Vec2, text: string, color: number) {
    const container = new Container();
    const label = new Text({
      text,
      style: {
        fill: color,
        fontSize: 16,
        fontWeight: "800",
        stroke: { color: "#111827", width: 4 }
      }
    });
    label.anchor.set(0.5);
    container.addChild(label);
    this.setDisplayPosition(container, {
      x: position.x,
      y: position.y + DAMAGE_OFFSET_Y
    });
    this.effectLayer.addChild(container);
    this.floatingTexts.push({ container, text: label, elapsed: 0 });
  }

  private updateFloatingTexts(deltaSeconds: number) {
    for (let index = this.floatingTexts.length - 1; index >= 0; index -= 1) {
      const floating = this.floatingTexts[index];
      floating.elapsed += deltaSeconds;
      floating.container.y -= TILE_SIZE * 0.9 * deltaSeconds;

      if (floating.elapsed > 0.35) {
        const fade = Math.min((floating.elapsed - 0.35) / (FLOATING_TEXT_LIFETIME - 0.35), 1);
        floating.text.alpha = 1 - fade;
      }

      if (floating.elapsed >= FLOATING_TEXT_LIFETIME) {
        floating.container.destroy({ children: true });
        this.floatingTexts.splice(index, 1);
      }
    }
  }

  private drawSpellArc(from: Vec2, to: Vec2) {
    const arc = new Graphics();
    const start = this.worldToStage(from);
    const end = this.worldToStage(to);
    arc
      .moveTo(start.x, start.y)
      .quadraticCurveTo(
        (start.x + end.x) * 0.5,
        Math.min(start.y, end.y) - TILE_SIZE * 0.7,
        end.x,
        end.y
      )
      .stroke({ color: 0xf97316, width: 4, alpha: 0.9 });
    this.effectLayer.addChild(arc);

    window.setTimeout(() => {
      arc.destroy();
    }, 180);
  }

  private updateCamera() {
    if (!this.playerContainer) {
      return;
    }

    const mapWidth = this.map.width * TILE_SIZE;
    const mapHeight = this.map.height * TILE_SIZE;
    const targetX = this.app.screen.width * 0.5 - this.playerContainer.x;
    const targetY = this.app.screen.height * 0.5 - this.playerContainer.y;
    const minX = Math.min(0, this.app.screen.width - mapWidth);
    const minY = Math.min(0, this.app.screen.height - mapHeight);
    this.world.x = this.clamp(targetX, minX, 0);
    this.world.y = this.clamp(targetY, minY, 0);
  }

  private updatePerfMetrics(deltaMS: number) {
    this.frameSamples.push(deltaMS);
    if (this.frameSamples.length > 180) {
      this.frameSamples.shift();
    }

    this.perfElapsed += deltaMS;
    if (this.perfElapsed < 500 || this.frameSamples.length === 0) {
      return;
    }

    this.perfElapsed = 0;
    const sorted = [...this.frameSamples].sort((a, b) => a - b);
    const total = this.frameSamples.reduce((sum, sample) => sum + sample, 0);
    const averageFrame = total / this.frameSamples.length;
    const p95Index = Math.min(sorted.length - 1, Math.floor(sorted.length * 0.95));
    const p95Frame = sorted[p95Index];
    const fps = averageFrame > 0 ? 1000 / averageFrame : 0;
    const casterCount = this.loadTestCount > 0
      ? [...this.monsters.values()].filter((monster) => monster.loadCaster).length
      : 0;

    this.perfModeEl.textContent = this.loadTestCount > 0
      ? `${this.monsters.size} monsters, ${casterCount} casters`
      : `${this.monsters.size + 1} entities`;
    this.perfFpsEl.textContent = `${fps.toFixed(0)} FPS`;
    this.perfFrameEl.textContent = `${averageFrame.toFixed(1)} ms avg, ${p95Frame.toFixed(1)} ms p95`;
  }

  private updateHud() {
    this.playerNameEl.textContent = `${this.player.name} L${this.player.characterLevel.level}`;
    const hpRatio = this.player.stats.maxHp > 0
      ? Math.max(0, Math.min(this.player.currentHp / this.player.stats.maxHp, 1))
      : 0;
    const manaRatio = this.player.stats.maxMana > 0
      ? Math.max(0, Math.min(this.player.currentMana / this.player.stats.maxMana, 1))
      : 0;
    this.playerHpFill.style.width = `${hpRatio * 100}%`;
    this.playerManaFill.style.width = `${manaRatio * 100}%`;
    this.hpValueEl.textContent = `${this.player.currentHp}/${this.player.stats.maxHp}`;
    this.manaValueEl.textContent = `${this.player.currentMana}/${this.player.stats.maxMana}`;
  }

  private setConnection(label: string, open: boolean) {
    this.connectionEl.textContent = label;
    this.connectionDotEl.classList.toggle("is-open", open);
  }

  private send(message: unknown) {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return;
    }

    this.socket.send(JSON.stringify(message));
  }

  private toast(message: string) {
    const toast = document.createElement("div");
    toast.className = "toast";
    toast.textContent = message;
    this.toastStack.appendChild(toast);
    window.setTimeout(() => {
      toast.remove();
    }, 2800);
  }

  private getMonsterDisplayPosition(monster: MonsterView) {
    const stagePosition = monster.container.position;
    return this.stageToWorld(stagePosition.x, stagePosition.y);
  }

  private setDisplayPosition(container: Container, position: Vec2) {
    const stagePosition = this.worldToStage(position);
    container.position.set(stagePosition.x, stagePosition.y);
  }

  private worldToStage(position: Vec2) {
    return {
      x: (position.x + 0.5) * TILE_SIZE,
      y: (this.map.height - position.y - 0.5) * TILE_SIZE
    };
  }

  private stageToWorld(x: number, y: number) {
    return {
      x: x / TILE_SIZE - 0.5,
      y: this.map.height - y / TILE_SIZE - 0.5
    };
  }

  private distance(a: Vec2, b: Vec2) {
    return Math.hypot(a.x - b.x, a.y - b.y);
  }

  private lerp(a: number, b: number, t: number) {
    return a + (b - a) * t;
  }

  private clamp(value: number, min: number, max: number) {
    return Math.min(Math.max(value, min), max);
  }
}
