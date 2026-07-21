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

type PendingInteraction = {
  requestId: string;
  generation: number;
  timeoutId: number;
  resolve: (started: boolean) => void;
};

export type NPCControllerOptions = {
  scene: GameScene;
  connection: GameConnection;
  shell: GameShell;
  quests: QuestController;
};

export class NPCController {
  private requestSequence = 0;
  private generation = 0;
  private destroyed = false;
  private pending?: PendingInteraction;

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

    void this.interact(view.snapshot.npcId);
    return true;
  }

  interact(npcId: string) {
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
      this.pending = { requestId, generation, timeoutId, resolve };
      if (!this.options.connection.sendInteractNPC(npcId, requestId)) {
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
      pending.generation !== this.generation
    ) {
      return;
    }

    this.showResolvedDialogue(message, pending.generation);
    this.finishPending(true);
  }

  applyFailed(message: NPCInteractionFailedMessage) {
    const pending = this.pending;
    if (!pending || pending.requestId !== message.payload.requestId) {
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

  private showResolvedDialogue(message: NPCInteractionStartedMessage, generation: number) {
    const { dialogue, npc } = message.payload;
    this.options.shell.showConversation({
      speakerName: dialogue.speakerName,
      pages: dialogue.pages.map((page) => ({
        text: page.text,
        allowBack: page.allowBack,
        taskStatus: page.taskStatus,
        choices: page.choices?.map((choice) => ({
          id: choice.choiceId,
          label: choice.label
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
        if (choice.action.type !== "accept_quest") {
          throw new Error("That conversation action is not supported.");
        }
        const accepted = await this.options.quests.accept(choice.action.questId, npc.npcId);
        if (this.destroyed || generation !== this.generation) {
          return false;
        }
        if (!accepted) {
          throw new Error("The quest could not be accepted. Please try again.");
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
