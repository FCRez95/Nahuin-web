import type { GameplayMap } from "../maps/types";
import {
  assertSavedMapMatchesDraft,
  commitSavedMap,
  createMapDraft,
  isDraftDirty,
  serializeMapDraft,
  type EditableMapDraft
} from "./draft";

export class MapDraftSession {
  private readonly drafts = new Map<string, EditableMapDraft>();

  get(zoneId: string) {
    return this.drafts.get(zoneId);
  }

  addSnapshot(map: GameplayMap) {
    const existing = this.drafts.get(map.zoneId);
    if (existing) {
      return existing;
    }
    const draft = createMapDraft(map);
    this.drafts.set(map.zoneId, draft);
    return draft;
  }

  hasDirtyDrafts() {
    return [...this.drafts.values()].some(isDraftDirty);
  }

  captureDirtyMaps() {
    return [...this.drafts.values()]
      .filter(isDraftDirty)
      .map(serializeMapDraft)
      .sort((left, right) =>
        left.zoneId < right.zoneId ? -1 : left.zoneId > right.zoneId ? 1 : 0
      );
  }

  commitSavedMaps(savedMaps: readonly GameplayMap[]) {
    const pairs = this.savedDraftPairs(savedMaps);
    for (const { draft, map } of pairs) {
      commitSavedMap(draft, map);
    }
  }

  assertSavedMapsMatchDrafts(savedMaps: readonly GameplayMap[]) {
    this.savedDraftPairs(savedMaps);
  }

  private savedDraftPairs(savedMaps: readonly GameplayMap[]) {
    return savedMaps.map((map) => {
      const draft = this.drafts.get(map.zoneId);
      if (!draft) {
        throw new Error(
          `Saved map "${map.zoneId}" has no active World Builder draft.`
        );
      }
      assertSavedMapMatchesDraft(draft, map);
      return { draft, map };
    });
  }
}
