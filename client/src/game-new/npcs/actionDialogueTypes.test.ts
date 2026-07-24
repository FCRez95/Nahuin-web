import { describe, expect, it } from "vitest";
import type { NPCInteraction, ResolvedActionDialogue } from "../../shared/types";

describe("action dialogue wire types", () => {
  it("represent Healer action, close, and terminal-page semantics separately from quest actions", () => {
    const dialogue: ResolvedActionDialogue = {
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
    const interaction: NPCInteraction = {
      type: "action_dialogue",
      actionDialogue: dialogue
    };

    expect(interaction.actionDialogue.pages[0]?.choices?.[0]?.action?.actionId).toBe("heal");
    expect(interaction.actionDialogue.pages[0]?.choices?.[1]?.closesConversation).toBe(true);
    expect(interaction.actionDialogue.pages[1]?.allowBack).toBe(false);
  });
});
