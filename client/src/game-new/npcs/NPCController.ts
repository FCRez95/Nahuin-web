import type {
  NPCInteractionFailedMessage,
  NPCInteractionStartedMessage
} from "../../shared/types";
import type { SceneTap } from "../input/GameInput";
import { distance } from "../map/coordinates";
import type { GameConnection } from "../network/GameConnection";
import type { QuestController } from "../quests/QuestController";
import type { GameScene } from "../scene/GameScene";
import type { GameShell } from "../ui/GameShell";
import type { NPCActionController } from "./NPCActionController";
import type { MerchantController } from "../merchants/MerchantController";

type PendingInteraction = {
  requestId: string;
  placementId: string;
  generation: number;
  timeoutId: number;
  resolve: (started: boolean) => void;
};

export type NPCControllerOptions = {
  scene: GameScene;
  connection: GameConnection;
  shell: GameShell;
  quests: QuestController;
  actions: NPCActionController;
  merchants: MerchantController;
};

export class NPCController {
  private requestSequence = 0;
  private generation = 0;
  private destroyed = false;
  private pending?: PendingInteraction;
  private activePlacementId?: string;

  constructor(private readonly options: NPCControllerOptions) {}

  handleSceneTap(tap: SceneTap) {
    const worldPosition = this.options.scene.screenToWorld(tap.x, tap.y);
    if (!worldPosition) {
      return false;
    }
    const view = this.options.scene.findNPCAt(worldPosition);
    if (!view) {
      return false;
    }

    const player = this.options.scene.playerSnapshot();
    if (
      player &&
      distance(player.position, view.snapshot.position) > view.snapshot.interactionDistance
    ) {
      this.options.shell.setStatus(`Move closer to ${view.snapshot.name} before speaking`);
      return true;
    }

    void this.interact(view.snapshot.placementId);
    return true;
  }

  interact(placementId: string) {
    if (this.destroyed || this.pending) {
      return Promise.resolve(false);
    }

    const requestId = `npc-interaction-${++this.requestSequence}`;
    const generation = ++this.generation;
    return new Promise<boolean>((resolve) => {
      const timeoutId = window.setTimeout(() => {
        if (this.pending?.requestId === requestId) {
          this.options.shell.setStatus("The conversation request timed out", "error");
          this.finishPending(false);
        }
      }, 10000);
      this.pending = { requestId, placementId, generation, timeoutId, resolve };
      if (!this.options.connection.sendInteractNPC(placementId, requestId)) {
        this.options.shell.setStatus("Could not start conversation: disconnected", "error");
        this.finishPending(false);
      }
    });
  }

  applyStarted(message: NPCInteractionStartedMessage) {
    const pending = this.pending;
    if (
      this.destroyed ||
      !pending ||
      pending.requestId !== message.payload.requestId ||
      pending.placementId !== message.payload.npc.placementId ||
      pending.generation !== this.generation
    ) {
      return;
    }

    const { interaction } = message.payload;
    this.options.quests.invalidateGeneration();
    this.options.actions.invalidateGeneration();
    this.options.merchants.invalidateGeneration();
    this.activePlacementId = message.payload.npc.placementId;
    switch (interaction.type) {
      case "quest_dialogue":
        this.showResolvedDialogue(message, interaction.dialogue, pending.generation);
        break;
      case "action_dialogue":
        this.showActionDialogue(message, interaction.actionDialogue, pending.generation);
        break;
      case "information_dialogue":
        this.options.shell.showInformationDialogue(interaction.information);
        break;
      case "merchant":
        this.options.merchants.open(message.payload.npc, interaction.merchant);
        break;
    }
    this.finishPending(true);
  }

  applyFailed(message: NPCInteractionFailedMessage) {
    const pending = this.pending;
    if (
      !pending ||
      pending.requestId !== message.payload.requestId ||
      pending.placementId !== message.payload.placementId
    ) {
      return;
    }
    this.options.shell.setStatus(interactionFailureMessage(message.payload.reason), "error");
    this.finishPending(false);
  }

