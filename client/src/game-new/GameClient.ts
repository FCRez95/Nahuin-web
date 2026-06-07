import type { Ticker } from "pixi.js";
import type {
  AttackResultMessage,
  CharacterRefreshRequiredMessage,
  LootContainerMessage,
  LootContainerRemovedMessage,
  MagicSpecializationPointSpendFailedMessage,
  MonsterAttackResultMessage,
  MonsterStateMessage,
  PlayerCorrectionMessage,
  PlayerJoinedMessage,
  PlayerLeftMessage,
  PlayerMovedMessage,
  ServerMessage,
  SpellCreatedMessage,
  SpellCreationFailedMessage,
  SpellResultMessage,
  WorldSnapshotMessage
} from "../shared/types";
import { CharacterController } from "./character/CharacterController";
import { BattleController } from "./combat/BattleController";
import { GameInput } from "./input/GameInput";
import { LootController } from "./loot/LootController";
import { MagicController } from "./magic/MagicController";
import {
  activateMobileGameMode,
  type MobileGameModeController
} from "./mobile/MobileGameMode";
import { GameConnection, type ConnectionStatus } from "./network/GameConnection";
import { PlayerController } from "./player/PlayerController";
import { ProgressionController } from "./progression/ProgressionController";
import { GameScene } from "./scene/GameScene";
import { TargetController } from "./targeting/TargetController";
import { GameShell } from "./ui/GameShell";

export type GameClientOptions = {
  root: HTMLDivElement;
  characterId: string;
  accessToken: string;
  onBackToCharacters: () => void | Promise<void>;
};

export class GameClient {
  private destroyed = false;
  private shell?: GameShell;
  private input?: GameInput;
  private scene?: GameScene;
  private connection?: GameConnection;
  private playerController?: PlayerController;
  private targetController?: TargetController;
  private battleController?: BattleController;
  private progressionController?: ProgressionController;
  private lootController?: LootController;
  private characterController?: CharacterController;
  private magicController?: MagicController;
  private mobileGameMode?: MobileGameModeController;
  private removeTickerHandler?: () => void;
  private enterWorldFailed = false;

  constructor(private readonly options: GameClientOptions) {}

  async start() {
    const shell = new GameShell({
      root: this.options.root,
      characterId: this.options.characterId,
      onBackToCharacters: this.options.onBackToCharacters
    });
    this.shell = shell;
    shell.mount();
    this.mobileGameMode = activateMobileGameMode(this.options.root);

    const input = new GameInput(this.options.root, {
      toGameViewportPoint: this.mobileGameMode.toGameViewportPoint,
      onSceneTap: (tap) => {
        if (this.lootController?.handleSceneTap(tap)) {
          return;
        }
        this.targetController?.handleSceneTap(tap);
      }
    });
    this.input = input;

    const scene = new GameScene();
    this.scene = scene;

    try {
      shell.setStatus("Loading map");
      await scene.load(shell.stageElement());
      if (this.destroyed) {
        scene.destroy();
        return;
      }

      const connection = this.createConnection();
      this.connection = connection;

      this.playerController = new PlayerController({
        scene,
        input,
        connection
      });
      this.targetController = new TargetController({
        scene,
        connection,
        shell
      });
      this.battleController = new BattleController({
        scene,
        shell,
        targetController: this.targetController
      });
      this.progressionController = new ProgressionController({
        scene,
        shell
      });
      this.lootController = new LootController({
        scene,
        connection,
        shell
      });
      this.characterController = new CharacterController({
        shell,
        connection,
        getPlayer: () => this.scene?.playerSnapshot()
      });
      this.magicController = new MagicController({
        shell,
        connection,
        scene,
        getPlayer: () => this.scene?.playerSnapshot(),
        getSelectedTargetId: () => this.targetController?.selectedTarget()
      });
      shell.bindLootActions({
        onPickAll: () => {
          this.lootController?.pickAll();
        },
        onPickSelected: () => {
          this.lootController?.pickSelected();
        },
        onSelectItem: (itemInstanceId) => {
          this.lootController?.selectItem(itemInstanceId);
        },
        onClose: () => {
          this.lootController?.closeLoot();
        }
      });
      this.startTicker(scene);
      connection.connect();
    } catch (error) {
      shell.setStatus(error instanceof Error ? error.message : String(error), "error");
      throw error;
    }
  }

  destroy() {
    this.destroyed = true;
    this.removeTickerHandler?.();
    this.removeTickerHandler = undefined;
    this.input?.destroy();
    this.input = undefined;
    this.mobileGameMode?.destroy();
    this.mobileGameMode = undefined;
    this.connection?.close();
    this.connection = undefined;
    this.playerController = undefined;
    this.targetController = undefined;
    this.battleController = undefined;
    this.progressionController = undefined;
    this.lootController = undefined;
    this.characterController?.destroy();
    this.characterController = undefined;
    this.magicController?.destroy();
    this.magicController = undefined;

    try {
      this.scene?.destroy();
    } finally {
      this.scene = undefined;
      this.shell?.destroy();
      this.shell = undefined;
    }
  }

