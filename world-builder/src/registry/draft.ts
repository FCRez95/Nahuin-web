import {
  canonicalizeContentRegistry,
  cloneContentRegistry
} from "./canonicalizeRegistry";
import {
  validateAndCanonicalizeContentRegistry,
  validateContentRegistry
} from "./validateRegistry";
import type {
  ActionDialogueDefinition,
  ContentRegistryV1,
  DialogueDefinition,
  RegistrySelection,
  RegistryValidationIssue
} from "./types";

export type RegistryDraft = {
  baseline: ContentRegistryV1;
  working: ContentRegistryV1;
  issues: RegistryValidationIssue[];
  revision: number;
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
  const owned = ownedRecords(draft.baseline, selection);
  replaceOwnedRecords(draft.working, draft.baseline, owned);
  touchRegistryDraft(draft);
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