  destroy() {
    if (this.destroyed) {
      return;
    }
    this.destroyed = true;
    this.generation++;
    this.finishPending(false);
  }

  recoverAfterLateQuestChange() {
    const placementId = this.activePlacementId;
    this.options.shell.closeConversation();
    if (placementId && this.options.connection.isOpen()) {
      void this.interact(placementId);
    } else {
      this.options.shell.setStatus("Quest progress changed. Speak with the NPC again.");
    }
  }

  private showResolvedDialogue(
    message: NPCInteractionStartedMessage,
    dialogue: Extract<NPCInteractionStartedMessage["payload"]["interaction"], { type: "quest_dialogue" }>["dialogue"],
    generation: number
  ) {
    const { npc } = message.payload;
    this.options.shell.showConversation({
      speakerName: dialogue.speakerName,
      closable: true,
      pages: dialogue.pages.map((page) => ({
        text: page.text,
        allowBack: page.allowBack,
        taskStatus: page.taskStatus,
        choices: page.choices?.map((choice) => ({
          id: choice.choiceId,
          label: choice.label,
          nextPageIndex: choice.nextPageIndex
        }))
      })),
      onChoice: async (choiceId, pageIndex) => {
        if (this.destroyed || generation !== this.generation) {
          return false;
        }
        const choice = dialogue.pages[pageIndex]?.choices?.find(
          (candidate) => candidate.choiceId === choiceId
        );
        if (!choice) {
          throw new Error("That conversation choice is no longer available.");
        }
        if (!choice.action) {
          return true;
        }
        const succeeded = choice.action.type === "accept_quest"
          ? await this.options.quests.accept(choice.action.questId, npc.placementId)
          : await this.options.quests.complete(choice.action.questId, npc.placementId);
        if (this.destroyed || generation !== this.generation) {
          return false;
        }
        if (!succeeded) {
          throw new Error(
            choice.action.type === "complete_quest"
              ? "The quest could not be completed. Please try again."
              : "The quest could not be accepted. Please try again."
          );
        }
        return true;
      }
    });
  }

  private showActionDialogue(
    message: NPCInteractionStartedMessage,
    dialogue: Extract<NPCInteractionStartedMessage["payload"]["interaction"], { type: "action_dialogue" }>["actionDialogue"],
    generation: number
  ) {
    const { npc } = message.payload;
    this.options.shell.showConversation({
      speakerName: dialogue.speakerName,
      closable: true,
      pages: dialogue.pages.map((page) => ({
        text: page.text,
        allowBack: page.allowBack,
        choices: page.choices?.map((choice) => ({
          id: choice.choiceId,
          label: choice.label,
          nextPageIndex: choice.nextPageIndex,
          closesConversation: choice.closesConversation
        }))
      })),
      onChoice: async (choiceId, pageIndex) => {
        if (this.destroyed || generation !== this.generation) {
          return false;
        }
        const choice = dialogue.pages[pageIndex]?.choices?.find(
          (candidate) => candidate.choiceId === choiceId
        );
        if (!choice) {
          throw new Error("That conversation choice is no longer available.");
        }
        if (!choice.action) {
          return true;
        }
        const succeeded = await this.options.actions.perform(
          npc.placementId,
          choice.action.actionId
        );
        if (this.destroyed || generation !== this.generation) {
          return false;
        }
        if (!succeeded) {
          throw new Error("The action could not be completed. Please try again.");
        }
        return true;
      }
    });
  }

  private finishPending(started: boolean) {
    const pending = this.pending;
    if (!pending) {
      return;
    }
    this.pending = undefined;
    window.clearTimeout(pending.timeoutId);
    pending.resolve(started);
  }
}

function interactionFailureMessage(reason: string) {
  switch (reason) {
    case "out_of_range":
      return "Move closer before speaking";
    case "wrong_zone":
      return "That NPC is in another zone";
    case "npc_not_found":
      return "That NPC is no longer available";
    default:
      return "Could not start conversation. Please try again.";
  }
}
