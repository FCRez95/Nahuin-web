import type { Ticker } from "pixi.js";
import type {
  AttackResultMessage,
  CharacterLevelUpMessage,
  CharacterRefreshRequiredMessage,
  EnterWorldFailedMessage,
  EntityVisibilityExitMessage,
  HealingAppliedMessage,
  ItemActionFailedMessage,
  ItemActionSucceededMessage,
  LootContainerMessage,
  LootContainerRemovedMessage,
  MagicSpecializationPointSpendFailedMessage,
  MerchantTradeFailedMessage,
  MerchantTradeSucceededMessage,
  MonsterAttackResultMessage,
  MonsterRemovedMessage,
  MonsterStateMessage,
  NPCActionFailedMessage,
  NPCActionSucceededMessage,
  NPCInteractionFailedMessage,
  NPCInteractionStartedMessage,
  PlayerCorrectionMessage,
  PlayerJoinedMessage,
  PlayerLeftMessage,
  PublicPlayerStateMessage,
  QuestAcceptedMessage,
  QuestAcceptFailedMessage,
  QuestCompletedMessage,
  QuestCompleteFailedMessage,
  SaveAndLeaveWorldFailedMessage,
  SelfPlayerStateMessage,
  ServerMessage,
  SpellCastSucceededMessage,
  SpellCreatedMessage,
  SpellCreationFailedMessage,
  SpellResultMessage,
  WorldSnapshotMessage
} from "../shared/types";
import { formatQuestCompletedStatus } from "./quests/questCompletionFormatting";
import { CharacterController } from "./character/CharacterController";
import type { CharacterSummaryLoader } from "./character/characterSummaryApi";
import { BattleController } from "./combat/BattleController";
import { HealingPresentationController } from "./effects/HealingPresentationController";
import { GameInput, type SceneTap } from "./input/GameInput";
import { LootController } from "./loot/LootController";
import {
  HttpWorldBundleRepository,
  type WorldBundleRepository
} from "./map/WorldBundleRepository";
import { MagicController } from "./magic/MagicController";
import { MerchantController } from "./merchants/MerchantController";
import {
  activateMobileGameMode,
  type MobileGameModeController
} from "./mobile/MobileGameMode";
import type { TerminalSessionPresentation } from "./GameClientPageSession";
import { entryFailurePresentation } from "./entryFailure";
import {
  GameConnection,
  type AccessTokenSubscription,
  type ConnectionStatus,
  type ConnectionTermination
} from "./network/GameConnection";
import { NPCController } from "./npcs/NPCController";
import { NPCActionController } from "./npcs/NPCActionController";
import { PlayerController } from "./player/PlayerController";
import { ProgressionController } from "./progression/ProgressionController";
import { QuestController } from "./quests/QuestController";
import { GameScene } from "./scene/GameScene";
import {
  validateLootRemoval,
  validateLootState,
  validateEntityVisibilityExit,
  validateMonsterRemoval,
  validateMonsterStates,
  validatePlayerCorrection,
  validatePlayerRemoval,
  validatePublicPlayerState,
  validateSelfPlayerState,
  validateWorldSnapshot,
  type ActiveWorldContext
} from "./replication/authoritativeMessageValidation";
import { EntityRevisionLedger } from "./replication/EntityRevisionLedger";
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
  subscribeToAccessToken?: AccessTokenSubscription;
  loadCharacterSummary: CharacterSummaryLoader;
  isFirstLogin: boolean;
  onFirstLoginSeen?: () => void | Promise<void>;
  onBackToCharacters: () => void | Promise<void>;
  onTerminal: (presentation: TerminalSessionPresentation) => void;
  worldBundleRepository?: WorldBundleRepository;
};

export class GameClient {
  private readonly entityRevisions = new EntityRevisionLedger();
  private destroyed = false;
  private shell?: GameShell;
  private input?: GameInput;
  private scene?: GameScene;
  private connection?: GameConnection;
  private playerController?: PlayerController;
  private targetController?: TargetController;
  private battleController?: BattleController;
  private healingPresentationController?: HealingPresentationController;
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
  private readonly worldBundleRepository: WorldBundleRepository;

  constructor(private readonly options: GameClientOptions) {
    this.worldBundleRepository =
      options.worldBundleRepository ?? new HttpWorldBundleRepository();
  }

