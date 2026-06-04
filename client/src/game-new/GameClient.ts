import { TILE_SIZE } from "../game/constants";
import type { GameplayMap, ServerMessage, WorldSnapshotMessage } from "../shared/types";
import { createPixiGameApp, type PixiGameApp } from "./app/createPixiGameApp";
import { loadGameAssets } from "./assets/loadGameAssets";
import { renderInitialSnapshot } from "./entities/renderInitialSnapshot";
import { loadMap } from "./map/loadMap";
import { renderMap } from "./map/renderMap";
import { GameConnection, type ConnectionStatus } from "./network/GameConnection";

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
  private connection?: GameConnection;
  private statusEl?: HTMLElement;
  private removeEventHandlers?: () => void;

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
      this.setStatus("Loading map");

      const [assets, map] = await Promise.all([
        loadGameAssets(),
        loadMap()
      ]);
      if (this.destroyed) {
        return;
      }

      this.map = map;
      renderMap(pixi.tileLayer, map, assets);
      this.centerMap(pixi, map.width * TILE_SIZE, map.height * TILE_SIZE);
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
    this.connection?.close();
    this.connection = undefined;

    try {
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
    `;

    this.statusEl = this.options.root.querySelector<HTMLElement>("[data-game-status]") ?? undefined;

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

    renderInitialSnapshot(this.pixi.entityLayer, this.map, message.payload);

    const playerName = message.payload.player?.name ?? "character";
    this.setStatus(`${playerName} entered ${message.payload.zoneId}: ${message.payload.monsters.length} monsters`);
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

  private centerMap(pixi: PixiGameApp, mapWidth: number, mapHeight: number) {
    const updatePosition = () => {
      pixi.world.x = Math.round((pixi.app.screen.width - mapWidth) / 2);
      pixi.world.y = Math.round((pixi.app.screen.height - mapHeight) / 2);
    };

    updatePosition();
    pixi.app.renderer.on("resize", updatePosition);

    const previousRemoveEventHandlers = this.removeEventHandlers;
    this.removeEventHandlers = () => {
      previousRemoveEventHandlers?.();
      pixi.app.renderer.off("resize", updatePosition);
    };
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
