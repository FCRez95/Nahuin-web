export type PersistedDraftDirtyState = {
  maps: boolean;
  registry: boolean;
  npcPlacements: boolean;
  monsterLairs: boolean;
};

export type BundleExportAvailability = {
  complete: boolean;
  legacy: boolean;
};

export function bundleExportAvailability(
  dirty: PersistedDraftDirtyState,
  busy: boolean
): BundleExportAvailability {
  return {
    complete:
      !busy &&
      !dirty.maps &&
      !dirty.registry &&
      !dirty.npcPlacements &&
      !dirty.monsterLairs,
    legacy: !busy && !dirty.maps
  };
}
