import {
  canonicalizeContentRegistry,
  cloneContentRegistry
} from "./canonicalizeRegistry";
import {
  validateAndCanonicalizeContentRegistry,
  validateContentRegistry
} from "./validateRegistry";
import {
  assertRegistryIdentifier,
  changeItemKindDefinition,
  createDefaultItem,
  createDefaultMonster,
  findItemReferences,
  findMonsterReferences,
  rewriteItemReferences,
  rewriteMonsterLairReferences,
  type ItemCreationInput,
  type ItemKindChangeInput,
  type RegistryContentReference
} from "./membership";
import type {
  ActionDialogueDefinition,
  ContentRegistryV1,
  DialogueDefinition,
  RegistrySelection,
  RegistryValidationIssue
} from "./types";
import type { MonsterLairSnapshotV1 } from "../world/types";

export type RegistryDraft = {
  baseline: ContentRegistryV1;
  working: ContentRegistryV1;
  issues: RegistryValidationIssue[];
  revision: number;
};

export type RegistryPendingDeletion = {
  selection: Extract<
    RegistrySelection,
    { category: "items" | "monsters" }
  >;
  displayName: string;
};

type OwnedRecords = {
  npcs: Set<string>;
  items: Set<string>;
  monsters: Set<string>;
  monsterLootTables: Set<string>;
  quests: Set<string>;
  dialogues: Set<string>;
  dialogueSets: Set<string>;
  questDialogueGroups: Set<string>;
  informationDialogues: Set<string>;
  actionDialogues: Set<string>;
  merchants: Set<string>;
};

export function createRegistryDraft(input: unknown): RegistryDraft {
  const registry = validateAndCanonicalizeContentRegistry(input);
  return {
    baseline: cloneContentRegistry(registry),
    working: cloneContentRegistry(registry),
    issues: [],
    revision: 0
  };
}

export function touchRegistryDraft(draft: RegistryDraft) {
  draft.issues = validateContentRegistry(draft.working);
  draft.revision++;
}

export function isRegistryDraftDirty(draft: RegistryDraft | undefined) {
  return draft
    ? comparableRegistry(draft.working) !== comparableRegistry(draft.baseline)
    : false;
}

export function isRegistrySelectionDirty(
  draft: RegistryDraft,
  selection: RegistrySelection
) {
  const owned = ownedRecords(draft.baseline, selection);
  return (
    JSON.stringify(selectOwned(draft.working, owned)) !==
    JSON.stringify(selectOwned(draft.baseline, owned))
  );
}

export function selectionValidationIssues(
  draft: RegistryDraft,
  selection: RegistrySelection
) {
  const owner = `${selection.category}:${selection.id}`;
  if (selection.category === "items" || selection.category === "monsters") {
    return draft.issues.filter((entry) => entry.owner === owner);
  }
  const owned = ownedRecords(draft.baseline, selection);
  return draft.issues.filter((entry) => {
    if (entry.owner === owner) {
      return true;
    }
    return pathTouchesOwned(entry.path, owned);
  });
}

export function resetRegistrySelection(
  draft: RegistryDraft,
  selection: RegistrySelection
) {
  if (selection.category === "items") {
    resetItem(draft, selection.id);
    touchRegistryDraft(draft);
    return;
  }
  if (selection.category === "monsters") {
    resetMonster(draft, selection.id);
    touchRegistryDraft(draft);
    return;
  }
  const owned = ownedRecords(draft.baseline, selection);
  replaceOwnedRecords(draft.working, draft.baseline, owned);
  touchRegistryDraft(draft);
}

export function createRegistryItem(
  draft: RegistryDraft,
  input: ItemCreationInput
) {
  assertAvailableMembershipId(draft, "items", input.itemId);
  const item = createDefaultItem(input);
  draft.working.items.push(item);
  touchRegistryDraft(draft);
  return structuredClone(item);
}

export function createRegistryMonster(
  draft: RegistryDraft,
  monsterId: string
) {
  assertAvailableMembershipId(draft, "monsters", monsterId);
  const monster = createDefaultMonster(monsterId);
  draft.working.monsters.push(monster);
  draft.working.monsterLootTables.push({ monsterId, entries: [] });
  touchRegistryDraft(draft);
  return structuredClone(monster);
}

