import { describe, expect, it } from "vitest";
import type { InformationDialogue } from "../../shared/types";
import { InformationDialogueState } from "./InformationDialogueState";

const information: InformationDialogue = {
  informationId: "crys",
  title: "Crys",
  introduction: "Ask.",
  topics: [
    { topicId: "gateway", label: "Gateway", text: "Gateway." },
    { topicId: "skills", label: "Skills", text: "Skills." },
    {
      topicId: "learning",
      parentTopicId: "skills",
      label: "Learning",
      text: "Learning."
    },
    {
      topicId: "melee",
      parentTopicId: "skills",
      label: "Melee",
      text: "Melee."
    }
  ]
};

describe("InformationDialogueState", () => {
  it("navigates roots, one-level children, and Back to Skills deterministically", () => {
    const state = new InformationDialogueState();
    expect(state.reset(information)).toBe(true);
    expect(state.visibleTopics().map((topic) => topic.topicId)).toEqual(["gateway", "skills"]);
    expect(state.selectedTopic()?.topicId).toBe("gateway");

    expect(state.select("skills")).toBe(true);
    expect(state.activeParentTopicId()).toBe("skills");
    expect(state.visibleTopics().map((topic) => topic.topicId)).toEqual(["learning", "melee"]);
    expect(state.selectedTopic()?.topicId).toBe("skills");

    expect(state.select("melee")).toBe(true);
    expect(state.selectedTopic()?.topicId).toBe("melee");
    expect(state.backToRoots()).toBe(true);
    expect(state.activeParentTopicId()).toBeUndefined();
    expect(state.selectedTopic()?.topicId).toBe("skills");
  });

  it("rejects unknown selections and resets between payloads", () => {
    const state = new InformationDialogueState();
    state.reset(information);
    expect(state.select("missing")).toBe(false);
    expect(state.selectedTopic()?.topicId).toBe("gateway");
    expect(state.reset({ ...information, topics: [] })).toBe(false);
    expect(state.selectedTopic()).toBeUndefined();
  });
});
