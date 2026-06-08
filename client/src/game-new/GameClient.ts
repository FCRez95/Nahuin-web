import type { Ticker } from "pixi.js";
import type {
  AttackResultMessage,
  CharacterLevelUpMessage,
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
  SaveAndLeaveWorldFailedMessage,
  ServerMessage,
  SpellCreatedMessage,
  SpellCreationFailedMessage,
  SpellResultMessage,
  Vec2,
  WorldSnapshotMessage
} from "../shared/types";
import { CharacterController } from "./character/CharacterController";
import { fetchCharacterSummary } from "./character/characterSummaryApi";
import { BattleController } from "./combat/BattleController";
import { GameInput, type SceneTap } from "./input/GameInput";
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

type SaveAndLeaveResult = {
  saved: boolean;
  reason?: string;
};

type RookGuardMovementLessonState =
  | "not_started"
  | "go_to_target"
  | "return_to_crystal"
  | "completed";

const ROOKGUARD_ZONE_ID = "rookguard_zone1";
const ROOKGUARD_CRYSTAL_CELL: Vec2 = { x: 9, y: 5 };
const ROOKGUARD_MOVEMENT_TARGET_CELL: Vec2 = { x: 13, y: 7 };
const ROOKGUARD_CRYSTAL_INTERACTION_DISTANCE = 1.75;