export function isPersistedRegistrySelection(
  draft: RegistryDraft,
  selection: RegistrySelection
) {
  if (selection.category === "items") {
    return draft.baseline.items.some(({ itemId }) => itemId === selection.id);
  }
  if (selection.category === "monsters") {
    return draft.baseline.monsters.some(
      ({ monsterId }) => monsterId === selection.id
    );
  }
  return true;
}

export function renameProvisionalRegistryItem(
  draft: RegistryDraft,
  itemId: string,
  nextItemId: string
) {
  if (
    isPersistedRegistrySelection(draft, {
      category: "items",
      id: itemId
    })
  ) {
    throw new Error("Saved item IDs are immutable.");
  }
  assertAvailableMembershipId(draft, "items", nextItemId, itemId);
  const item = draft.working.items.find((entry) => entry.itemId === itemId);
  if (!item) throw new Error(`Unknown item "${itemId}".`);
  item.itemId = nextItemId;
  const rewritten = rewriteItemReferences(
    draft.working,
    itemId,
    nextItemId
  );
  touchRegistryDraft(draft);
  return rewritten;
}

export function renameProvisionalRegistryMonster(
  draft: RegistryDraft,
  monsterLairs: MonsterLairSnapshotV1 | undefined,
  monsterId: string,
  nextMonsterId: string
) {
  if (
    isPersistedRegistrySelection(draft, {
      category: "monsters",
      id: monsterId
    })
  ) {
    throw new Error("Saved monster IDs are immutable.");
  }
  assertAvailableMembershipId(draft, "monsters", nextMonsterId, monsterId);
  const monster = draft.working.monsters.find(
    (entry) => entry.monsterId === monsterId
  );
  const lootTable = draft.working.monsterLootTables.find(
    (entry) => entry.monsterId === monsterId
  );
  if (!monster || !lootTable) {
    throw new Error(`Unknown monster "${monsterId}".`);
  }
  monster.monsterId = nextMonsterId;
  lootTable.monsterId = nextMonsterId;
  const rewritten = rewriteMonsterLairReferences(
    monsterLairs,
    monsterId,
    nextMonsterId
  );
  touchRegistryDraft(draft);
  return rewritten;
}

export function changeProvisionalRegistryItemKind(
  draft: RegistryDraft,
  itemId: string,
  input: ItemKindChangeInput
) {
  if (
    isPersistedRegistrySelection(draft, {
      category: "items",
      id: itemId
    })
  ) {
    throw new Error("Saved item kinds are immutable.");
  }
  const index = draft.working.items.findIndex(
    (entry) => entry.itemId === itemId
  );
  if (index < 0) throw new Error(`Unknown item "${itemId}".`);
  draft.working.items[index] = changeItemKindDefinition(
    draft.working.items[index]!,
    input
  );
  touchRegistryDraft(draft);
  return structuredClone(draft.working.items[index]!);
}

export function registryDeletionReferences(
  draft: RegistryDraft,
  selection: Extract<
    RegistrySelection,
    { category: "items" | "monsters" }
  >,
  monsterLairs?: MonsterLairSnapshotV1
) {
  return selection.category === "items"
    ? findItemReferences(draft.working, selection.id)
    : findMonsterReferences(monsterLairs, selection.id);
}

export function deleteRegistryMembership(
  draft: RegistryDraft,
  selection: Extract<
    RegistrySelection,
    { category: "items" | "monsters" }
  >,
  monsterLairs?: MonsterLairSnapshotV1
) {
  const references = registryDeletionReferences(
    draft,
    selection,
    monsterLairs
  );
  if (references.length > 0) {
    throw new RegistryMembershipReferenceError(selection, references);
  }
  if (selection.category === "items") {
    const length = draft.working.items.length;
    draft.working.items = draft.working.items.filter(
      ({ itemId }) => itemId !== selection.id
    );
    if (draft.working.items.length === length) {
      throw new Error(`Unknown item "${selection.id}".`);
    }
  } else {
    const length = draft.working.monsters.length;
    draft.working.monsters = draft.working.monsters.filter(
      ({ monsterId }) => monsterId !== selection.id
    );
    if (draft.working.monsters.length === length) {
      throw new Error(`Unknown monster "${selection.id}".`);
    }
    draft.working.monsterLootTables =
      draft.working.monsterLootTables.filter(
        ({ monsterId }) => monsterId !== selection.id
      );
  }
  touchRegistryDraft(draft);
}

