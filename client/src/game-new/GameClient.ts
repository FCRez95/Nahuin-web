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
	QuestAcceptedMessage,
	QuestAcceptFailedMessage,
	QuestJournalSummary,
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

type RookGuardStageOneLessonState =
  | "not_started"
  | "movement_go_to_target"
  | "movement_return_to_crystal"
  | "targeting_select_dummy"
  | "targeting_clear_dummy"
  | "targeting_return_to_crystal"
  | "ready_for_stage_two"
  | "transitioning_to_stage_two";

const ROOKGUARD_ZONE_ID = "rookguard_zone1";
const ROOKGUARD_STAGE_TWO_ZONE_ID = "rookguard_zone2";
const ROOKGUARD_CRYSTAL_CELL: Vec2 = { x: 9, y: 5 };
const ROOKGUARD_STAGE_TWO_CRYSTAL_CELL: Vec2 = { x: 9, y: 6 };
const ROOKGUARD_FIRST_QUEST_ID = "rookguard_first_steps_beyond_stone";
const ROOKGUARD_MOVEMENT_TARGET_CELL: Vec2 = { x: 13, y: 7 };
const ROOKGUARD_CRYSTAL_DUMMY_ID = "rookguard_crystal_dummy";
const ROOKGUARD_CRYSTAL_DUMMY_CELL: Vec2 = { x: 12, y: 4 };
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
  private pendingRookGuardFirstLoginSeen = false;
  private currentZoneId?: string;
  private rookGuardLessonState: RookGuardStageOneLessonState = "not_started";
	private quests: QuestJournalSummary = { activeQuests: [], questHistory: [] };
	private rookGuardStageTwoIntroShownThisSession = false;
	private rookGuardStageTwoOfferOpen = false;
	private questRequestSequence = 0;
	private pendingQuestAcceptance?: { requestId: string; resolve: (accepted: boolean) => void; timeoutId: number };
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
		if (this.pendingQuestAcceptance) { window.clearTimeout(this.pendingQuestAcceptance.timeoutId); this.pendingQuestAcceptance.resolve(false); this.pendingQuestAcceptance=undefined; }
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
      this.updateRookGuardTargetingLesson();
    }
    this.scene?.tick(deltaSeconds);
  }

  private handleServerMessage(message: ServerMessage) {
    switch (message.type) {
      case "world_snapshot":
        void this.applyWorldSnapshot(message as WorldSnapshotMessage);
        return;
		case "quest_accepted": this.applyQuestAccepted(message as QuestAcceptedMessage); return;
		case "quest_accept_failed": this.applyQuestAcceptFailed(message as QuestAcceptFailedMessage); return;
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
      case "rookguard_stage_transition_failed":
        this.pendingRookGuardFirstLoginSeen = false;
        this.showRookGuardStageTwoTransitionFailed(
          String((message.payload as { reason?: string } | undefined)?.reason ?? "Could not enter the next RookGuard stage")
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
		this.quests = message.payload.quests;
		const showStageTwoIntro = message.payload.zoneId === ROOKGUARD_STAGE_TWO_ZONE_ID && !this.findFirstQuest() && !this.rookGuardStageTwoIntroShownThisSession;
		if (showStageTwoIntro) this.rookGuardStageTwoIntroShownThisSession = true;
    this.currentZoneId = message.payload.zoneId;
    await this.scene?.applyWorldSnapshot(message.payload);
    this.shell?.setPlayer(this.scene?.playerSnapshot());
    this.magicController?.syncWithPlayer();
    this.targetController?.syncWithScene();
    this.playerController?.resetLastSentPosition();
    this.characterController?.refreshIfOpen();
		if (showStageTwoIntro && this.currentZoneId === ROOKGUARD_STAGE_TWO_ZONE_ID && !this.findFirstQuest()) this.showStageTwoQuestConversation();

    const playerName = message.payload.player?.name ?? "character";
    if (message.payload.zoneId !== ROOKGUARD_ZONE_ID) {
      this.rookGuardLessonState = "not_started";
    }

    if (message.payload.zoneId === ROOKGUARD_STAGE_TWO_ZONE_ID) {
      await this.markRookGuardFirstLoginSeen();
    }

    if (
      this.options.isFirstLogin &&
      !this.firstLoginWelcomeShown &&
      message.payload.zoneId === ROOKGUARD_ZONE_ID
    ) {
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

    this.rookGuardLessonState = "movement_go_to_target";
    this.scene?.setTutorialTargetTile(ROOKGUARD_MOVEMENT_TARGET_CELL);
    this.shell?.setStatus("Movement lesson: walk to the red tile");
  }

  private updateRookGuardMovementLesson() {
    if (this.rookGuardLessonState !== "movement_go_to_target") {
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

    this.rookGuardLessonState = "movement_return_to_crystal";
    this.scene?.clearTutorialTargetTile();
    this.shell?.setStatus("Movement lesson: return to the crystal and click it");
  }

  private handleRookGuardCrystalTap(tap: SceneTap) {
		if (this.currentZoneId !== ROOKGUARD_ZONE_ID && this.currentZoneId !== ROOKGUARD_STAGE_TWO_ZONE_ID) {
      return false;
    }
		const crystalCell = this.currentZoneId === ROOKGUARD_STAGE_TWO_ZONE_ID ? ROOKGUARD_STAGE_TWO_CRYSTAL_CELL : ROOKGUARD_CRYSTAL_CELL;

    const worldPosition = this.scene?.screenToWorld(tap.x, tap.y);
		if (!worldPosition || !isSameCell(cellFromWorld(worldPosition), crystalCell)) {
      return false;
    }

    const player = this.scene?.playerSnapshot();
    if (!player) {
      return true;
    }

		if (distanceToCell(player.position, crystalCell) > ROOKGUARD_CRYSTAL_INTERACTION_DISTANCE) {
      this.shell?.setStatus("Move closer to the crystal before speaking with it");
      return true;
    }
		if (this.currentZoneId === ROOKGUARD_STAGE_TWO_ZONE_ID) { this.showStageTwoQuestConversation(); return true; }

    switch (this.rookGuardLessonState) {
      case "movement_go_to_target":
        this.showRookGuardMovementReminder();
        return true;
      case "movement_return_to_crystal":
        this.showRookGuardMovementCompletion(player.name);
        return true;
      case "targeting_select_dummy":
        this.showRookGuardTargetingReminder();
        return true;
      case "targeting_clear_dummy":
        this.showRookGuardTargetClearReminder();
        return true;
      case "targeting_return_to_crystal":
        this.showRookGuardTargetingCompletion(player.name);
        return true;
      case "ready_for_stage_two":
        this.showRookGuardStageTwoReady(player.name);
        return true;
      case "transitioning_to_stage_two":
        this.shell?.setStatus("The gateway is opening");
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
        },
        {
          text: "The next proof is focus. In battle, movement alone will not save you. You must be able to decide what receives your attention."
        },
        {
          text: "To select a target, tap directly on it. When a target is selected, its name and vitality will appear in your target display."
        },
        {
          text: "To clear your target, tap an empty part of the ground. A clear mind is as important as a sharp one."
        },
        {
          text: "I will shape a harmless Crystal Dummy beside you. Select it, then clear your target by tapping empty ground. When both are done, return to me.",
          continueLabel: "Start challenge",
          taskStatus: {
            title: "Targeting Lesson",
            description: "Select the Crystal Dummy, clear your target, then return to the RookGuard Gateway Crystal."
          }
        }
      ],
      onComplete: () => {
        this.scene?.clearTutorialTargetTile();
        this.assignRookGuardTargetingLesson(playerName);
      }
    });
  }

  private assignRookGuardTargetingLesson(playerName: string) {
    if (this.currentZoneId !== ROOKGUARD_ZONE_ID) {
      return;
    }

    const spawned = this.scene?.spawnLocalMonster({
      monsterId: ROOKGUARD_CRYSTAL_DUMMY_ID,
      monsterType: "crystal_dummy",
      position: ROOKGUARD_CRYSTAL_DUMMY_CELL,
      currentHp: 1,
      maxHp: 1,
      state: "idle",
      activeEffects: []
    });

    if (!spawned) {
      this.shell?.setStatus("Could not create Crystal Dummy", "error");
      this.rookGuardLessonState = "movement_return_to_crystal";
      return;
    }

    this.rookGuardLessonState = "targeting_select_dummy";
    this.shell?.setStatus(`${playerName} completed movement lesson. Target the Crystal Dummy`);
  }

  private updateRookGuardTargetingLesson() {
    if (this.currentZoneId !== ROOKGUARD_ZONE_ID) {
      return;
    }

    if (this.rookGuardLessonState === "targeting_select_dummy") {
      if (this.targetController?.selectedTarget() !== ROOKGUARD_CRYSTAL_DUMMY_ID) {
        return;
      }

      this.rookGuardLessonState = "targeting_clear_dummy";
      this.shell?.setStatus("Targeting lesson: tap empty ground to clear your target");
      return;
    }

    if (this.rookGuardLessonState !== "targeting_clear_dummy") {
      return;
    }

    if (this.targetController?.selectedTarget()) {
      return;
    }

    this.scene?.removeLocalMonster(ROOKGUARD_CRYSTAL_DUMMY_ID);
    this.rookGuardLessonState = "targeting_return_to_crystal";
    this.shell?.setStatus("Targeting lesson: return to the crystal and click it");
  }

  private showRookGuardTargetingReminder() {
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: "The Crystal Dummy waits for your focus. Tap it once to select it.",
          continueLabel: "I understand",
          taskStatus: {
            title: "Targeting Lesson",
            description: "Select the Crystal Dummy, clear your target, then return to the RookGuard Gateway Crystal."
          }
        }
      ]
    });
  }

  private showRookGuardTargetClearReminder() {
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: "You have fixed your attention on the dummy. Now tap empty ground to release that target.",
          continueLabel: "I understand",
          taskStatus: {
            title: "Targeting Lesson",
            description: "Clear your selected target by tapping an empty area."
          }
        }
      ]
    });
  }

  private showRookGuardTargetingCompletion(playerName: string) {
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: "You selected the dummy and released your focus. Good. You can now choose a threat without letting it own your attention.",
          taskStatus: {
            title: "Targeting Lesson Complete",
            description: "You selected the Crystal Dummy and cleared your target.",
            tone: "complete"
          }
        },
        {
          text: "You are ready for the next stage of the RookGuard Challenge."
        },
        {
          text: "Beyond this chamber waits a simulation of the open world. It is still held within this Gateway Crystal, but its lessons will be less gentle."
        },
        {
          text: "There, you will complete tasks and prove that you can survive, learn, gather, and prepare yourself for the true world outside.",
          continueLabel: "Accept fate"
        }
      ],
      onComplete: () => {
        this.rookGuardLessonState = "ready_for_stage_two";
        this.advanceRookGuardToStageTwo(playerName);
      }
    });
  }

  private showRookGuardStageTwoReady(playerName: string) {
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: "The next gate waits. Accept the next stage of the RookGuard Challenge when you are ready.",
          continueLabel: "Accept fate"
        }
      ],
      onComplete: () => {
        this.advanceRookGuardToStageTwo(playerName);
      }
    });
  }

  private advanceRookGuardToStageTwo(playerName: string) {
    this.scene?.removeLocalMonster(ROOKGUARD_CRYSTAL_DUMMY_ID);
    this.rookGuardLessonState = "transitioning_to_stage_two";
    this.shell?.setStatus("Opening the gateway to the next RookGuard stage");

    if (!this.connection?.sendAdvanceRookGuardStage()) {
      this.rookGuardLessonState = "ready_for_stage_two";
      this.shell?.setStatus("Could not open the gateway: disconnected", "error");
      return;
    }

    this.pendingRookGuardFirstLoginSeen = true;
    this.shell?.setStatus(`${playerName} is entering the next RookGuard stage`);
  }

  private async markRookGuardFirstLoginSeen() {
    if (!this.pendingRookGuardFirstLoginSeen) {
      return;
    }

    this.pendingRookGuardFirstLoginSeen = false;
    await Promise.resolve(this.options.onFirstLoginSeen?.()).catch((error: unknown) => {
      console.error("Failed to mark first login as seen", error);
    });
  }

  private showRookGuardStageTwoTransitionFailed(reason: string) {
    this.rookGuardLessonState = "ready_for_stage_two";
    this.shell?.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        {
          text: `The gateway did not open: ${reason}`,
          continueLabel: "I understand",
          taskStatus: {
            title: "Gateway Closed",
            description: "Return to the crystal and try to open the next stage again."
          }
        }
      ]
    });
  }

	private findFirstQuest() { return [...this.quests.activeQuests, ...this.quests.questHistory].find((quest) => quest.questId === ROOKGUARD_FIRST_QUEST_ID); }

	private showStageTwoQuestConversation() {
		const existing = this.findFirstQuest();
		if (existing) {
			this.rookGuardStageTwoOfferOpen = false;
			const objective = existing.requirements.find((item) => item.currentCount < item.requiredCount);
			this.shell?.showConversation({ speakerName: "RookGuard Gateway Crystal", pages: [{ text: existing.status === "completed" ? "First Steps Beyond Stone is complete." : existing.status === "ready_to_turn_in" ? "Your objectives are complete." : `Your current objective: ${objective?.text ?? "Continue your quest."}` }] });
			return;
		}
		this.rookGuardStageTwoOfferOpen = true;
		this.shell?.showConversation({ speakerName: "RookGuard Gateway Crystal", pages: [
			{ text: "Welcome, adventurer. You have entered Stage 2 of the RookGuard Gateway Crystal." },
			{ text: "This chamber is a controlled echo of the world beyond. Here, you will learn the main mechanics needed to survive outside the Crystal." },
			{ text: "Your first lesson is quests. A quest gives you an objective, records your progress, and asks you to return when the work is done." },
			{ text: "First Steps Beyond Stone asks you to speak with Crys, the guide for this new stage of the Crystal trials. He can teach you more about this zone. Then return to me for your reward.", allowBack: false, taskStatus: { title: "First Steps Beyond Stone", description: "Speak with Crys, the guide for this new stage of the Crystal trials, to learn more about this zone, then return to the RookGuard Gateway Crystal." }, choices: [{ id: "accept_rookguard_first_steps_beyond_stone", label: "Accept quest" }] },
			{ text: "Quest accepted. Open the Menu button, then choose the Quests tab. Active Quests shows what you are doing now; Quest History records quests you have completed.", allowBack: false }
		], onChoice: async () => { if (this.findFirstQuest()) return true; const accepted = await this.acceptFirstQuest(); if (!accepted) throw new Error("The quest could not be accepted. Please try again."); return true; } });
	}

	private acceptFirstQuest() {
		if (this.pendingQuestAcceptance) return Promise.resolve(false);
		const requestId = `quest-accept-${++this.questRequestSequence}`;
		return new Promise<boolean>((resolve) => {
			const timeoutId = window.setTimeout(() => { if (this.pendingQuestAcceptance?.requestId === requestId) { this.pendingQuestAcceptance=undefined; resolve(false); } }, 10000);
			this.pendingQuestAcceptance={requestId,resolve,timeoutId};
			if (!this.connection?.sendAcceptQuest(ROOKGUARD_FIRST_QUEST_ID,requestId)) { window.clearTimeout(timeoutId); this.pendingQuestAcceptance=undefined; resolve(false); }
		});
	}

	private applyQuestAccepted(message: QuestAcceptedMessage) {
		this.quests.activeQuests = this.quests.activeQuests.filter((quest) => quest.questId !== message.payload.quest.questId);
		this.quests.questHistory = this.quests.questHistory.filter((quest) => quest.questId !== message.payload.quest.questId);
		(message.payload.quest.status === "completed" ? this.quests.questHistory : this.quests.activeQuests).push(message.payload.quest);
		this.characterController?.refreshIfOpen();
		const pending=this.pendingQuestAcceptance;
		const replaceStaleOffer = !pending && this.rookGuardStageTwoOfferOpen;
		this.rookGuardStageTwoOfferOpen = false;
		if (replaceStaleOffer) {
			this.shell?.showConversation({ speakerName: "RookGuard Gateway Crystal", pages: [{ text: "Quest accepted. Open the Menu button, then choose the Quests tab. Active Quests shows what you are doing now; Quest History records quests you have completed.", allowBack: false }] });
			return;
		}
		if(!pending)return; this.pendingQuestAcceptance=undefined; window.clearTimeout(pending.timeoutId); pending.resolve(true);
	}
	private applyQuestAcceptFailed(message: QuestAcceptFailedMessage) { const pending=this.pendingQuestAcceptance; if(!pending||pending.requestId!==message.payload.requestId)return; this.pendingQuestAcceptance=undefined; window.clearTimeout(pending.timeoutId); pending.resolve(false); }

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
    case ROOKGUARD_STAGE_TWO_ZONE_ID:
      return "RookGuard Gateway Crystal - Stage 2";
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
