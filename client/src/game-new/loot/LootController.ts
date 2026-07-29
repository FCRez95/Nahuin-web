import type {
  LootContainerMessage,
  LootContainerPayload,
  LootContainerRemovedMessage
} from "../../shared/types";
import type { SceneTap } from "../input/GameInput";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";
import type { GameShell } from "../ui/GameShell";

export type LootControllerOptions = {
  scene: GameScene;
  connection: GameConnection;
  shell: GameShell;
};

export class LootController {
  private selectedLootId?: string;
  private selectedItemInstanceId?: string;

  constructor(private readonly options: LootControllerOptions) {}

  handleSceneTap(tap: SceneTap) {
    const worldPosition = this.options.scene.screenToWorld(tap.x, tap.y);
    if (!worldPosition) {
      return false;
    }

    const loot = this.options.scene.findLootAt(worldPosition);
    if (!loot) {
      return false;
    }

    this.openLoot(loot.payload);
    return true;
  }

  applyContainer(message: LootContainerMessage) {
    const view = this.options.scene.applyLootContainer(message.payload);
    if (this.selectedLootId === message.payload.containerId) {
      const payload = view?.payload ?? message.payload;
      this.ensureSelectedItemExists(payload);
      this.options.shell.setLootContainer(payload, this.selectedItemInstanceId);
    }
  }

  removeContainer(message: LootContainerRemovedMessage) {
    this.removeContainerById(message.payload.containerId);
  }

  removeContainerById(containerId: string) {
    this.options.scene.removeLootContainer(containerId);
    if (this.selectedLootId === containerId) {
      this.closeLoot();
    }
  }

  applySnapshot(containers: LootContainerPayload[]) {
    this.options.scene.replaceLootContainers(containers);
    if (!this.selectedLootId) {
      return;
    }

    const selected = this.options.scene.lootById(this.selectedLootId);
    if (!selected) {
      this.closeLoot();
      return;
    }

    this.ensureSelectedItemExists(selected.payload);
    this.options.shell.setLootContainer(
      selected.payload,
      this.selectedItemInstanceId
    );
  }

  pickAll() {
    const player = this.options.scene.playerSnapshot();
    if (!player || !this.selectedLootId) {
      return;
    }

    this.options.connection.sendPickupLoot(player.playerId, this.selectedLootId, true);
  }

  pickSelected() {
    const player = this.options.scene.playerSnapshot();
    if (!player || !this.selectedLootId || !this.selectedItemInstanceId) {
      return;
    }

    this.options.connection.sendPickupLoot(
      player.playerId,
      this.selectedLootId,
      false,
      this.selectedItemInstanceId
    );
  }

  selectItem(itemInstanceId: string) {
    if (!this.selectedLootId) {
      return;
    }

    const loot = this.options.scene.lootById(this.selectedLootId);
    if (!loot?.payload.items.some((item) => item.instanceId === itemInstanceId)) {
      return;
    }

    this.selectedItemInstanceId = itemInstanceId;
    this.options.shell.setLootContainer(loot.payload, this.selectedItemInstanceId);
  }

  closeLoot() {
    this.selectedLootId = undefined;
    this.selectedItemInstanceId = undefined;
    this.options.shell.setLootContainer(undefined, undefined);
  }

  private openLoot(payload: LootContainerPayload) {
    this.selectedLootId = payload.containerId;
    this.selectedItemInstanceId = undefined;
    this.options.shell.setLootContainer(payload, this.selectedItemInstanceId);
  }

  private ensureSelectedItemExists(payload: LootContainerPayload) {
    if (
      this.selectedItemInstanceId &&
      !payload.items.some((item) => item.instanceId === this.selectedItemInstanceId)
    ) {
      this.selectedItemInstanceId = undefined;
    }
  }
}