export function pendingRegistryDeletions(
  draft: RegistryDraft,
  category: "items" | "monsters"
): RegistryPendingDeletion[] {
  if (category === "items") {
    const working = new Set(draft.working.items.map(({ itemId }) => itemId));
    return draft.baseline.items
      .filter(({ itemId }) => !working.has(itemId))
      .map((item) => ({
        selection: { category: "items" as const, id: item.itemId },
        displayName: item.name || item.itemId
      }));
  }
  const working = new Set(
    draft.working.monsters.map(({ monsterId }) => monsterId)
  );
  return draft.baseline.monsters
    .filter(({ monsterId }) => !working.has(monsterId))
    .map((monster) => ({
      selection: { category: "monsters" as const, id: monster.monsterId },
      displayName: monster.monsterId
    }));
}

export function restoreRegistryMembership(
  draft: RegistryDraft,
  selection: Extract<
    RegistrySelection,
    { category: "items" | "monsters" }
  >
) {
  if (selection.category === "items") {
    const item = draft.baseline.items.find(
      ({ itemId }) => itemId === selection.id
    );
    if (!item) throw new Error(`Item "${selection.id}" is not pending deletion.`);
    if (draft.working.items.some(({ itemId }) => itemId === selection.id)) {
      throw new Error(`Item "${selection.id}" is already present.`);
    }
    draft.working.items.push(structuredClone(item));
  } else {
    const monster = draft.baseline.monsters.find(
      ({ monsterId }) => monsterId === selection.id
    );
    const table = draft.baseline.monsterLootTables.find(
      ({ monsterId }) => monsterId === selection.id
    );
    if (!monster || !table) {
      throw new Error(`Monster "${selection.id}" is not pending deletion.`);
    }
    if (
      draft.working.monsters.some(
        ({ monsterId }) => monsterId === selection.id
      )
    ) {
      throw new Error(`Monster "${selection.id}" is already present.`);
    }
    draft.working.monsters.push(structuredClone(monster));
    draft.working.monsterLootTables.push(structuredClone(table));
  }
  draft.working = canonicalizeContentRegistry(draft.working);
  touchRegistryDraft(draft);
}

export class RegistryMembershipReferenceError extends Error {
  constructor(
    readonly selection: Extract<
      RegistrySelection,
      { category: "items" | "monsters" }
    >,
    readonly references: readonly RegistryContentReference[]
  ) {
    super(
      `${selection.category === "items" ? "Item" : "Monster"} ` +
        `"${selection.id}" has ${references.length} blocking ` +
        `${references.length === 1 ? "reference" : "references"}.`
    );
  }
}

export function serializeRegistryDraft(draft: RegistryDraft) {
  if (draft.issues.length > 0) {
    throw new Error(
      `Registry draft contains ${draft.issues.length} validation ${
        draft.issues.length === 1 ? "issue" : "issues"
      }.`
    );
  }
  return canonicalizeContentRegistry(draft.working);
}

export function commitSavedRegistry(
  draft: RegistryDraft,
  savedInput: unknown
) {
  const saved = assertSavedRegistryMatchesDraft(draft, savedInput);
  draft.baseline = cloneContentRegistry(saved);
  draft.working = cloneContentRegistry(saved);
  draft.issues = [];
  draft.revision++;
}

export function assertSavedRegistryMatchesDraft(
  draft: RegistryDraft,
  savedInput: unknown
) {
  const saved = validateAndCanonicalizeContentRegistry(
    savedInput,
    draft.baseline
  );
  const working = serializeRegistryDraft(draft);
  if (comparableRegistry(saved) !== comparableRegistry(working)) {
    throw new Error(
      "Saved registry response does not match the submitted registry draft."
    );
  }
  return saved;
}

export function suggestNestedId(
  prefix: string,
  noun: string,
  existingIds: readonly string[]
) {
  const base = `${slug(prefix)}_${slug(noun)}`.replace(/^_+|_+$/g, "");
  const ids = new Set(existingIds);
  if (!ids.has(base)) {
    return base;
  }
  let suffix = 2;
  while (ids.has(`${base}_${suffix}`)) {
    suffix++;
  }
  return `${base}_${suffix}`;
}

