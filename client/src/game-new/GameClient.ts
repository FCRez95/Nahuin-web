import type { Ticker } from "pixi.js";
import {
  MIN_POSITION_SEND_DISTANCE,
  POSITION_SEND_INTERVAL_MS,
  TILE_SIZE
} from "../game/constants";
import type {
  GameplayMap,
  PlayerCorrectionMessage,
  PlayerSnapshot,
  ServerMessage,
  Vec2,
  WorldSnapshotMessage
} from "../shared/types";
import { createPixiGameApp, type PixiGameApp } from "./app/createPixiGameApp";
import { loadGameAssets } from "./assets/loadGameAssets";
import {
  renderInitialSnapshot,
  type PlayerView,
  type SnapshotMonsterView
} from "./entities/renderInitialSnapshot";
import { GameInput } from "./input/GameInput";
import {
  clamp,
  createWalkabilityIndex,
  distance,
  setDisplayPosition,
  type WalkabilityIndex
} from "./map/coordinates";
import { loadMap } from "./map/loadMap";
import { renderMap } from "./map/renderMap";
import { GameConnection, type ConnectionStatus } from "./network/GameConnection";
import { nextPlayerPosition } from "./player/movement";

export type GameClientOptions = {
  root: HTMLDivElement;
  characterId: string;
  accessToken: string;
  onBackToCharacters: () => void | Promise<void>;
};

export class GameClient {
  private destroyed = false;
  private pixi?: PixiGameApp;
  private map?: GameplayMap;
  private walkabilityIndex?: WalkabilityIndex;
  private input?: GameInput;
  private connection?: GameConnection;
  private player?: PlayerSnapshot;
  private playerView?: PlayerView;
  private monsters = new Map<string, SnapshotMonsterView>();
  private statusEl?: HTMLElement;
  private removeEventHandlers?: () => void;
  private tickerHandler?: (ticker: Ticker) => void;
  private lastPositionSendAt = 0;
  private lastSentPosition?: Vec2;

  constructor(private readonly options: GameClientOptions) {}

  async start() {
    this.buildShell();

    try {
      const stage = this.requireStage();
      const pixi = await createPixiGameApp(stage);
      if (this.destroyed) {
        pixi.destroy();
        return;
      }

      this.pixi = pixi;
      this.startTicker(pixi);
      this.setStatus("Loading map");

      const [assets, map] = await Promise.all([
        loadGameAssets(),
        loadMap()
      ]);
      if (this.destroyed) {
        return;
      }

      this.map = map;
      this.walkabilityIndex = createWalkabilityIndex(map);
      renderMap(pixi.tileLayer, map, assets);
      this.updateCamera();
      this.bindCameraResize(pixi);
      this.connect();
    } catch (error) {
      this.setStatus(error instanceof Error ? error.message : String(error), "error");
      throw error;
    }
  }

  destroy() {
    this.destroyed = true;
    this.removeEventHandlers?.();
    this.removeEventHandlers = undefined;
    this.input?.destroy();
    this.input = undefined;
    this.connection?.close();
    this.connection = undefined;

    try {
      if (this.tickerHandler && this.pixi) {
        this.pixi.app.ticker.remove(this.tickerHandler);
      }
      this.tickerHandler = undefined;
      this.pixi?.destroy();
    } finally {
      this.pixi = undefined;
      this.options.root.replaceChildren();
      this.options.root.className = "";
    }
  }

  private buildShell() {
    this.options.root.className = "game-client-shell";
    this.options.root.innerHTML = `
      <div class="game-client-stage" data-game-stage></div>
      <div class="game-client-overlay">
        <button type="button" class="game-client-back" data-back-to-characters>Back</button>
        <section class="game-client-panel" aria-label="Game status">
          <div>
            <p class="game-client-kicker">Nahuin</p>
            <h1>Entering World</h1>
          </div>
          <div class="game-client-meta">
            <span>Character</span>
            <strong>${escapeHtml(this.options.characterId)}</strong>
          </div>
          <p class="game-client-status" data-game-status>Booting renderer</p>
        </section>
      </div>
      <div class="touch-joystick" data-touch-joystick aria-label="Movement joystick">
        <div class="touch-joystick-knob" data-touch-joystick-knob></div>
      </div>
    `;

    this.statusEl = this.options.root.querySelector<HTMLElement>("[data-game-status]") ?? undefined;
    this.input = new GameInput(this.options.root);

    const backButton = this.options.root.querySelector<HTMLButtonElement>(
      "[data-back-to-characters]"
    );
    const onClick = () => {
      void this.options.onBackToCharacters();
    };
    backButton?.addEventListener("click", onClick);
    this.removeEventHandlers = () => {
      backButton?.removeEventListener("click", onClick);
    };
  }

  private connect() {
    this.connection = new GameConnection({
      characterId: this.options.characterId,
      accessToken: this.options.accessToken,
      onStatus: (status) => {
        this.setConnectionStatus(status);
      },
      onMessage: (message) => {
        this.handleServerMessage(message);
      }
    });
    this.connection.connect();
  }

  private handleServerMessage(message: ServerMessage) {
    switch (message.type) {
      case "world_snapshot":
        this.applyWorldSnapshot(message as WorldSnapshotMessage);
        return;
      case "player_position_correction":
        this.applyPlayerCorrection(message as PlayerCorrectionMessage);
        return;
      case "enter_world_failed":
        this.setStatus(
          String((message.payload as { reason?: string } | undefined)?.reason ?? "Could not enter world"),
          "error"
        );
        return;
      default:
        return;
    }
  }

