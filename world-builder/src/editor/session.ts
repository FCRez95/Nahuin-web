import type { GameplayMap } from "../maps/types";
import {
  createMapDraft,
  isDraftDirty,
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
}