  private createConnection() {
    return new GameConnection({
      characterId: this.options.characterId,
      accessToken: this.options.accessToken,
      onStatus: (status) => {
        this.setConnectionStatus(status);
      },
      onMessage: (message) => {
        this.handleServerMessage(message);
      }
    });
  }

  private startTicker(scene: GameScene) {
    this.removeTickerHandler = scene.onTick((ticker) => {
      this.tick(ticker);
    });
  }

  private tick(ticker: Ticker) {
    const deltaSeconds = ticker.deltaMS / 1000;
    this.playerController?.tick(deltaSeconds);
    this.scene?.tick(deltaSeconds);
  }

  private handleServerMessage(message: ServerMessage) {
    switch (message.type) {
      case "world_snapshot":
        this.applyWorldSnapshot(message as WorldSnapshotMessage);
        return;
      case "monster_state":
        this.scene?.applyMonsterState(message as MonsterStateMessage);
        this.targetController?.syncWithScene();
        return;
      case "player_joined":
        this.scene?.applyPlayerJoined(message as PlayerJoinedMessage);
        return;
      case "player_moved":
        this.scene?.applyPlayerMoved(message as PlayerMovedMessage);
        return;
      case "player_left":
        this.scene?.applyPlayerLeft(message as PlayerLeftMessage);
        return;
      case "attack_result":
        this.battleController?.applyAttackResult(message as AttackResultMessage);
        return;
      case "monster_attack_result":
        this.battleController?.applyMonsterAttackResult(message as MonsterAttackResultMessage);
        return;
      case "spell_created":
        this.magicController?.applySpellCreated(message as SpellCreatedMessage);
        return;
      case "spell_creation_failed":
        this.magicController?.applySpellCreationFailed(message as SpellCreationFailedMessage);
        return;
      case "spell_result":
        this.magicController?.applySpellResult(message as SpellResultMessage);
        this.battleController?.applySpellResult(message as SpellResultMessage);
        return;
      case "player_position_correction":
        this.playerController?.applyCorrection(message as PlayerCorrectionMessage);
        return;
      case "loot_container_spawned":
      case "loot_container_updated":
        this.lootController?.applyContainer(message as LootContainerMessage);
        return;
      case "loot_container_removed":
        this.lootController?.removeContainer(message as LootContainerRemovedMessage);
        return;
      case "character_level_up":
        this.progressionController?.applyCharacterLevelUp();
        this.characterController?.refreshIfOpen();
        this.magicController?.refreshCharacterSummary();
        return;
      case "skill_level_up":
        this.progressionController?.applySkillLevelUp();
        this.characterController?.refreshIfOpen();
        this.magicController?.refreshCharacterSummary();
        return;
      case "character_refresh_required":
        this.applyCharacterRefreshRequired(message as CharacterRefreshRequiredMessage);
        return;
      case "magic_specialization_point_spend_failed":
        this.characterController?.applyMagicSpecializationPointSpendFailed(
          (message as MagicSpecializationPointSpendFailedMessage).payload.reason
        );
        return;
      case "enter_world_failed":
        this.enterWorldFailed = true;
        this.shell?.setStatus(
          String((message.payload as { reason?: string } | undefined)?.reason ?? "Could not enter world"),
          "error"
        );
        return;
      default:
        return;
    }
  }

  private applyCharacterRefreshRequired(_message: CharacterRefreshRequiredMessage) {
    this.characterController?.refreshIfOpen();
    this.magicController?.refreshCharacterSummary();
  }

  private applyWorldSnapshot(message: WorldSnapshotMessage) {
    this.scene?.applyWorldSnapshot(message.payload);
    this.shell?.setPlayer(this.scene?.playerSnapshot());
    this.magicController?.syncWithPlayer();
    this.targetController?.syncWithScene();
    this.playerController?.resetLastSentPosition();
    this.characterController?.refreshIfOpen();

    const playerName = message.payload.player?.name ?? "character";
    this.shell?.setStatus(
      `${playerName} entered ${message.payload.zoneId}: ${message.payload.monsters.length} monsters`
    );
  }

  private setConnectionStatus(status: ConnectionStatus) {
    switch (status) {
      case "connecting":
        this.shell?.setStatus("Connecting to world");
        return;
      case "online":
        this.shell?.setStatus("Entering world");
        return;
      case "offline":
        if (!this.destroyed && !this.enterWorldFailed) {
          this.shell?.setStatus("Disconnected", "error");
        }
        return;
      case "error":
        this.shell?.setStatus("WebSocket error", "error");
        return;
    }
  }
}
