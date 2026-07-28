import type { LootContainerPayload } from "../../shared/types";

export function validateLootSnapshot(containers: LootContainerPayload[]) {
  const containerIds = new Set<string>();
  for (const container of containers) {
    if (containerIds.has(container.containerId)) {
      throw new Error(`duplicate loot container id: ${container.containerId}`);
    }
    containerIds.add(container.containerId);
  }
}
