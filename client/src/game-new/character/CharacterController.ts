import type {
  CharacterSummaryResponse,
  EquipmentSlot,
  PlayerSnapshot
} from "../../shared/types";
import { GameConnection } from "../network/GameConnection";
import type { GameShell } from "../ui/GameShell";
import {
  type CharacterModalState,
  type CharacterModalTab,
  targetSlotForInventoryItem
} from "../ui/CharacterModal";
import { fetchCharacterSummary } from "./characterSummaryApi";

export type CharacterControllerOptions = {
  shell: GameShell;
  connection: GameConnection;
  getPlayer: () => PlayerSnapshot | undefined;
};

export class CharacterController {
  private activeTab: CharacterModalTab = "overview";
  private summary?: CharacterSummaryResponse;
  private selectedEquipmentSlot?: EquipmentSlot;
  private selectedInventoryItemId?: string;
  private open = false;
  private loading = false;
  private pendingAction = false;
  private error?: string;
  private requestId = 0;
  private abortController?: AbortController;
  private actionRefreshTimer?: number;

  constructor(private readonly options: CharacterControllerOptions) {
    this.options.shell.bindCharacterActions({
      onOpen: () => {
        void this.openModal();
      },
      onClose: () => {
        this.closeModal();
      },
      onSelectTab: (tab) => {
        this.activeTab = tab;
        this.render();
      },
      onSelectEquipmentSlot: (slot) => {
        this.activeTab = "equipment";
        this.selectedEquipmentSlot = slot;
        this.selectedInventoryItemId = undefined;
        this.render();
      },
      onSelectInventoryItem: (instanceId) => {
        this.activeTab = "equipment";
        this.selectedInventoryItemId = instanceId;
        this.reconcileSelectedEquipmentSlot();
        this.render();
      },
      onEquipSelected: () => {
        this.equipSelected();
      },
      onUnequipSelected: () => {
        this.unequipSelected();
      }
    });
  }

  async openModal() {
    this.open = true;
    this.summary = undefined;
    this.render();
    await this.refresh();
  }

  closeModal() {
    this.open = false;
    this.error = undefined;
    this.loading = false;
    this.pendingAction = false;
    this.abortController?.abort();
    this.render();
  }

  refreshIfOpen() {
    if (!this.open) {
      return;
    }

    void this.refresh();
  }

  destroy() {
    this.abortController?.abort();
    this.clearActionRefreshTimer();
  }

  private async refresh() {
    const player = this.options.getPlayer();
    if (!player) {
      this.error = "Enter the world before opening the character sheet.";
      this.loading = false;
      this.pendingAction = false;
      this.render();
      return;
    }

    const requestId = this.requestId + 1;
    this.requestId = requestId;
    this.abortController?.abort();
    const abortController = new AbortController();
    this.abortController = abortController;
    this.loading = true;
    this.error = undefined;
    this.render();

    try {
      const summary = await fetchCharacterSummary(player.playerId, abortController.signal);
      if (requestId !== this.requestId) {
        return;
      }

      this.summary = summary;
      this.loading = false;
      this.pendingAction = false;
      this.ensureSelectionExists();
      this.render();
    } catch (error) {
      if (abortController.signal.aborted || requestId !== this.requestId) {
        return;
      }

      this.error = error instanceof Error ? error.message : String(error);
      this.loading = false;
      this.pendingAction = false;
      this.render();
    }
  }

  private equipSelected() {
    const player = this.options.getPlayer();
    const inventoryItem = this.selectedInventoryItem();
    if (!player || !inventoryItem) {
      return;
    }

    const slot = targetSlotForInventoryItem(inventoryItem, this.selectedEquipmentSlot);
    if (!slot) {
      return;
    }

    this.pendingAction = true;
    this.options.connection.sendEquipItem(player.playerId, inventoryItem.instanceId, slot);
    this.render();
    this.scheduleActionRefresh();
  }

  private unequipSelected() {
    const player = this.options.getPlayer();
    if (!player || !this.selectedEquipmentSlot) {
      return;
    }

    this.pendingAction = true;
    this.options.connection.sendUnequipItem(player.playerId, this.selectedEquipmentSlot);
    this.render();
    this.scheduleActionRefresh();
  }

  private scheduleActionRefresh() {
    this.clearActionRefreshTimer();
    this.actionRefreshTimer = window.setTimeout(() => {
      this.actionRefreshTimer = undefined;
      this.refreshIfOpen();
    }, 250);
  }

  private clearActionRefreshTimer() {
    if (this.actionRefreshTimer) {
      window.clearTimeout(this.actionRefreshTimer);
      this.actionRefreshTimer = undefined;
    }
  }

  private render() {
    const state: CharacterModalState = {
      open: this.open,
      activeTab: this.activeTab,
      loading: this.loading,
      error: this.error,
      pendingAction: this.pendingAction,
      summary: this.summary,
      selectedEquipmentSlot: this.selectedEquipmentSlot,
      selectedInventoryItemId: this.selectedInventoryItemId
    };

    this.options.shell.setCharacterState(state);
  }

  private selectedInventoryItem() {
    if (!this.summary || !this.selectedInventoryItemId) {
      return undefined;
    }

    return this.summary.inventory.find((item) => item.instanceId === this.selectedInventoryItemId);
  }

  private reconcileSelectedEquipmentSlot() {
    const inventoryItem = this.selectedInventoryItem();
    if (!inventoryItem) {
      return;
    }

    if (
      this.selectedEquipmentSlot &&
      inventoryItem.definition.allowedSlots.includes(this.selectedEquipmentSlot)
    ) {
      return;
    }

    this.selectedEquipmentSlot = inventoryItem.definition.allowedSlots[0];
  }

  private ensureSelectionExists() {
    if (
      this.selectedInventoryItemId &&
      !this.summary?.inventory.some((item) => item.instanceId === this.selectedInventoryItemId)
    ) {
      this.selectedInventoryItemId = undefined;
    }

    this.reconcileSelectedEquipmentSlot();
  }
}