export type GameClientOptions = {
  root: HTMLDivElement;
  characterId: string;
  accessToken: string;
  isFirstLogin: boolean;
  onFirstLoginSeen?: () => void | Promise<void>;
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
  private saveAndLeaveInFlight = false;
  private firstLoginWelcomeShown = false;
  private currentZoneId?: string;
  private rookGuardMovementLessonState: RookGuardMovementLessonState = "not_started";
  private pendingSaveAndLeave?: {
    resolve: (result: SaveAndLeaveResult) => void;
    timeoutId: number;
  };

  constructor(private readonly options: GameClientOptions) {}

  async start() {
    const shell = new GameShell({
      root: this.options.root,
      characterId: this.options.characterId,
      onBackToCharacters: () => this.saveAndBackToCharacters()
    });
    this.shell = shell;
    shell.mount();
    this.mobileGameMode = activateMobileGameMode(this.options.root);

    const input = new GameInput(this.options.root, {
      toGameViewportPoint: this.mobileGameMode.toGameViewportPoint,
      onSceneTap: (tap) => {
        this.handleSceneTap(tap);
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
    this.resolveSaveAndLeave({
      saved: false,
      reason: "Game closed before character was saved"
    });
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
    if (!this.shell?.isConversationOpen()) {
      this.playerController?.tick(deltaSeconds);
      this.updateRookGuardMovementLesson();
    }
    this.scene?.tick(deltaSeconds);
  }

  private handleServerMessage(message: ServerMessage) {
    switch (message.type) {
      case "world_snapshot":
        void this.applyWorldSnapshot(message as WorldSnapshotMessage);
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
        this.applyCharacterLevelUp(message as CharacterLevelUpMessage);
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
      case "save_and_leave_world_succeeded":
        this.resolveSaveAndLeave({ saved: true });
        return;
      case "save_and_leave_world_failed":
        this.resolveSaveAndLeave({
          saved: false,
          reason: (message as SaveAndLeaveWorldFailedMessage).payload.reason
        });
        return;
      default:
        return;
    }
  }

  private handleSceneTap(tap: SceneTap) {
    if (this.handleRookGuardCrystalTap(tap)) {
      return;
    }

    if (this.lootController?.handleSceneTap(tap)) {
      return;
    }

    this.targetController?.handleSceneTap(tap);
  }

  private async saveAndBackToCharacters() {
    if (this.saveAndLeaveInFlight) {
      return;
    }

    if (this.enterWorldFailed || !this.scene?.playerSnapshot()) {
      await this.options.onBackToCharacters();
      return;
    }

    if (!this.connection?.isOpen()) {
      this.shell?.setStatus("Could not save character: disconnected", "error");
      return;
    }

    this.saveAndLeaveInFlight = true;
    this.shell?.setStatus("Saving character");

    const resultPromise = this.waitForSaveAndLeave();
    if (!this.connection.sendSaveAndLeaveWorld()) {
      this.resolveSaveAndLeave({
        saved: false,
        reason: "Could not send save request"
      });
    }

    const result = await resultPromise;
    if (!result.saved) {
      this.saveAndLeaveInFlight = false;
      this.shell?.setStatus(
        `Could not save character: ${result.reason ?? "unknown error"}`,
        "error"
      );
      return;
    }

    await this.options.onBackToCharacters();
  }

  private waitForSaveAndLeave() {
    this.resolveSaveAndLeave({
      saved: false,
      reason: "Superseded by a newer save request"
    });

    return new Promise<SaveAndLeaveResult>((resolve) => {
      const timeoutId = window.setTimeout(() => {
        this.resolveSaveAndLeave({
          saved: false,
          reason: "save timed out"
        });
      }, 10000);

      this.pendingSaveAndLeave = {
        resolve,
        timeoutId
      };
    });
  }

  private resolveSaveAndLeave(result: SaveAndLeaveResult) {
    const pending = this.pendingSaveAndLeave;
    if (!pending) {
      return;
    }

    this.pendingSaveAndLeave = undefined;
    window.clearTimeout(pending.timeoutId);
    pending.resolve(result);
  }

  private applyCharacterRefreshRequired(_message: CharacterRefreshRequiredMessage) {
    this.characterController?.refreshIfOpen();
    this.magicController?.refreshCharacterSummary();
  }

  private applyCharacterLevelUp(message: CharacterLevelUpMessage) {
    this.progressionController?.applyCharacterLevelUp();
    const updatedPlayer = this.scene?.applyPlayerSnapshot(message.payload);
    if (updatedPlayer) {
      this.shell?.setPlayer(updatedPlayer);
      this.magicController?.syncWithPlayer();
    }
    void this.refreshPlayerHudFromCharacterSummary();
  }

  private async refreshPlayerHudFromCharacterSummary() {
    const player = this.scene?.playerSnapshot();
    if (!player) {
      return;
    }

    try {
      const summary = await fetchCharacterSummary(player.playerId);
      const updatedPlayer = this.scene?.applyPlayerSnapshot({
        ...player,
        name: summary.name,
        characterLevel: summary.characterLevel,
        currentHp: summary.currentHp,
        currentMana: summary.currentMana,
        equipment: summary.equipment,
        stats: {
          ...player.stats,
          maxHp: summary.maxHp,
          maxMana: summary.maxMana,
          skills: summary.skills
        }
      });
      if (updatedPlayer) {
        this.shell?.setPlayer(updatedPlayer);
        this.magicController?.syncWithPlayer();
      }
    } catch (error) {
      console.error("Failed to refresh player HUD after level up", error);
    }
  }

  private async applyWorldSnapshot(message: WorldSnapshotMessage) {
    this.currentZoneId = message.payload.zoneId;
    await this.scene?.applyWorldSnapshot(message.payload);
    this.shell?.setPlayer(this.scene?.playerSnapshot());
    this.magicController?.syncWithPlayer();
    this.targetController?.syncWithScene();
    this.playerController?.resetLastSentPosition();
    this.characterController?.refreshIfOpen();

    const playerName = message.payload.player?.name ?? "character";
    if (this.options.isFirstLogin && !this.firstLoginWelcomeShown) {
      this.showRookGuardIntroConversation(playerName, message.payload.zoneId);
      return;
    }

    this.shell?.setStatus(`${playerName} entered ${formatZoneName(message.payload.zoneId)}`);
  }

  private showRookGuardIntroConversation(playerName: string, zoneId: string) {
    this.firstLoginWelcomeShown = true;
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: "Welcome to the world of Nahuin."
        },
        {
          text: "You are inside the RookGuard Gateway Crystal."
        },
        {
          text: "There are many Gateway Crystals throughout the world, but this crystal has a unique purpose: it prepares new adventurers before they step beyond its walls."
        },
        {
          text: "The world outside is dangerous. It does not forgive hesitation, confusion, or an untested blade."
        },
        {
          text: "Only those who prove their readiness inside this crystal may enter the main world.",
          continueLabel: "Begin"
        },
        {
          text: "Then your first proof is motion. Touch the lower-left movement area of the screen and drag in the direction you want to walk."
        },
        {
          text: "Your path is still bound by the world around you. Some terrain cannot be crossed, and solid bodies can stop you: walls, water, other adventurers, and monsters."
        },
        {
          text: "I will mark a nearby tile in red. Walk to that tile, then return to me and click this crystal to report your success.",
          continueLabel: "Start challenge",
          taskStatus: {
            title: "Movement Lesson",
            description: "Walk to the red tile, return to the RookGuard Gateway Crystal, and click it."
          }
        }
      ],
      onComplete: () => {
        this.assignRookGuardMovementLesson(playerName, zoneId);
      }
    });
  }

  private assignRookGuardMovementLesson(playerName: string, zoneId: string) {
    if (zoneId !== ROOKGUARD_ZONE_ID) {
      this.shell?.setStatus(`${playerName} entered ${formatZoneName(zoneId)}`);
      return;
    }

    this.rookGuardMovementLessonState = "go_to_target";
    this.scene?.setTutorialTargetTile(ROOKGUARD_MOVEMENT_TARGET_CELL);
    this.shell?.setStatus("Movement lesson: walk to the red tile");
  }

  private updateRookGuardMovementLesson() {
    if (this.rookGuardMovementLessonState !== "go_to_target") {
      return;
    }

    if (this.currentZoneId !== ROOKGUARD_ZONE_ID) {
      return;
    }

    const player = this.scene?.playerSnapshot();
    if (!player) {
      return;
    }

    if (!isSameCell(cellFromWorld(player.position), ROOKGUARD_MOVEMENT_TARGET_CELL)) {
      return;
    }

    this.rookGuardMovementLessonState = "return_to_crystal";
    this.scene?.clearTutorialTargetTile();
    this.shell?.setStatus("Movement lesson: return to the crystal and click it");
  }

  private handleRookGuardCrystalTap(tap: SceneTap) {
    if (this.currentZoneId !== ROOKGUARD_ZONE_ID) {
      return false;
    }

    const worldPosition = this.scene?.screenToWorld(tap.x, tap.y);
    if (!worldPosition || !isSameCell(cellFromWorld(worldPosition), ROOKGUARD_CRYSTAL_CELL)) {
      return false;
    }

    const player = this.scene?.playerSnapshot();
    if (!player) {
      return true;
    }

    if (distanceToCell(player.position, ROOKGUARD_CRYSTAL_CELL) > ROOKGUARD_CRYSTAL_INTERACTION_DISTANCE) {
      this.shell?.setStatus("Move closer to the crystal before speaking with it");
      return true;
    }

    switch (this.rookGuardMovementLessonState) {
      case "go_to_target":
        this.showRookGuardMovementReminder();
        return true;
      case "return_to_crystal":
        this.showRookGuardMovementCompletion(player.name);
        return true;
      case "completed":
        this.showRookGuardMovementCompleted();
        return true;
      case "not_started":
      default:
        this.shell?.setStatus("The crystal is waiting for the current lesson to begin");
        return true;
    }
  }

  private showRookGuardMovementReminder() {
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: "The red mark still waits. Walk onto that tile first, then return to me.",
          continueLabel: "I understand",
          taskStatus: {
            title: "Movement Lesson",
            description: "Walk to the red tile, return to the RookGuard Gateway Crystal, and click it."
          }
        }
      ]
    });
  }

  private showRookGuardMovementCompletion(playerName: string) {
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: "You reached the marked tile and returned. Good. You have proven that you can move with intention.",
          continueLabel: "Continue",
          taskStatus: {
            title: "Movement Lesson Complete",
            description: "You walked to the marked tile and returned to the crystal.",
            tone: "complete"
          }
        }
      ],
      onComplete: async () => {
        this.rookGuardMovementLessonState = "completed";
        this.scene?.clearTutorialTargetTile();
        this.shell?.setStatus(`${playerName} completed the movement lesson`);
        await Promise.resolve(this.options.onFirstLoginSeen?.()).catch((error: unknown) => {
          console.error("Failed to mark first login as seen", error);
        });
      }
    });
  }

  private showRookGuardMovementCompleted() {
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: "Your first movement lesson is complete. Stand ready for the next instruction.",
          continueLabel: "Continue",
          taskStatus: {
            title: "Movement Lesson Complete",
            description: "You walked to the marked tile and returned to the crystal.",
            tone: "complete"
          }
        }
      ]
    });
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
        if (this.saveAndLeaveInFlight) {
          this.resolveSaveAndLeave({
            saved: false,
            reason: "disconnected while saving"
          });
          return;
        }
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

function formatZoneName(zoneId: string) {
  switch (zoneId) {
    case ROOKGUARD_ZONE_ID:
      return "RookGuard Gateway Crystal";
    default:
      return zoneId;
  }
}

function cellFromWorld(position: Vec2): Vec2 {
  return {
    x: Math.floor(position.x + 0.5),
    y: Math.floor(position.y + 0.5)
  };
}

function isSameCell(a: Vec2, b: Vec2) {
  return a.x === b.x && a.y === b.y;
}

function distanceToCell(position: Vec2, cell: Vec2) {
  return Math.hypot(position.x - cell.x, position.y - cell.y);
}
