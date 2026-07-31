import snapshot from "./data/registry.json";
import { describe, expect, it } from "vitest";
import {
  cloneContentRegistry,
  serializeContentRegistry
} from "./canonicalizeRegistry";
import {
  assertSavedRegistryMatchesDraft,
  changeProvisionalRegistryItemKind,
  commitSavedRegistry,
  createRegistryItem,
  createRegistryMonster,
  createRegistryDraft,
  deleteRegistryMembership,
  isRegistryDraftDirty,
  isPersistedRegistrySelection,
  isRegistrySelectionDirty,
  moveDialoguePage,
  pendingRegistryDeletions,
  registryDeletionReferences,
  renameProvisionalRegistryItem,
  renameProvisionalRegistryMonster,
  removeDialoguePage,
  resetRegistrySelection,
  restoreRegistryMembership,
  touchRegistryDraft
} from "./draft";
import {
  createDefaultItem,
  createDefaultMonster,
  findItemReferences,
  findMonsterReferences,
  suggestAvailableRegistryId
} from "./membership";
import type { MonsterLairSnapshotV1 } from "../world/types";
import {
  assertRegistryMembership,
  validateAndCanonicalizeContentRegistry,
  validateContentRegistry
} from "./validateRegistry";

describe("owned content registry snapshot", () => {
  it("contains all current game definitions and validates as a complete graph", () => {
    const registry = validateAndCanonicalizeContentRegistry(snapshot);

    expect(registry.npcs).toHaveLength(10);
    expect(registry.items).toHaveLength(15);
    expect(registry.monsters.map(({ monsterId }) => monsterId)).toEqual([
      "orc",
      "rat",
      "slime",
      "troll",
      "wolf"
    ]);
    expect(registry.quests).toHaveLength(11);
    expect(registry.dialogues).toHaveLength(44);
    expect(registry.dialogueSets).toHaveLength(11);
    expect(registry.questDialogueGroups).toHaveLength(7);
    expect(registry.informationDialogues).toHaveLength(1);
    expect(registry.actionDialogues).toHaveLength(1);
    expect(registry.merchants).toHaveLength(1);
    expect(registry.monsterLootTables).toHaveLength(5);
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

  it("rejects missing references and preserves only fixed membership", () => {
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
    expect(() => assertRegistryMembership(removed, registry)).not.toThrow();

    const removedNpc = cloneContentRegistry(registry);
    removedNpc.npcs.pop();
    expect(() => assertRegistryMembership(removedNpc, registry)).toThrow(
      /preserve the existing NPC membership/
    );

    const changedKind = cloneContentRegistry(registry);
    changedKind.items[0]!.itemKind = "ingredient";
    delete changedKind.items[0]!.equipment;
    expect(() => assertRegistryMembership(changedKind, registry)).toThrow(
      /cannot change its item kind/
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

describe("item and monster membership authoring", () => {
  it("suggests available IDs without pre-populating a composer", () => {
    expect(suggestAvailableRegistryId("item", [])).toBe("new_item");
    expect(
      suggestAvailableRegistryId("monster", [
        "new_monster",
        "new_monster_2"
      ])
    ).toBe("new_monster_3");
  });

  it("creates canonical defaults for every item structure and monsters", () => {
    const nonWeaponTypes = [
      ["helmet", "head"],
      ["chest", "chest"],
      ["legs", "legs"],
      ["boots", "feet"],
      ["shield", "off_hand"]
    ] as const;
    for (const [equipmentType, slot] of nonWeaponTypes) {
      expect(
        createDefaultItem({
          itemId: `new_${equipmentType}`,
          itemKind: "equipment",
          equipmentType
        })
      ).toMatchObject({
        itemKind: "equipment",
        name: "",
        description: "",
        equipment: {
          requiredLevel: 1,
          allowedSlots: [slot],
          attackPowerBonus: 0,
          defenseBonus: 0,
          attackInterval: 0,
          attackRange: 0,
          weaponSkillType: ""
        }
      });
    }
    expect(
      createDefaultItem({
        itemId: "new_weapon",
        itemKind: "equipment",
        equipmentType: "weapon",
        weaponSkillType: "axe_fighting"
      })
    ).toMatchObject({
      equipment: {
        allowedSlots: ["main_hand"],
        attackInterval: 1,
        attackRange: 1,
        weaponSkillType: "axe_fighting"
      }
    });
    expect(
      createDefaultItem({
        itemId: "new_consumable",
        itemKind: "consumable"
      })
    ).toMatchObject({
      consumable: { healthRestoreAmount: 1 }
    });
    expect(
      createDefaultItem({
        itemId: "new_ingredient",
        itemKind: "ingredient"
      })
    ).not.toHaveProperty("equipment");
    expect(createDefaultMonster("new_monster")).toEqual({
      monsterId: "new_monster",
      maxHp: 1,
      experienceReward: 0,
      attackPower: 0,
      attackInterval: 1,
      attackRange: 1,
      movementSpeed: 1,
      aggroRange: 1,
      chaseRange: 1,
      dodgeChance: 0,
      blockChance: 0,
      defense: 0,
      hpRegen: 0,
      manaRegen: 0,
      elementalResistances: [],
      elementalWeaknesses: []
    });
    expect(() =>
      createDefaultItem({
        itemId: "bad weapon",
        itemKind: "equipment",
        equipmentType: "weapon",
        weaponSkillType: "axe_fighting"
      })
    ).toThrow(/lowercase/);
    expect(() =>
      createDefaultItem({
        itemId: "weapon",
        itemKind: "equipment",
        equipmentType: "weapon"
      })
    ).toThrow(/trainable weapon skill/);
  });

  it("creates, retypes, resets, and commits provisional membership", () => {
    const draft = createRegistryDraft(snapshot);
    createRegistryItem(draft, {
      itemId: "new_root",
      itemKind: "ingredient"
    });
    createRegistryMonster(draft, "new_beast");
    expect(
      isPersistedRegistrySelection(draft, {
        category: "items",
        id: "new_root"
      })
    ).toBe(false);
    expect(
      draft.working.monsterLootTables.find(
        ({ monsterId }) => monsterId === "new_beast"
      )
    ).toEqual({ monsterId: "new_beast", entries: [] });

    changeProvisionalRegistryItemKind(draft, "new_root", {
      itemKind: "consumable"
    });
    expect(
      draft.working.items.find(({ itemId }) => itemId === "new_root")
    ).toMatchObject({
      itemKind: "consumable",
      consumable: { healthRestoreAmount: 1 }
    });

    resetRegistrySelection(draft, {
      category: "items",
      id: "new_root"
    });
    expect(
      draft.working.items.some(({ itemId }) => itemId === "new_root")
    ).toBe(false);

    const monster = draft.working.monsters.find(
      ({ monsterId }) => monsterId === "new_beast"
    )!;
    monster.maxHp = 5;
    touchRegistryDraft(draft);
    commitSavedRegistry(draft, draft.working);
    expect(
      isPersistedRegistrySelection(draft, {
        category: "monsters",
        id: "new_beast"
      })
    ).toBe(true);
    expect(() =>
      renameProvisionalRegistryMonster(
        draft,
        undefined,
        "new_beast",
        "renamed_beast"
      )
    ).toThrow(/immutable/);
    expect(() =>
      changeProvisionalRegistryItemKind(draft, "training_axe", {
        itemKind: "ingredient"
      })
    ).toThrow(/immutable/);
  });

  it("rewrites every provisional item and monster reference", () => {
    const draft = createRegistryDraft(snapshot);
    const item = createRegistryItem(draft, {
      itemId: "new_token",
      itemKind: "ingredient"
    });
    draft.working.monsterLootTables[0]!.entries.push({
      itemId: item.itemId,
      dropChance: 0.5,
      minQuantity: 1,
      maxQuantity: 1
    });
    draft.working.merchants[0]!.items.push({
      itemId: item.itemId,
      playerBuyPrice: 1,
      playerSellPrice: 1
    });
    draft.working.quests[0]!.acceptanceItemIds.push(item.itemId);
    draft.working.quests[0]!.revealItemRequirements.push({
      itemId: item.itemId,
      requiredQuantity: 1,
      consumeOnAcceptance: false
    });
    draft.working.quests[0]!.rewardItems.push({
      itemId: item.itemId,
      quantity: 1
    });
    expect(
      renameProvisionalRegistryItem(draft, "new_token", "renamed_token")
    ).toBe(5);
    expect(
      new Set(
        findItemReferences(draft.working, "renamed_token").map(
          ({ kind }) => kind
        )
      )
    ).toEqual(
      new Set([
        "monster_loot",
        "merchant_inventory",
        "quest_acceptance",
        "quest_reveal",
        "quest_reward"
      ])
    );

    createRegistryMonster(draft, "new_beast");
    const lairs = exampleMonsterLairs("new_beast");
    expect(
      renameProvisionalRegistryMonster(
        draft,
        lairs,
        "new_beast",
        "renamed_beast"
      )
    ).toBe(1);
    expect(lairs.lairs[0]!.locations[0]!.populations[0]!.monsterId)
      .toBe("renamed_beast");
    expect(
      draft.working.monsterLootTables.some(
        ({ monsterId }) => monsterId === "renamed_beast"
      )
    ).toBe(true);
  });

  it("blocks referenced deletion and restores saved pending members", () => {
    const draft = createRegistryDraft(snapshot);
    const itemId = draft.working.merchants[0]!.items[0]!.itemId;
    const references = registryDeletionReferences(draft, {
      category: "items",
      id: itemId
    });
    expect(references.some(({ kind }) => kind === "merchant_inventory"))
      .toBe(true);
    expect(() =>
      deleteRegistryMembership(draft, {
        category: "items",
        id: itemId
      })
    ).toThrow(/blocking reference/);

    const registryWithUnused = cloneContentRegistry(
      validateAndCanonicalizeContentRegistry(snapshot)
    );
    registryWithUnused.items.push({
      ...createDefaultItem({
        itemId: "unused_item",
        itemKind: "ingredient"
      }),
      name: "Unused item",
      description: "A deletion fixture."
    });
    const deletionDraft = createRegistryDraft(registryWithUnused);
    deleteRegistryMembership(deletionDraft, {
      category: "items",
      id: "unused_item"
    });
    expect(pendingRegistryDeletions(deletionDraft, "items")).toContainEqual(
      expect.objectContaining({
        selection: { category: "items", id: "unused_item" }
      })
    );
    expect(() =>
      createRegistryItem(deletionDraft, {
        itemId: "unused_item",
        itemKind: "ingredient"
      })
    ).toThrow(/reserved/);
    restoreRegistryMembership(deletionDraft, {
      category: "items",
      id: "unused_item"
    });
    expect(pendingRegistryDeletions(deletionDraft, "items")).toEqual([]);

    const monsterDraft = createRegistryDraft(snapshot);
    const monsterId = monsterDraft.working.monsters[0]!.monsterId;
    const lairs = exampleMonsterLairs(monsterId);
    expect(findMonsterReferences(lairs, monsterId)).toHaveLength(1);
    expect(() =>
      deleteRegistryMembership(
        monsterDraft,
        { category: "monsters", id: monsterId },
        lairs
      )
    ).toThrow(/blocking reference/);

    deleteRegistryMembership(monsterDraft, {
      category: "monsters",
      id: monsterId
    });
    expect(
      monsterDraft.working.monsterLootTables.some(
        (table) => table.monsterId === monsterId
      )
    ).toBe(false);
    restoreRegistryMembership(monsterDraft, {
      category: "monsters",
      id: monsterId
    });
    expect(
      monsterDraft.working.monsterLootTables.some(
        (table) => table.monsterId === monsterId
      )
    ).toBe(true);
  });

  it("rejects duplicate identifiers without partial draft mutation", () => {
    const draft = createRegistryDraft(snapshot);
    const before = cloneContentRegistry(draft.working);
    expect(() =>
      createRegistryItem(draft, {
        itemId: draft.working.items[0]!.itemId,
        itemKind: "ingredient"
      })
    ).toThrow(/already exists/);
    expect(draft.working).toEqual(before);
  });
});

function exampleMonsterLairs(monsterId: string): MonsterLairSnapshotV1 {
  return {
    schemaVersion: 1,
    lairs: [{
      lairId: "test_lair",
      zoneId: "zone_1",
      position: { x: 1, y: 1 },
      locations: [{
        locationId: "location_1",
        position: { x: 1, y: 1 },
        populations: [{
          populationId: "population_1",
          monsterId,
          respawnDelayMs: 10_000,
          spawnPoints: [{
            spawnPointId: "spawn_1",
            position: { x: 1, y: 1 }
          }]
        }]
      }]
    }]
  };
}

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