  private applyWorldSnapshot(message: WorldSnapshotMessage) {
    if (!this.pixi || !this.map) {
      return;
    }

    const views = renderInitialSnapshot(this.pixi.entityLayer, this.map, message.payload);
    this.player = message.payload.player;
    this.playerView = views.player;
    this.monsters = views.monsters;
    if (this.player) {
      this.lastSentPosition = { ...this.player.position };
    }
    this.updateCamera();

    const playerName = message.payload.player?.name ?? "character";
    this.setStatus(`${playerName} entered ${message.payload.zoneId}: ${message.payload.monsters.length} monsters`);
  }

  private applyPlayerCorrection(message: PlayerCorrectionMessage) {
    if (!this.player || !this.playerView || !this.map) {
      return;
    }

    if (message.payload.playerId !== this.player.playerId) {
      return;
    }

    this.player.position = {
      x: message.payload.x,
      y: message.payload.y
    };
    this.lastSentPosition = { ...this.player.position };
    setDisplayPosition(this.playerView.container, this.map, this.player.position);
    this.updateCamera();
  }

  private setConnectionStatus(status: ConnectionStatus) {
    switch (status) {
      case "connecting":
        this.setStatus("Connecting to world");
        return;
      case "online":
        this.setStatus("Entering world");
        return;
      case "offline":
        if (!this.destroyed) {
          this.setStatus("Disconnected", "error");
        }
        return;
      case "error":
        this.setStatus("WebSocket error", "error");
        return;
    }
  }

  private bindCameraResize(pixi: PixiGameApp) {
    const updatePosition = () => {
      this.updateCamera();
    };

    pixi.app.renderer.on("resize", updatePosition);

    const previousRemoveEventHandlers = this.removeEventHandlers;
    this.removeEventHandlers = () => {
      previousRemoveEventHandlers?.();
      pixi.app.renderer.off("resize", updatePosition);
    };
  }

  private startTicker(pixi: PixiGameApp) {
    this.tickerHandler = (ticker) => {
      this.tick(ticker);
    };
    pixi.app.ticker.add(this.tickerHandler);
  }

  private tick(ticker: Ticker) {
    const deltaSeconds = ticker.deltaMS / 1000;
    this.updatePlayerMovement(deltaSeconds);
    this.updateCamera();
  }

  private updatePlayerMovement(deltaSeconds: number) {
    if (
      !this.player ||
      !this.playerView ||
      !this.map ||
      !this.walkabilityIndex ||
      !this.input
    ) {
      return;
    }

    const position = nextPlayerPosition({
      player: this.player,
      input: this.input.readMovement(),
      deltaSeconds,
      map: this.map,
      walkabilityIndex: this.walkabilityIndex,
      monsters: this.monsters
    });
    if (!position) {
      return;
    }

    this.player.position = position;
    setDisplayPosition(this.playerView.container, this.map, this.player.position);
    this.trySendPlayerPosition();
  }

  private trySendPlayerPosition() {
    if (!this.player) {
      return;
    }

    const now = performance.now();
    if (now - this.lastPositionSendAt < POSITION_SEND_INTERVAL_MS) {
      return;
    }

    if (
      this.lastSentPosition &&
      distance(this.player.position, this.lastSentPosition) < MIN_POSITION_SEND_DISTANCE
    ) {
      return;
    }

    this.lastPositionSendAt = now;
    this.lastSentPosition = { ...this.player.position };
    this.connection?.sendPlayerPosition(this.player.playerId, this.player.position);
  }

  private updateCamera() {
    if (!this.pixi || !this.map) {
      return;
    }

    const mapWidth = this.map.width * TILE_SIZE;
    const mapHeight = this.map.height * TILE_SIZE;
    const minX = Math.min(0, this.pixi.app.screen.width - mapWidth);
    const minY = Math.min(0, this.pixi.app.screen.height - mapHeight);

    if (!this.playerView) {
      this.pixi.world.x = Math.round(clamp((this.pixi.app.screen.width - mapWidth) / 2, minX, 0));
      this.pixi.world.y = Math.round(clamp((this.pixi.app.screen.height - mapHeight) / 2, minY, 0));
      return;
    }

    const targetX = this.pixi.app.screen.width * 0.5 - this.playerView.container.x;
    const targetY = this.pixi.app.screen.height * 0.5 - this.playerView.container.y;
    this.pixi.world.x = Math.round(clamp(targetX, minX, 0));
    this.pixi.world.y = Math.round(clamp(targetY, minY, 0));
  }

  private requireStage() {
    const stage = this.options.root.querySelector<HTMLElement>("[data-game-stage]");
    if (!stage) {
      throw new Error("Missing game stage");
    }

    return stage;
  }

  private setStatus(message: string, tone: "default" | "error" = "default") {
    if (!this.statusEl) {
      return;
    }

    this.statusEl.textContent = message;
    this.statusEl.dataset.tone = tone;
  }
}

function escapeHtml(value: string) {
  return value.replace(/[&<>"']/g, (character) => {
    switch (character) {
      case "&":
        return "&amp;";
      case "<":
        return "&lt;";
      case ">":
        return "&gt;";
      case "\"":
        return "&quot;";
      case "'":
        return "&#39;";
      default:
        return character;
    }
  });
}
