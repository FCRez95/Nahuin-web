import type { NPCController } from "../npcs/NPCController";
import type { QuestJournalSummary } from "../../shared/types";
import type { GameScene } from "../scene/GameScene";

export const ROOKGUARD_STAGE_TWO_ZONE_ID = "rookguard_zone2";
export const ROOKGUARD_GATEWAY_CRYSTAL_NPC_ID = "rookguard_gateway_crystal";
export const ROOKGUARD_FIRST_QUEST_ID = "rookguard_first_steps_beyond_stone";

export function hasRookGuardFirstQuest(journal: QuestJournalSummary) {
  return [...journal.activeQuests, ...journal.questHistory].some(
    (quest) => quest.questId === ROOKGUARD_FIRST_QUEST_ID
  );
}

type AutomaticInteractionState =
  | "not_attempted"
  | "pending"
  | "shown"
  | "retryable_failure";

export type RookGuardStageTwoControllerOptions = {
  scene: GameScene;
  npcs: NPCController;
};

export class RookGuardStageTwoController {
  private state: AutomaticInteractionState = "not_attempted";
  private currentZoneId?: string;
  private retryCount = 0;
  private retryTimer?: number;
  private generation = 0;
  private destroyed = false;
  private hasFirstQuest = false;

  constructor(private readonly options: RookGuardStageTwoControllerOptions) {}

  applyWorldSnapshot(zoneId: string, hasFirstQuest: boolean) {
    if (this.destroyed) {
      return;
    }
    this.currentZoneId = zoneId;
    this.hasFirstQuest = hasFirstQuest;
    if (zoneId !== ROOKGUARD_STAGE_TWO_ZONE_ID) {
      return;
    }
    if (this.hasFirstQuest) {
      this.state = "shown";
      this.clearRetryTimer();
      return;
    }
    if (this.state === "not_attempted") {
      void this.attemptAutomaticInteraction(false);
      return;
    }
    if (this.state === "retryable_failure") {
      this.scheduleRetry();
    }
  }

  destroy() {
    this.destroyed = true;
    this.generation++;
    this.clearRetryTimer();
  }

  private async attemptAutomaticInteraction(isRetry: boolean) {
    if (
      this.destroyed ||
      this.currentZoneId !== ROOKGUARD_STAGE_TWO_ZONE_ID ||
      this.hasFirstQuest ||
      this.state === "pending" ||
      this.state === "shown"
    ) {
      return;
    }
    if (isRetry) {
      this.retryCount++;
    }
    const gatewayCrystal = this.options.scene.nearestNPCByDefinition(
      ROOKGUARD_GATEWAY_CRYSTAL_NPC_ID
    );
    if (!gatewayCrystal) {
      this.state = "retryable_failure";
      this.scheduleRetry();
      return;
    }

    const generation = ++this.generation;
    this.state = "pending";
    const shown = await this.options.npcs.interact(
      gatewayCrystal.snapshot.placementId
    );
    if (this.destroyed || generation !== this.generation) {
      return;
    }
    if (shown) {
      this.state = "shown";
      this.clearRetryTimer();
      return;
    }
    this.state = "retryable_failure";
    this.scheduleRetry();
  }

  private scheduleRetry() {
    if (this.retryTimer !== undefined || this.retryCount >= 1 || this.destroyed) {
      return;
    }
    this.retryTimer = window.setTimeout(() => {
      this.retryTimer = undefined;
      if (this.currentZoneId !== ROOKGUARD_STAGE_TWO_ZONE_ID) {
        return;
      }
      void this.attemptAutomaticInteraction(true);
    }, 2000);
  }

  private clearRetryTimer() {
    if (this.retryTimer === undefined) {
      return;
    }
    window.clearTimeout(this.retryTimer);
    this.retryTimer = undefined;
  }
}
