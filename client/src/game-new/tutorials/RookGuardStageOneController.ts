import type { Vec2 } from "../../shared/types";
import type { SceneTap } from "../input/GameInput";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";
import type { TargetController } from "../targeting/TargetController";
import type { GameShell } from "../ui/GameShell";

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
const ROOKGUARD_MOVEMENT_TARGET_CELL: Vec2 = { x: 13, y: 7 };
const ROOKGUARD_CRYSTAL_DUMMY_ID = "rookguard_crystal_dummy";
const ROOKGUARD_CRYSTAL_DUMMY_CELL: Vec2 = { x: 12, y: 4 };
const ROOKGUARD_CRYSTAL_INTERACTION_DISTANCE = 1.75;

export type RookGuardStageOneControllerOptions = {
  scene: GameScene;
  connection: GameConnection;
  shell: GameShell;
  targetController: TargetController;
  isFirstLogin: boolean;
  onFirstLoginSeen?: () => void | Promise<void>;
};

export class RookGuardStageOneController {
  private currentZoneId?: string;
  private lessonState: RookGuardStageOneLessonState = "not_started";
  private firstLoginWelcomeShown = false;
  private pendingFirstLoginSeen = false;
  private destroyed = false;

  constructor(private readonly options: RookGuardStageOneControllerOptions) {}

  tick() {
    this.updateMovementLesson();
    this.updateTargetingLesson();
  }

  async applyWorldSnapshot(zoneId: string, playerName: string) {
    this.currentZoneId = zoneId;
    if (zoneId !== ROOKGUARD_ZONE_ID) {
      this.lessonState = "not_started";
    }
    if (zoneId === ROOKGUARD_STAGE_TWO_ZONE_ID) {
      await this.markFirstLoginSeen();
    }
    if (
      this.options.isFirstLogin &&
      !this.firstLoginWelcomeShown &&
      zoneId === ROOKGUARD_ZONE_ID
    ) {
      this.showIntroConversation(playerName, zoneId);
      return true;
    }
    return false;
  }

  handleSceneTap(tap: SceneTap) {
    if (this.currentZoneId !== ROOKGUARD_ZONE_ID) {
      return false;
    }
    const worldPosition = this.options.scene.screenToWorld(tap.x, tap.y);
    if (!worldPosition || !isSameCell(cellFromWorld(worldPosition), ROOKGUARD_CRYSTAL_CELL)) {
      return false;
    }
    const player = this.options.scene.playerSnapshot();
    if (!player) {
      return true;
    }
    if (distanceToCell(player.position, ROOKGUARD_CRYSTAL_CELL) > ROOKGUARD_CRYSTAL_INTERACTION_DISTANCE) {
      this.options.shell.setStatus("Move closer to the crystal before speaking with it");
      return true;
    }

    switch (this.lessonState) {
      case "movement_go_to_target":
        this.showMovementReminder();
        return true;
      case "movement_return_to_crystal":
        this.showMovementCompletion(player.name);
        return true;
      case "targeting_select_dummy":
        this.showTargetingReminder();
        return true;
      case "targeting_clear_dummy":
        this.showTargetClearReminder();
        return true;
      case "targeting_return_to_crystal":
        this.showTargetingCompletion(player.name);
        return true;
      case "ready_for_stage_two":
        this.showStageTwoReady(player.name);
        return true;
      case "transitioning_to_stage_two":
        this.options.shell.setStatus("The gateway is opening");
        return true;
      case "not_started":
      default:
        this.options.shell.setStatus("The crystal is waiting for the current lesson to begin");
        return true;
    }
  }

