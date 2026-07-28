import type { Ticker } from "pixi.js";
import type {
  AttackResultMessage,
  CharacterLevelUpMessage,
  CharacterRefreshRequiredMessage,
  EnterWorldFailedMessage,
  ItemActionFailedMessage,
  ItemActionSucceededMessage,
  LootContainerMessage,
  LootContainerRemovedMessage,
  MagicSpecializationPointSpendFailedMessage,
  MerchantTradeFailedMessage,
  MerchantTradeSucceededMessage,
  MonsterAttackResultMessage,
  MonsterStateMessage,
  NPCActionFailedMessage,
  NPCActionSucceededMessage,
  NPCInteractionFailedMessage,
  NPCInteractionStartedMessage,
  PlayerCorrectionMessage,
  PlayerItemEffectAppliedMessage,
  PlayerJoinedMessage,
  PlayerLeftMessage,
  PlayerMovedMessage,
  QuestAcceptedMessage,
  QuestAcceptFailedMessage,
  QuestCompletedMessage,
  QuestCompleteFailedMessage,
  SaveAndLeaveWorldFailedMessage,
  ServerMessage,
  SkillLevelUpMessage,
  SpellCreatedMessage,
  SpellCreationFailedMessage,
  SpellResultMessage,
  WorldSnapshotMessage
} from "../shared/types";
import { CharacterController } from "./character/CharacterController";
import type { CharacterSummaryLoader } from "./character/characterSummaryApi";
import { BattleController } from "./combat/BattleController";
import { GameInput, type SceneTap } from "./input/GameInput";
import { LootController } from "./loot/LootController";
import { validateLootSnapshot } from "./loot/lootSnapshot";
import { MagicController } from "./magic/MagicController";
import { MerchantController } from "./merchants/MerchantController";
import {
  activateMobileGameMode,
  type MobileGameModeController
} from "./mobile/MobileGameMode";
import type { TerminalSessionPresentation } from "./GameClientPageSession";
import {
  GameConnection,
  type ConnectionStatus,
  type ConnectionTermination
} from "./network/GameConnection";
import { NPCController } from "./npcs/NPCController";
import { NPCActionController } from "./npcs/NPCActionController";
import { PlayerController } from "./player/PlayerController";
import { ProgressionController } from "./progression/ProgressionController";
import { mergePlayerProgression } from "./progression/playerProgression";
import { mergeLearnedSkill, mergeSkillLevel } from "./progression/skillProgression";
import { QuestController } from "./quests/QuestController";
import { GameScene } from "./scene/GameScene";
import { TargetController } from "./targeting/TargetController";
import { RookGuardStageOneController } from "./tutorials/RookGuardStageOneController";
import {
  hasRookGuardFirstQuest,
  RookGuardStageTwoController
} from "./tutorials/RookGuardStageTwoController";
import { GameShell } from "./ui/GameShell";

type SaveAndLeaveResult = {
  saved: boolean;
  reason?: string;
};

