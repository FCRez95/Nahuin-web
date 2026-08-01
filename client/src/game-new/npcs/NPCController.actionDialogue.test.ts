import { afterEach, describe, expect, it, vi } from "vitest";
import type {
  NPCInteractionStartedMessage,
  ResolvedActionDialogue
} from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";
import type { QuestController } from "../quests/QuestController";
import type { GameScene } from "../scene/GameScene";
import type { Conversation } from "../ui/ConversationModal";
import type { GameShell } from "../ui/GameShell";
import type { NPCActionController } from "./NPCActionController";
import type { MerchantController } from "../merchants/MerchantController";
import { NPCController } from "./NPCController";

function dialogue(): ResolvedActionDialogue {
  return {
    actionDialogueId: "rookguard_healer_dialogue",
    speakerName: "Healer",
    pages: [
      {
        text: "Would you like to be healed?",
        choices: [
          {
            choiceId: "accept_healing",
            label: "Yes, please!",
            action: { actionId: "heal" },
            nextPageIndex: 1
          },
          {
            choiceId: "decline_healing",
            label: "No, thanks",
            closesConversation: true
          }
        ]
      },
      {
        text: "There, you are fully healed.",
        allowBack: false
      }
    ]
  };
}

function started(): NPCInteractionStartedMessage {
  return {
    type: "npc_interaction_started",
    payload: {
      requestId: "npc-interaction-1",
      npc: {
        placementId: "rookguard_healer_1",
        npcId: "rookguard_healer",
        name: "Healer",
        zoneId: "rookguard_zone2",
        position: { x: 28, y: 41 },
        bodyRadius: 0.35,
        interactionDistance: 1,
        visualId: "rookguard_healer"
      },
      interaction: { type: "action_dialogue", actionDialogue: dialogue() }
    }
  };
}

function harness(performResult: boolean) {
  let shown: Conversation | undefined;
  const perform = vi.fn(async () => performResult);
  const sendInteractNPC = vi.fn(() => true);
  const controller = new NPCController({
    scene: {
      screenToWorld: vi.fn(),
      findNPCAt: vi.fn(),
      playerSnapshot: vi.fn()
    } as unknown as GameScene,
    connection: { sendInteractNPC } as unknown as GameConnection,
    shell: {
      showConversation: (conversation: Conversation) => {
        shown = conversation;
      },
      showInformationDialogue: vi.fn(),
      setStatus: vi.fn(),
      closeConversation: vi.fn()
    } as unknown as GameShell,
    quests: { invalidateGeneration: vi.fn() } as unknown as QuestController,
    actions: {
      invalidateGeneration: vi.fn(),
      perform
    } as unknown as NPCActionController,
    merchants: {
      invalidateGeneration: vi.fn(),
      open: vi.fn()
    } as unknown as MerchantController
  });
  return { controller, perform, shown: () => shown };
}

describe("NPCController action dialogue adapter", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("projects close and terminal-page semantics and advances only after success", async () => {
    vi.stubGlobal("window", {
      setTimeout: globalThis.setTimeout,
      clearTimeout: globalThis.clearTimeout
    });
    const test = harness(true);
    const interaction = test.controller.interact("rookguard_healer_1");
    test.controller.applyStarted(started());
    await expect(interaction).resolves.toBe(true);

    const conversation = test.shown();
    expect(conversation?.pages[0]?.choices?.[1]?.closesConversation).toBe(true);
    expect(conversation?.pages[1]?.allowBack).toBe(false);
    await expect(conversation?.onChoice?.("accept_healing", 0)).resolves.toBe(true);
    expect(test.perform).toHaveBeenCalledWith("rookguard_healer_1", "heal");
    await expect(conversation?.onChoice?.("decline_healing", 0)).resolves.toBe(true);
    expect(test.perform).toHaveBeenCalledTimes(1);
  });

  it("surfaces the exact current action error but ignores destroyed conversation work", async () => {
    vi.stubGlobal("window", {
      setTimeout: globalThis.setTimeout,
      clearTimeout: globalThis.clearTimeout
    });
    const current = harness(false);
    const interaction = current.controller.interact("rookguard_healer_1");
    current.controller.applyStarted(started());
    await interaction;
    await expect(
      current.shown()?.onChoice?.("accept_healing", 0)
    ).rejects.toThrow("The action could not be completed. Please try again.");

    const destroyed = harness(true);
    const destroyedInteraction = destroyed.controller.interact("rookguard_healer_1");
    destroyed.controller.applyStarted(started());
    await destroyedInteraction;
    const conversation = destroyed.shown();
    destroyed.controller.destroy();
    await expect(conversation?.onChoice?.("accept_healing", 0)).resolves.toBe(false);
    expect(destroyed.perform).not.toHaveBeenCalled();
  });

  it("correlates interaction failures by placement identity", async () => {
    vi.stubGlobal("window", {
      setTimeout: globalThis.setTimeout,
      clearTimeout: globalThis.clearTimeout
    });
    const test = harness(true);
    const interaction = test.controller.interact("rookguard_healer_1");

    test.controller.applyFailed({
      type: "npc_interaction_failed",
      payload: {
        requestId: "npc-interaction-1",
        placementId: "rookguard_healer_2",
        reason: "out_of_range"
      }
    });
    await expect(test.controller.interact("rookguard_healer_2")).resolves.toBe(false);

    test.controller.applyFailed({
      type: "npc_interaction_failed",
      payload: {
        requestId: "npc-interaction-1",
        placementId: "rookguard_healer_1",
        reason: "out_of_range"
      }
    });
    await expect(interaction).resolves.toBe(false);
  });
});