  async start() {
    const shell = new GameShell({
      root: this.options.root,
      characterId: this.options.characterId,
      onBackToCharacters: () => this.saveAndBackToCharacters()
    });
    this.shell = shell;
    shell.mount();
    const stage = shell.stageElement();
    this.mobileGameMode = activateMobileGameMode(this.options.root, stage);

    const input = new GameInput(this.options.root, stage, {
      toGamePointerCoordinates:
        this.mobileGameMode.toGamePointerCoordinates,
      onSceneTap: (tap) => this.handleSceneTap(tap)
    });
    this.input = input;

    const scene = new GameScene();
    this.scene = scene;

    try {
      shell.setStatus("Loading world");
      const [worldBundle] = await Promise.all([
        this.worldBundleRepository.load(),
        scene.load(shell.stageElement())
      ]);
      if (this.destroyed) {
        scene.destroy();
        return;
      }
      scene.installWorldBundle(worldBundle);

      const connection = this.createConnection(worldBundle.worldRevision);
      this.connection = connection;
      this.playerController = new PlayerController({ scene, input, connection });
      this.targetController = new TargetController({ scene, connection, shell });
      this.battleController = new BattleController({
        scene
      });
      this.healingPresentationController = new HealingPresentationController(scene);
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
      this.npcActionController = new NPCActionController({ scene, connection });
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
    this.entityRevisions.clear();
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
    this.healingPresentationController = undefined;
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

  private createConnection(worldRevision: string) {
    return new GameConnection({
      characterId: this.options.characterId,
      accessToken: this.options.accessToken,
      subscribeToAccessToken: this.options.subscribeToAccessToken,
      worldRevision,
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
      case "healing_applied":
        this.healingPresentationController?.apply(message as HealingAppliedMessage);
        return;
      case "self_player_state":
        this.applySelfPlayerState(message as SelfPlayerStateMessage);
        return;
      case "monster_state":
        this.applyMonsterState(message as MonsterStateMessage);
        return;
      case "monster_removed":
        this.applyMonsterRemoved(message as MonsterRemovedMessage);
        this.targetController?.syncWithScene();
        return;
      case "player_joined":
        this.applyPublicPlayerState((message as PlayerJoinedMessage).payload);
        return;
      case "player_state":
        this.applyPublicPlayerState((message as PublicPlayerStateMessage).payload);
        return;
      case "player_left":
        this.applyPlayerLeft(message as PlayerLeftMessage);
        return;
      case "entity_visibility_exit":
        this.applyEntityVisibilityExit(
          message as EntityVisibilityExitMessage
        );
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
      case "spell_cast_succeeded":
        this.magicController?.applySpellCastSucceeded(message as SpellCastSucceededMessage);
        return;
      case "spell_result":
        this.battleController?.applySpellResult(message as SpellResultMessage);
        return;
      case "player_position_correction":
        this.applyPlayerCorrection(message as PlayerCorrectionMessage);
        return;
      case "loot_container_spawned":
      case "loot_container_updated":
        this.applyLootContainer(message as LootContainerMessage);
        return;
      case "loot_container_removed":
        this.applyLootRemoval(message as LootContainerRemovedMessage);
        return;
      case "character_level_up":
        this.applyCharacterLevelUp(message as CharacterLevelUpMessage);
        return;
      case "skill_level_up":
        this.progressionController?.applySkillLevelUp();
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
          entryFailurePresentation(message as EnterWorldFailedMessage)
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
    this.characterController?.applyItemActionSucceeded(message);
  }

  private activeWorldContext(): ActiveWorldContext {
    const player = this.scene?.authoritativePlayerState();
    if (!player) {
      throw new Error("Authoritative message arrived before the world baseline");
    }
    return { playerId: player.playerId, zoneId: player.zoneId };
  }

  private applySelfPlayerState(message: SelfPlayerStateMessage) {
    const state = validateSelfPlayerState(message.payload, this.activeWorldContext());
    if (
      !this.entityRevisions.acceptUpsert(
        "self-player",
        state.playerId,
        state.revision
      )
    ) {
      return;
    }
    const player = this.scene?.applySelfPlayerState(state);
    this.shell?.setPlayer(player);
    this.magicController?.syncWithPlayer();
  }

  private applyPublicPlayerState(payload: unknown) {
    const state = validatePublicPlayerState(payload, this.activeWorldContext());
    if (
      !this.entityRevisions.acceptUpsert(
        "public-player",
        state.playerId,
        state.revision
      )
    ) {
      return;
    }
    this.scene?.applyPublicPlayerState(state);
  }

  private applyPlayerLeft(message: PlayerLeftMessage) {
    const removal = validatePlayerRemoval(message.payload, this.activeWorldContext());
    if (
      !this.entityRevisions.acceptRemoval(
        "public-player",
        removal.playerId,
        removal.revision
      )
    ) {
      return;
    }
    this.scene?.applyPlayerLeft({ type: "player_left", payload: removal });
  }

  private applyEntityVisibilityExit(message: EntityVisibilityExitMessage) {
    const exit = validateEntityVisibilityExit(
      message.payload,
      this.activeWorldContext()
    );
    switch (exit.entityKind) {
      case "player":
        this.entityRevisions.forget("public-player", exit.entityId);
        this.scene?.removePublicPlayer(exit.entityId);
        return;
      case "monster":
        this.entityRevisions.forget("monster", exit.entityId);
        this.scene?.removeAuthoritativeMonster(exit.entityId, exit.zoneId);
        this.targetController?.handleMonsterVisibilityExit(exit.entityId);
        return;
      case "loot":
        this.entityRevisions.forget("loot", exit.entityId);
        this.lootController?.removeContainerById(exit.entityId);
        return;
    }
  }

  private applyMonsterState(message: MonsterStateMessage) {
    const states = validateMonsterStates(message.payload, this.activeWorldContext());
    const accepted = states.filter((state) =>
      this.entityRevisions.acceptUpsert(
        "monster",
        state.monsterId,
        state.revision
      )
    );
    if (accepted.length === 0) {
      return;
    }
    this.scene?.applyMonsterUpserts(accepted);
    this.targetController?.syncWithScene();
  }

  private applyMonsterRemoved(message: MonsterRemovedMessage) {
    const removal = validateMonsterRemoval(message.payload, this.activeWorldContext());
    if (
      !this.entityRevisions.acceptRemoval(
        "monster",
        removal.monsterId,
        removal.revision
      )
    ) {
      return;
    }
    this.scene?.removeAuthoritativeMonster(removal.monsterId, removal.zoneId);
    this.targetController?.handleMonsterRemoved(removal.monsterId);
  }

  private applyPlayerCorrection(message: PlayerCorrectionMessage) {
    const correction = validatePlayerCorrection(
      message.payload,
      this.activeWorldContext()
    );
    this.playerController?.applyCorrection({
      type: "player_position_correction",
      payload: correction
    });
  }

  private applyLootContainer(message: LootContainerMessage) {
    const payload = validateLootState(message.payload, this.activeWorldContext());
    if (
      !this.entityRevisions.acceptUpsert(
        "loot",
        payload.containerId,
        payload.revision
      )
    ) {
      return;
    }
    this.lootController?.applyContainer({ ...message, payload });
  }

  private applyLootRemoval(message: LootContainerRemovedMessage) {
    const payload = validateLootRemoval(message.payload, this.activeWorldContext());
    if (
      !this.entityRevisions.acceptRemoval(
        "loot",
        payload.containerId,
        payload.revision
      )
    ) {
      return;
    }
    this.lootController?.removeContainer({ ...message, payload });
  }

  private applyCharacterLevelUp(_message: CharacterLevelUpMessage) {
    this.progressionController?.applyCharacterLevelUp();
  }

  private applyQuestCompleted(message: QuestCompletedMessage) {
    const disposition = this.questController?.applyCompleted(message);
    if (disposition === "duplicate_or_unknown") return;
    if (message.payload.newlyCompleted) {
      this.shell?.setStatus(formatQuestCompletedStatus(message.payload));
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

  private async applyWorldSnapshot(message: WorldSnapshotMessage) {
    const snapshot = validateWorldSnapshot(message.payload);
    const revisionBaseline = this.entityRevisions.prepareSnapshot(snapshot);
    await this.scene?.applyWorldSnapshot(snapshot);
    if (this.destroyed) {
      return;
    }

    this.lootController?.applySnapshot(snapshot.lootContainers);
    this.entityRevisions.replaceSnapshot(revisionBaseline);
    this.shell?.setPlayer(this.scene?.playerSnapshot());
    this.magicController?.syncWithPlayer();
    this.targetController?.syncWithScene();
    this.playerController?.resetLastSentPosition();
    this.characterController?.refreshIfOpen();

    const playerName = snapshot.player.name;
    const stageOneApplication =
      this.rookGuardStageOneController?.applyWorldSnapshot(
        snapshot.zoneId,
        playerName
      ) ?? Promise.resolve(false);
    const hasFirstQuest = hasRookGuardFirstQuest(snapshot.quests);
    this.rookGuardStageTwoController?.applyWorldSnapshot(snapshot.zoneId, hasFirstQuest);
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
    if (termination.kind === "session_ended") {
      this.reportTerminal({ kind: "session_ended" });
      return;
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