  applyStageTransitionFailed(reason: string) {
    this.pendingFirstLoginSeen = false;
    this.lessonState = "ready_for_stage_two";
    this.options.shell.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [{
        text: `The gateway did not open: ${reason}`,
        continueLabel: "I understand",
        taskStatus: {
          title: "Gateway Closed",
          description: "Return to the crystal and try to open the next stage again."
        }
      }]
    });
  }

  destroy() {
    this.destroyed = true;
    this.options.scene.clearTutorialTargetTile();
    this.options.scene.removeLocalMonster(ROOKGUARD_CRYSTAL_DUMMY_ID);
  }

  private showIntroConversation(playerName: string, zoneId: string) {
    this.firstLoginWelcomeShown = true;
    this.options.shell.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [
        { text: "Welcome to the world of Nahuin." },
        { text: "You are inside the RookGuard Gateway Crystal." },
        { text: "There are many Gateway Crystals throughout the world, but this crystal has a unique purpose: it prepares new adventurers before they step beyond its walls." },
        { text: "The world outside is dangerous. It does not forgive hesitation, confusion, or an untested blade." },
        { text: "Only those who prove their readiness inside this crystal may enter the main world.", continueLabel: "Begin" },
        { text: "Then your first proof is motion. Touch the lower-left movement area of the screen and drag in the direction you want to walk." },
        { text: "Your path is still bound by the world around you. Some terrain cannot be crossed, and solid bodies can stop you: walls, water, other adventurers, and monsters." },
        {
          text: "I will mark a nearby tile in red. Walk to that tile, then return to me and click this crystal to report your success.",
          continueLabel: "Start challenge",
          taskStatus: {
            title: "Movement Lesson",
            description: "Walk to the red tile, return to the RookGuard Gateway Crystal, and click it."
          }
        }
      ],
      onComplete: () => this.assignMovementLesson(playerName, zoneId)
    });
  }

  private assignMovementLesson(playerName: string, zoneId: string) {
    if (zoneId !== ROOKGUARD_ZONE_ID) {
      this.options.shell.setStatus(`${playerName} entered ${formatZoneName(zoneId)}`);
      return;
    }
    this.lessonState = "movement_go_to_target";
    this.options.scene.setTutorialTargetTile(ROOKGUARD_MOVEMENT_TARGET_CELL);
    this.options.shell.setStatus("Movement lesson: walk to the red tile");
  }

  private updateMovementLesson() {
    if (this.lessonState !== "movement_go_to_target" || this.currentZoneId !== ROOKGUARD_ZONE_ID) {
      return;
    }
    const player = this.options.scene.playerSnapshot();
    if (!player || !isSameCell(cellFromWorld(player.position), ROOKGUARD_MOVEMENT_TARGET_CELL)) {
      return;
    }
    this.lessonState = "movement_return_to_crystal";
    this.options.scene.clearTutorialTargetTile();
    this.options.shell.setStatus("Movement lesson: return to the crystal and click it");
  }

  private showMovementReminder() {
    this.options.shell.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [{
        text: "The red mark still waits. Walk onto that tile first, then return to me.",
        continueLabel: "I understand",
        taskStatus: {
          title: "Movement Lesson",
          description: "Walk to the red tile, return to the RookGuard Gateway Crystal, and click it."
        }
      }]
    });
  }

  private showMovementCompletion(playerName: string) {
    this.options.shell.showConversation({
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
        { text: "The next proof is focus. In battle, movement alone will not save you. You must be able to decide what receives your attention." },
        { text: "To select a target, tap directly on it. When a target is selected, its name and vitality will appear in your target display." },
        { text: "To clear your target, tap an empty part of the ground. A clear mind is as important as a sharp one." },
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
        this.options.scene.clearTutorialTargetTile();
        this.assignTargetingLesson(playerName);
      }
    });
  }

  private assignTargetingLesson(playerName: string) {
    if (this.currentZoneId !== ROOKGUARD_ZONE_ID) {
      return;
    }
    const spawned = this.options.scene.spawnLocalMonster({
      monsterId: ROOKGUARD_CRYSTAL_DUMMY_ID,
      monsterType: "crystal_dummy",
      position: ROOKGUARD_CRYSTAL_DUMMY_CELL,
      currentHp: 1,
      maxHp: 1,
      state: "idle",
      activeEffects: []
    });
    if (!spawned) {
      this.options.shell.setStatus("Could not create Crystal Dummy", "error");
      this.lessonState = "movement_return_to_crystal";
      return;
    }
    this.lessonState = "targeting_select_dummy";
    this.options.shell.setStatus(`${playerName} completed movement lesson. Target the Crystal Dummy`);
  }

  private updateTargetingLesson() {
    if (this.currentZoneId !== ROOKGUARD_ZONE_ID) {
      return;
    }
    if (this.lessonState === "targeting_select_dummy") {
      if (this.options.targetController.selectedTarget() !== ROOKGUARD_CRYSTAL_DUMMY_ID) {
        return;
      }
      this.lessonState = "targeting_clear_dummy";
      this.options.shell.setStatus("Targeting lesson: tap empty ground to clear your target");
      return;
    }
    if (this.lessonState !== "targeting_clear_dummy" || this.options.targetController.selectedTarget()) {
      return;
    }
    this.options.scene.removeLocalMonster(ROOKGUARD_CRYSTAL_DUMMY_ID);
    this.lessonState = "targeting_return_to_crystal";
    this.options.shell.setStatus("Targeting lesson: return to the crystal and click it");
  }

  private showTargetingReminder() {
    this.options.shell.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [{
        text: "The Crystal Dummy waits for your focus. Tap it once to select it.",
        continueLabel: "I understand",
        taskStatus: {
          title: "Targeting Lesson",
          description: "Select the Crystal Dummy, clear your target, then return to the RookGuard Gateway Crystal."
        }
      }]
    });
  }

  private showTargetClearReminder() {
    this.options.shell.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [{
        text: "You have fixed your attention on the dummy. Now tap empty ground to release that target.",
        continueLabel: "I understand",
        taskStatus: {
          title: "Targeting Lesson",
          description: "Clear your selected target by tapping an empty area."
        }
      }]
    });
  }

  private showTargetingCompletion(playerName: string) {
    this.options.shell.showConversation({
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
        { text: "You are ready for the next stage of the RookGuard Challenge." },
        { text: "Beyond this chamber waits a simulation of the open world. It is still held within this Gateway Crystal, but its lessons will be less gentle." },
        { text: "There, you will complete tasks and prove that you can survive, learn, gather, and prepare yourself for the true world outside.", continueLabel: "Accept fate" }
      ],
      onComplete: () => {
        this.lessonState = "ready_for_stage_two";
        this.advanceToStageTwo(playerName);
      }
    });
  }

  private showStageTwoReady(playerName: string) {
    this.options.shell.showConversation({
      speakerName: "RookGuard Gateway Crystal",
      pages: [{
        text: "The next gate waits. Accept the next stage of the RookGuard Challenge when you are ready.",
        continueLabel: "Accept fate"
      }],
      onComplete: () => this.advanceToStageTwo(playerName)
    });
  }

  private advanceToStageTwo(playerName: string) {
    this.options.scene.removeLocalMonster(ROOKGUARD_CRYSTAL_DUMMY_ID);
    this.lessonState = "transitioning_to_stage_two";
    this.options.shell.setStatus("Opening the gateway to the next RookGuard stage");
    if (!this.options.connection.sendAdvanceRookGuardStage()) {
      this.lessonState = "ready_for_stage_two";
      this.options.shell.setStatus("Could not open the gateway: disconnected", "error");
      return;
    }
    this.pendingFirstLoginSeen = true;
    this.options.shell.setStatus(`${playerName} is entering the next RookGuard stage`);
  }

  private async markFirstLoginSeen() {
    if (!this.pendingFirstLoginSeen) {
      return;
    }
    this.pendingFirstLoginSeen = false;
    await Promise.resolve(this.options.onFirstLoginSeen?.()).catch((error: unknown) => {
      if (!this.destroyed) {
        console.error("Failed to mark first login as seen", error);
      }
    });
  }
}

function formatZoneName(zoneId: string) {
  switch (zoneId) {
    case ROOKGUARD_ZONE_ID:
      return "RookGuard Gateway Crystal";
    case ROOKGUARD_STAGE_TWO_ZONE_ID:
      return "RookGuard Gateway Crystal — Stage 2";
    case "zone_1":
      return "Zone 1";
    default:
      return zoneId;
  }
}

function cellFromWorld(position: Vec2): Vec2 {
  return { x: Math.floor(position.x + 0.5), y: Math.floor(position.y + 0.5) };
}

function isSameCell(a: Vec2, b: Vec2) {
  return a.x === b.x && a.y === b.y;
}

function distanceToCell(position: Vec2, cell: Vec2) {
  return Math.hypot(position.x - cell.x, position.y - cell.y);
}