export type GameClientOptions = {
  root: HTMLDivElement;
  characterId: string;
  accessToken: string;
  loadCharacterSummary: CharacterSummaryLoader;
  isFirstLogin: boolean;
  onFirstLoginSeen?: () => void | Promise<void>;
  onBackToCharacters: () => void | Promise<void>;
  onTerminal: (presentation: TerminalSessionPresentation) => void;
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
  private merchantController?: MerchantController;
  private questController?: QuestController;
  private npcController?: NPCController;
  private npcActionController?: NPCActionController;
  private rookGuardStageOneController?: RookGuardStageOneController;
  private rookGuardStageTwoController?: RookGuardStageTwoController;
  private mobileGameMode?: MobileGameModeController;
  private removeTickerHandler?: () => void;
  private enterWorldFailed = false;
  private terminalReported = false;
  private saveAndLeaveInFlight = false;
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
      onSceneTap: (tap) => this.handleSceneTap(tap)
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
      this.playerController = new PlayerController({ scene, input, connection });
      this.targetController = new TargetController({ scene, connection, shell });
      this.battleController = new BattleController({
        scene,
        shell,
        targetController: this.targetController
      });
      this.progressionController = new ProgressionController({ scene, shell });
      this.lootController = new LootController({ scene, connection, shell });
      this.characterController = new CharacterController({
        shell,
        connection,
        getPlayer: () => this.scene?.playerSnapshot(),
        loadCharacterSummary: this.options.loadCharacterSummary
      });
      this.magicController = new MagicController({
        shell,
        connection,
        scene,
        getPlayer: () => this.scene?.playerSnapshot(),
        getSelectedTargetId: () => this.targetController?.selectedTarget(),
        loadCharacterSummary: this.options.loadCharacterSummary
      });
      this.questController = new QuestController({
        connection,
        onLateAuthoritativeChange: () => this.npcController?.recoverAfterLateQuestChange()
      });
      this.npcActionController = new NPCActionController({ scene, connection, shell });
      this.merchantController = new MerchantController({ shell, connection });
      this.npcController = new NPCController({
        scene,
        connection,
        shell,
        quests: this.questController,
        actions: this.npcActionController,
        merchants: this.merchantController
      });
      this.rookGuardStageOneController = new RookGuardStageOneController({
        scene,
        connection,
        shell,
        targetController: this.targetController,
        isFirstLogin: this.options.isFirstLogin,
        onFirstLoginSeen: this.options.onFirstLoginSeen
      });
      this.rookGuardStageTwoController = new RookGuardStageTwoController({
        scene,
        npcs: this.npcController
      });

      shell.bindLootActions({
        onPickAll: () => this.lootController?.pickAll(),
        onPickSelected: () => this.lootController?.pickSelected(),
        onSelectItem: (itemInstanceId) => this.lootController?.selectItem(itemInstanceId),
        onClose: () => this.lootController?.closeLoot()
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

    this.rookGuardStageTwoController?.destroy();
    this.rookGuardStageTwoController = undefined;
    this.rookGuardStageOneController?.destroy();
    this.rookGuardStageOneController = undefined;
    this.npcController?.destroy();
    this.npcController = undefined;
    this.merchantController?.destroy();
    this.merchantController = undefined;
    this.npcActionController?.destroy();
    this.npcActionController = undefined;
    this.questController?.destroy();
    this.questController = undefined;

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
      onStatus: (status) => this.setConnectionStatus(status),
      onMessage: (message) => this.handleServerMessage(message),
      onTermination: (termination) => this.handleConnectionTermination(termination)
    });
  }

  private startTicker(scene: GameScene) {
    this.removeTickerHandler = scene.onTick((ticker) => this.tick(ticker));
  }

  private tick(ticker: Ticker) {
    const deltaSeconds = ticker.deltaMS / 1000;
    if (!this.shell?.isBlockingInteractionOpen()) {
      this.playerController?.tick(deltaSeconds);
      this.rookGuardStageOneController?.tick();
    }
    this.scene?.tick(deltaSeconds);
  }

  private handleServerMessage(message: ServerMessage) {
    switch (message.type) {
      case "world_snapshot":
        return this.applyWorldSnapshot(message as WorldSnapshotMessage);
      case "quest_accepted":
        this.applyQuestAccepted(message as QuestAcceptedMessage);
        return;
      case "quest_accept_failed":
        this.questController?.applyFailed(message as QuestAcceptFailedMessage);
        return;
      case "quest_completed":
        this.applyQuestCompleted(message as QuestCompletedMessage);
        return;
      case "quest_complete_failed":
        this.questController?.applyCompleteFailed(message as QuestCompleteFailedMessage);
        return;
      case "npc_interaction_started":
        this.npcController?.applyStarted(message as NPCInteractionStartedMessage);
        return;
      case "npc_interaction_failed":
        this.npcController?.applyFailed(message as NPCInteractionFailedMessage);
        return;
      case "npc_action_succeeded":
        this.npcActionController?.applySucceeded(message as NPCActionSucceededMessage);
        return;
      case "npc_action_failed":
        this.npcActionController?.applyFailed(message as NPCActionFailedMessage);
        return;
      case "merchant_trade_succeeded":
        this.merchantController?.applySucceeded(message as MerchantTradeSucceededMessage);
        return;
      case "merchant_trade_failed":
        this.merchantController?.applyFailed(message as MerchantTradeFailedMessage);
        return;
      case "item_action_succeeded":
        this.applyItemActionSucceeded(message as ItemActionSucceededMessage);
        return;
      case "item_action_failed":
        this.characterController?.applyItemActionFailed(message as ItemActionFailedMessage);
        return;
      case "player_item_effect_applied":
        this.applyPlayerItemEffect(message as PlayerItemEffectAppliedMessage);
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
        this.applySkillLevelUp(message as SkillLevelUpMessage);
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
        this.reportTerminal(
          (message as EnterWorldFailedMessage).payload.code === "persistence_pending"
            ? { kind: "persistence_pending" }
            : { kind: "entry_failed" }
        );
        return;
      case "rookguard_stage_transition_failed":
        this.rookGuardStageOneController?.applyStageTransitionFailed(
          String(
            (message.payload as { reason?: string } | undefined)?.reason ??
              "Could not enter the next RookGuard stage"
          )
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
    if (this.rookGuardStageOneController?.handleSceneTap(tap)) return;
    if (this.npcController?.handleSceneTap(tap)) return;
    if (this.targetController?.trySelectTargetAt(tap)) return;
    if (this.lootController?.handleSceneTap(tap)) return;
    this.targetController?.handleUnclaimedSceneTap();
  }

  private async saveAndBackToCharacters() {
    if (this.saveAndLeaveInFlight) return;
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
      this.resolveSaveAndLeave({ saved: false, reason: "Could not send save request" });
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
        this.resolveSaveAndLeave({ saved: false, reason: "save timed out" });
      }, 10000);
      this.pendingSaveAndLeave = { resolve, timeoutId };
    });
  }

  private resolveSaveAndLeave(result: SaveAndLeaveResult) {
    const pending = this.pendingSaveAndLeave;
    if (!pending) return;
    this.pendingSaveAndLeave = undefined;
    window.clearTimeout(pending.timeoutId);
    pending.resolve(result);
  }

  private applyCharacterRefreshRequired(_message: CharacterRefreshRequiredMessage) {
    this.characterController?.refreshIfOpen();
    this.magicController?.refreshCharacterSummary();
  }

  private applyItemActionSucceeded(message: ItemActionSucceededMessage) {
    const updatedPlayer = this.scene?.applyPlayerSnapshot(message.payload.player);
    if (updatedPlayer) {
      this.shell?.setPlayer(updatedPlayer);
      this.magicController?.syncWithPlayer();
      if (message.payload.action === "use" && (message.payload.healthRestored ?? 0) > 0) {
        this.scene?.showFloatingText(
          updatedPlayer.position,
          `+${message.payload.healthRestored}`,
          ITEM_HEALING_COLOR
        );
      }
    }
    this.characterController?.applyItemActionSucceeded(message);
  }

  private applyPlayerItemEffect(message: PlayerItemEffectAppliedMessage) {
    const updatedPlayer = this.scene?.updateRemotePlayerVitals(
      message.payload.playerId,
      message.payload.currentHp,
      message.payload.maxHp
    );
    if (!updatedPlayer) {
      return;
    }
    this.scene?.showFloatingText(
      updatedPlayer.position,
      `+${message.payload.healthRestored}`,
      ITEM_HEALING_COLOR
    );
  }

  private applyCharacterLevelUp(message: CharacterLevelUpMessage) {
    if (!message.payload) return;
    this.applyProgression({
      characterLevel: message.payload.characterLevel,
      maxHp: message.payload.stats.maxHp,
      maxMana: message.payload.stats.maxMana
    });
  }

  private applyQuestCompleted(message: QuestCompletedMessage) {
    const disposition = this.questController?.applyCompleted(message);
    this.applyProgression(message.payload.progression);
    this.applyLearnedSkill(message.payload.learnedSkill);
    if (disposition === "duplicate_or_unknown") return;
    if (message.payload.newlyCompleted) {
      const learned = message.payload.learnedSkill;
      this.shell?.setStatus(
        learned?.newlyLearned
          ? `Lesson complete: learned ${formatSkillId(learned.skillId)} and received ${message.payload.rewardExperience} experience`
          : `Quest complete: received ${message.payload.rewardExperience} experience`
      );
    }
  }

  private applyQuestAccepted(message: QuestAcceptedMessage) {
    const disposition = this.questController?.applyAccepted(message);
    if (
      disposition === "duplicate_or_unknown" ||
      !message.payload.newlyAccepted ||
      message.payload.grantedItems.length === 0
    ) {
      return;
    }
    const names = message.payload.grantedItems.map((item) => item.definition.name).join(", ");
    this.shell?.setStatus(`Lesson accepted. Received: ${names}`);
  }

  private applyProgression(incoming: QuestCompletedMessage["payload"]["progression"]) {
    const current = this.scene?.playerSnapshot();
    if (!current) return;
    const result = mergePlayerProgression(current, incoming);
    if (!result.applied) return;
    const updatedPlayer = this.scene?.applyPlayerSnapshot(result.player);
    if (!updatedPlayer) return;
    this.shell?.setPlayer(updatedPlayer);
    this.magicController?.syncWithPlayer();
    if (result.leveledUp) {
      this.progressionController?.applyCharacterLevelUp();
    }
  }

  private applyLearnedSkill(learned: QuestCompletedMessage["payload"]["learnedSkill"]) {
    const current = this.scene?.playerSnapshot();
    if (!current) return;
    this.applySkillSnapshot(mergeLearnedSkill(current, learned));
  }

  private applySkillLevelUp(message: SkillLevelUpMessage) {
    const current = this.scene?.playerSnapshot();
    if (!current) return;
    this.applySkillSnapshot(
      mergeSkillLevel(current, message.payload.skillId, message.payload.level)
    );
  }

  private applySkillSnapshot(player: ReturnType<typeof mergeSkillLevel>) {
    const current = this.scene?.playerSnapshot();
    if (!current || player === current) return;
    const updatedPlayer = this.scene?.applyPlayerSnapshot(player);
    if (!updatedPlayer) return;
    this.shell?.setPlayer(updatedPlayer);
    this.magicController?.syncWithPlayer();
  }

  private async applyWorldSnapshot(message: WorldSnapshotMessage) {
    validateLootSnapshot(message.payload.lootContainers);
    await this.scene?.applyWorldSnapshot(message.payload);
    if (this.destroyed) {
      return;
    }

    this.lootController?.applySnapshot(message.payload.lootContainers);
    this.shell?.setPlayer(this.scene?.playerSnapshot());
    this.magicController?.syncWithPlayer();
    this.targetController?.syncWithScene();
    this.playerController?.resetLastSentPosition();
    this.characterController?.refreshIfOpen();

    const playerName = message.payload.player?.name ?? "character";
    const stageOneApplication =
      this.rookGuardStageOneController?.applyWorldSnapshot(
        message.payload.zoneId,
        playerName
      ) ?? Promise.resolve(false);
    const hasFirstQuest = hasRookGuardFirstQuest(message.payload.quests);
    this.rookGuardStageTwoController?.applyWorldSnapshot(message.payload.zoneId, hasFirstQuest);
    void this.finishWorldSnapshotPresentation(message, playerName, stageOneApplication);
  }

  private async finishWorldSnapshotPresentation(
    message: WorldSnapshotMessage,
    playerName: string,
    stageOneApplication: Promise<boolean>
  ) {
    try {
      const stageOneConversationShown = await stageOneApplication;
      if (!this.destroyed && !stageOneConversationShown) {
        this.shell?.setStatus(`${playerName} entered ${formatZoneName(message.payload.zoneId)}`);
      }
    } catch (error) {
      if (!this.destroyed) {
        this.shell?.setStatus(
          error instanceof Error ? error.message : String(error),
          "error"
        );
      }
    }
  }

  private setConnectionStatus(status: Extract<ConnectionStatus, "connecting" | "online">) {
    switch (status) {
      case "connecting":
        this.shell?.setStatus("Connecting to world");
        return;
      case "online":
        this.shell?.setStatus("Entering world");
        return;
    }
  }

  private handleConnectionTermination(termination: ConnectionTermination) {
    if (this.saveAndLeaveInFlight) {
      this.resolveSaveAndLeave({
        saved: false,
        reason: "disconnected while saving"
      });
    }
    console.error("Game connection terminated", termination);
    this.reportTerminal({ kind: "disconnected" });
  }

  private reportTerminal(presentation: TerminalSessionPresentation) {
    if (this.destroyed || this.terminalReported) {
      return;
    }
    this.terminalReported = true;
    this.options.onTerminal(presentation);
  }
}

const ITEM_HEALING_COLOR = 0x22c55e;

function formatZoneName(zoneId: string) {
  switch (zoneId) {
    case "rookguard_zone1":
      return "RookGuard Gateway Crystal";
    case "rookguard_zone2":
      return "RookGuard Gateway Crystal - Stage 2";
    case "zone_1":
      return "Zone 1";
    default:
      return zoneId;
  }
}

function formatSkillId(skillId: string) {
  return skillId
    .split("_")
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join(" ");
}
