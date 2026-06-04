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
      this.options.shell.setLootContainer(view?.payload ?? message.payload);
    }
  }

  removeContainer(message: LootContainerRemovedMessage) {
    this.options.scene.removeLootContainer(message.payload.containerId);
    if (this.selectedLootId === message.payload.containerId) {
      this.closeLoot();
    }
  }

  pickAll() {
    const player = this.options.scene.playerSnapshot();
    if (!player || !this.selectedLootId) {
      return;
    }

    this.options.connection.sendPickupLoot(player.playerId, this.selectedLootId, true);
  }

  closeLoot() {
    this.selectedLootId = undefined;
    this.options.shell.setLootContainer(undefined);
  }

  private openLoot(payload: LootContainerPayload) {
    this.selectedLootId = payload.containerId;
    this.options.shell.setLootContainer(payload);
  }
}