export function moveDialoguePage(
  dialogue: DialogueDefinition | ActionDialogueDefinition,
  fromIndex: number,
  toIndex: number
) {
  assertPageIndex(dialogue.pages.length, fromIndex);
  assertPageIndex(dialogue.pages.length, toIndex);
  if (fromIndex === toIndex) {
    return;
  }
  const oldOrder = dialogue.pages.map((_, index) => index);
  const pages = dialogue.pages as Array<
    DialogueDefinition["pages"][number] | ActionDialogueDefinition["pages"][number]
  >;
  const [movedPage] = pages.splice(fromIndex, 1);
  pages.splice(toIndex, 0, movedPage);
  const [movedIndex] = oldOrder.splice(fromIndex, 1);
  oldOrder.splice(toIndex, 0, movedIndex);
  const oldToNew = new Map<number, number>();
  oldOrder.forEach((oldIndex, newIndex) => oldToNew.set(oldIndex, newIndex));
  rewritePageReferences(dialogue, (oldIndex) => oldToNew.get(oldIndex)!);
}

export function removeDialoguePage(
  dialogue: DialogueDefinition | ActionDialogueDefinition,
  pageIndex: number
) {
  assertPageIndex(dialogue.pages.length, pageIndex);
  if (dialogue.pages.length === 1) {
    throw new Error("A dialogue must keep at least one page.");
  }
  if (referencedPageIndices(dialogue).has(pageIndex)) {
    throw new Error(
      `Page ${pageIndex + 1} is referenced by a choice. Redirect that choice before deleting the page.`
    );
  }
  dialogue.pages.splice(pageIndex, 1);
  rewritePageReferences(dialogue, (oldIndex) =>
    oldIndex > pageIndex ? oldIndex - 1 : oldIndex
  );
}

export function referencedPageIndices(
  dialogue: DialogueDefinition | ActionDialogueDefinition
) {
  const references = new Set<number>();
  for (const page of dialogue.pages) {
    for (const choice of page.choices) {
      const action = choice.action;
      if (action && action.successPageIndex !== null) {
        references.add(action.successPageIndex);
      }
      if (choice.navigation) {
        references.add(choice.navigation.nextPageIndex);
      }
    }
  }
  return references;
}

export function ownedRecords(
  registry: ContentRegistryV1,
  selection: RegistrySelection
): OwnedRecords {
  const owned = emptyOwnedRecords();
  if (selection.category === "items") {
    owned.items.add(selection.id);
    return owned;
  }
  if (selection.category === "monsters") {
    owned.monsters.add(selection.id);
    owned.monsterLootTables.add(selection.id);
    return owned;
  }

  owned.npcs.add(selection.id);
  const npc = registry.npcs.find((entry) => entry.npcId === selection.id);
  if (!npc) {
    return owned;
  }
  if (npc.interactionType === "information_dialogue") {
    owned.informationDialogues.add(npc.interactionContentId);
    return owned;
  }
  if (npc.interactionType === "action_dialogue") {
    owned.actionDialogues.add(npc.interactionContentId);
    return owned;
  }
  if (npc.interactionType === "merchant") {
    owned.merchants.add(npc.interactionContentId);
    return owned;
  }

  const group = registry.questDialogueGroups.find(
    (entry) => entry.id === npc.interactionContentId
  );
  if (!group) {
    return owned;
  }
  owned.questDialogueGroups.add(group.id);
  for (const dialogueId of [
    group.offerDialogueId,
    group.allCompletedDialogueId,
    group.unavailableDialogueId
  ]) {
    if (dialogueId) owned.dialogues.add(dialogueId);
  }
  for (const setId of group.lessonSetIds) {
    owned.dialogueSets.add(setId);
    const set = registry.dialogueSets.find((entry) => entry.id === setId);
    if (!set) continue;
    owned.quests.add(set.questId);
    for (const dialogueId of [
      set.offerDialogueId,
      set.activeDialogueId,
      set.readyDialogueId,
      set.completedDialogueId
    ]) {
      owned.dialogues.add(dialogueId);
    }
  }
  return owned;
}

function replaceOwnedRecords(
  target: ContentRegistryV1,
  source: ContentRegistryV1,
  owned: OwnedRecords
) {
  for (const key of Object.keys(owned) as Array<keyof OwnedRecords>) {
    const ids = owned[key];
    if (ids.size === 0) continue;
    const idKey = idKeyFor(key);
    const sourceById = new Map(
      (source[key] as unknown as Record<string, unknown>[]).map((entry) => [
        String(entry[idKey]),
        entry
      ])
    );
    target[key] = (target[key] as any[]).map((entry) => {
      const id = String((entry as Record<string, unknown>)[idKey]);
      return ids.has(id)
        ? structuredClone(sourceById.get(id))
        : entry;
    }) as never;
  }
}

