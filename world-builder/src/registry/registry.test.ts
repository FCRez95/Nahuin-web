import snapshot from "./data/registry.json";
import { describe, expect, it } from "vitest";
import {
  cloneContentRegistry,
  serializeContentRegistry
} from "./canonicalizeRegistry";
import {
  assertSavedRegistryMatchesDraft,
  commitSavedRegistry,
  createRegistryDraft,
  isRegistryDraftDirty,
  isRegistrySelectionDirty,
  moveDialoguePage,
  removeDialoguePage,
  resetRegistrySelection,
  touchRegistryDraft
} from "./draft";
import {
  assertRegistryMembership,
  validateAndCanonicalizeContentRegistry,
  validateContentRegistry
} from "./validateRegistry";

describe("owned content registry snapshot", () => {
  it("contains all current game definitions and validates as a complete graph", () => {
    const registry = validateAndCanonicalizeContentRegistry(snapshot);

    expect(registry.npcs).toHaveLength(10);
    expect(registry.items).toHaveLength(13);
    expect(registry.monsters.map(({ monsterId }) => monsterId)).toEqual([
      "slime",
      "wolf"
    ]);
    expect(registry.quests).toHaveLength(11);
    expect(registry.dialogues).toHaveLength(44);
    expect(registry.dialogueSets).toHaveLength(11);
    expect(registry.questDialogueGroups).toHaveLength(7);
    expect(registry.informationDialogues).toHaveLength(1);
    expect(registry.actionDialogues).toHaveLength(1);
    expect(registry.merchants).toHaveLength(1);
    expect(registry.monsterLootTables).toHaveLength(2);
    expect(validateContentRegistry(registry)).toEqual([]);
    expect(
      registry.npcs.find(
        ({ npcId }) => npcId === "rookguard_gateway_crystal"
      )
    ).toMatchObject({
      interactionType: "quest_dialogue",
      interactionContentId: "rookguard_gateway_crystal_dialogues"
    });
    expect(
      registry.items.find(({ itemId }) => itemId === "training_axe")
    ).toMatchObject({
      itemKind: "equipment",
      equipment: { weaponSkillType: "axe_fighting" }
    });
  });

  it("serializes deterministically with fixed top-level order", () => {
    const registry = validateAndCanonicalizeContentRegistry(snapshot);
    const first = serializeContentRegistry(registry);
    const second = serializeContentRegistry(
      cloneContentRegistry({
        ...registry,
        npcs: [...registry.npcs].reverse(),
        items: [...registry.items].reverse()
      })
    );
    expect(second).toBe(first);
    expect(Object.keys(JSON.parse(first))).toEqual([
      "schemaVersion",
      "npcs",
      "items",
      "monsters",
      "monsterLootTables",
      "quests",
      "dialogues",
      "dialogueSets",
      "questDialogueGroups",
      "informationDialogues",
      "actionDialogues",
      "merchants"
    ]);
    expect(first.endsWith("\n")).toBe(true);
    expect(first.endsWith("\n\n")).toBe(false);
  });

  it("rejects missing references and changed immutable membership", () => {
    const registry = validateAndCanonicalizeContentRegistry(snapshot);
    const broken = cloneContentRegistry(registry);
    broken.merchants[0]!.items[0]!.itemId = "missing_item";
    expect(validateContentRegistry(broken)).toContainEqual(
      expect.objectContaining({
        path: expect.stringContaining("itemId"),
        message: "References a missing item."
      })
    );

    const removed = cloneContentRegistry(registry);
    removed.items.pop();
    expect(() => assertRegistryMembership(removed, registry)).toThrow(
      /preserve the existing item membership/
    );
  });

  it("reports malformed nested definitions without throwing", () => {
    const malformed = cloneContentRegistry(
      validateAndCanonicalizeContentRegistry(snapshot)
    ) as unknown as Record<string, unknown>;
    (malformed.npcs as unknown[])[0] = null;
    expect(() => validateContentRegistry(malformed)).not.toThrow();
    expect(validateContentRegistry(malformed)).toContainEqual(
      expect.objectContaining({
        path: "npcs[0]",
        message: "Definition must be an object."
      })
    );

    const malformedNested = cloneContentRegistry(
      validateAndCanonicalizeContentRegistry(snapshot)
    ) as unknown as {
      monsterLootTables: Array<{ entries: unknown[] }>;
      quests: Array<{ requirements: unknown[] }>;
    };
    malformedNested.monsterLootTables[0]!.entries[0] = null;
    malformedNested.quests[0]!.requirements[0] = null;
    expect(() => validateContentRegistry(malformedNested)).not.toThrow();
    expect(validateContentRegistry(malformedNested)).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ message: "Loot entry must be an object." }),
        expect.objectContaining({
          message: "Quest requirement must be an object."
        })
      ])
    );
  });
});

describe("registry drafts", () => {
  it("tracks and resets one selected definition without touching another", () => {
    const draft = createRegistryDraft(snapshot);
    const npcSelection = {
      category: "npcs" as const,
      id: "rookguard_gateway_crystal"
    };
    const itemSelection = {
      category: "items" as const,
      id: "training_axe"
    };
    draft.working.npcs.find(
      ({ npcId }) => npcId === npcSelection.id
    )!.name = "Changed crystal";
    draft.working.items.find(
      ({ itemId }) => itemId === itemSelection.id
    )!.name = "Changed axe";
    touchRegistryDraft(draft);

    expect(isRegistryDraftDirty(draft)).toBe(true);
    expect(isRegistrySelectionDirty(draft, npcSelection)).toBe(true);
    expect(isRegistrySelectionDirty(draft, itemSelection)).toBe(true);

    resetRegistrySelection(draft, npcSelection);

    expect(isRegistrySelectionDirty(draft, npcSelection)).toBe(false);
    expect(isRegistrySelectionDirty(draft, itemSelection)).toBe(true);
  });

  it("remaps logical page targets on move and blocks referenced deletion", () => {
    const draft = createRegistryDraft(snapshot);
    const dialogue = draft.working.actionDialogues[0]!;
    expect(dialogue.pages[0]!.choices[0]!.action!.successPageIndex).toBe(1);

    moveDialoguePage(dialogue, 1, 0);

    expect(dialogue.pages[1]!.choices[0]!.action!.successPageIndex).toBe(0);
    expect(() => removeDialoguePage(dialogue, 0)).toThrow(
      /referenced by a choice/
    );
  });

  it("validates a saved response before advancing the registry baseline", () => {
    const draft = createRegistryDraft(snapshot);
    draft.working.npcs[0]!.name = "Expected saved name";
    touchRegistryDraft(draft);
    const mismatched = cloneContentRegistry(draft.working);
    mismatched.npcs[0]!.name = "Unexpected response";

    expect(() =>
      assertSavedRegistryMatchesDraft(draft, mismatched)
    ).toThrow(/does not match/);
    expect(isRegistryDraftDirty(draft)).toBe(true);

    commitSavedRegistry(draft, draft.working);
    expect(isRegistryDraftDirty(draft)).toBe(false);
    expect(draft.baseline.npcs[0]!.name).toBe("Expected saved name");
  });
});