function selectOwned(registry: ContentRegistryV1, owned: OwnedRecords) {
  const selected: Record<string, unknown[]> = {};
  for (const key of Object.keys(owned) as Array<keyof OwnedRecords>) {
    const ids = owned[key];
    if (ids.size === 0) continue;
    const idKey = idKeyFor(key);
    selected[key] = (registry[key] as unknown as Record<string, unknown>[])
      .filter((entry) => ids.has(String(entry[idKey])))
      .map((entry) => structuredClone(entry));
  }
  return selected;
}

function pathTouchesOwned(path: string, owned: OwnedRecords) {
  for (const key of Object.keys(owned) as Array<keyof OwnedRecords>) {
    if (owned[key].size > 0 && path.startsWith(key)) {
      return true;
    }
  }
  return false;
}

function comparableRegistry(registry: ContentRegistryV1) {
  return JSON.stringify(canonicalizeContentRegistry(registry));
}

function assertAvailableMembershipId(
  draft: RegistryDraft,
  category: "items" | "monsters",
  id: string,
  currentId?: string
) {
  assertRegistryIdentifier(
    id,
    category === "items" ? "Item ID" : "Monster ID"
  );
  const ids =
    category === "items"
      ? [
          ...draft.baseline.items.map(({ itemId }) => itemId),
          ...draft.working.items.map(({ itemId }) => itemId)
        ]
      : [
          ...draft.baseline.monsters.map(({ monsterId }) => monsterId),
          ...draft.working.monsters.map(({ monsterId }) => monsterId)
        ];
  if (ids.some((candidate) => candidate === id && candidate !== currentId)) {
    throw new Error(
      `${category === "items" ? "Item" : "Monster"} ID "${id}" already exists or is reserved by a pending deletion.`
    );
  }
}

function resetItem(draft: RegistryDraft, itemId: string) {
  const baseline = draft.baseline.items.find(
    (item) => item.itemId === itemId
  );
  draft.working.items = draft.working.items.filter(
    (item) => item.itemId !== itemId
  );
  if (baseline) draft.working.items.push(structuredClone(baseline));
  draft.working = canonicalizeContentRegistry(draft.working);
}

function resetMonster(draft: RegistryDraft, monsterId: string) {
  const baselineMonster = draft.baseline.monsters.find(
    (monster) => monster.monsterId === monsterId
  );
  const baselineLoot = draft.baseline.monsterLootTables.find(
    (table) => table.monsterId === monsterId
  );
  draft.working.monsters = draft.working.monsters.filter(
    (monster) => monster.monsterId !== monsterId
  );
  draft.working.monsterLootTables =
    draft.working.monsterLootTables.filter(
      (table) => table.monsterId !== monsterId
    );
  if (baselineMonster) {
    draft.working.monsters.push(structuredClone(baselineMonster));
  }
  if (baselineLoot) {
    draft.working.monsterLootTables.push(structuredClone(baselineLoot));
  }
  draft.working = canonicalizeContentRegistry(draft.working);
}

function emptyOwnedRecords(): OwnedRecords {
  return {
    npcs: new Set(),
    items: new Set(),
    monsters: new Set(),
    monsterLootTables: new Set(),
    quests: new Set(),
    dialogues: new Set(),
    dialogueSets: new Set(),
    questDialogueGroups: new Set(),
    informationDialogues: new Set(),
    actionDialogues: new Set(),
    merchants: new Set()
  };
}

function idKeyFor(key: keyof OwnedRecords) {
  if (key === "npcs") return "npcId";
  if (key === "items") return "itemId";
  if (key === "monsters" || key === "monsterLootTables") return "monsterId";
  if (key === "quests") return "questId";
  return "id";
}

function rewritePageReferences(
  dialogue: DialogueDefinition | ActionDialogueDefinition,
  rewrite: (oldIndex: number) => number
) {
  for (const page of dialogue.pages) {
    for (const choice of page.choices) {
      const action = choice.action;
      if (action && action.successPageIndex !== null) {
        action.successPageIndex = rewrite(action.successPageIndex);
      }
      if (choice.navigation) {
        choice.navigation.nextPageIndex = rewrite(
          choice.navigation.nextPageIndex
        );
      }
    }
  }
}

function assertPageIndex(pageCount: number, index: number) {
  if (!Number.isInteger(index) || index < 0 || index >= pageCount) {
    throw new Error(`Page index ${index} is outside the dialogue.`);
  }
}

function slug(value: string) {
  return value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "");
}
