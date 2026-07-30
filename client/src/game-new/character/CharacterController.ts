import type {
  CharacterSummaryResponse,
  EquipmentSlot,
  ItemAction,
  ItemActionFailedMessage,
  ItemActionSucceededMessage,
  MagicMarkSummary,
} from "../../shared/types";
import {
  aimsForPath,
  extraEffectsForPath,
  MAGIC_TIER_AIM,
  MAGIC_TIER_EXTRA_EFFECT,
  specializationsForElement
} from "../magic/magicCatalog";
import { GameConnection } from "../network/GameConnection";
import type { GameShell } from "../ui/GameShell";
import {
  type CharacterModalState,
  type CharacterModalTab,
  targetSlotForInventoryItem
} from "../ui/CharacterModal";
import type { CharacterSummaryLoader } from "./characterSummaryApi";

export type CharacterControllerOptions = {
  shell: Pick<GameShell, "bindCharacterActions" | "setCharacterState">;
  connection: Pick<
    GameConnection,
    "sendPerformItemAction" | "sendSpendMagicSpecializationPoint"
  >;
  getPlayer: () => { playerId: string } | undefined;
  loadCharacterSummary: CharacterSummaryLoader;
  clock?: CharacterItemActionClock;
};

export type CharacterItemActionClock = {
  setTimeout(callback: () => void, delayMs: number): unknown;
  clearTimeout(handle: unknown): void;
};

type ItemActionRequest =
  | { action: "equip"; inventoryItemId: string; equipmentSlot: EquipmentSlot }
  | { action: "unequip"; equipmentSlot: EquipmentSlot }
  | { action: "use"; inventoryItemId: string };

type PendingItemAction = {
  requestId: string;
  action: ItemAction;
  inventoryItemId?: string;
  equipmentSlot?: EquipmentSlot;
  generation: number;
  timer: unknown;
};

export const CHARACTER_ITEM_ACTION_TIMEOUT_MS = 10_000;

export class CharacterController {
  private activeTab: CharacterModalTab = "overview";
  private summary?: CharacterSummaryResponse;
  private selectedEquipmentSlot?: EquipmentSlot;
  private selectedInventoryItemId?: string;
  private selectedMagicCrystalMarkId?: string;
  private selectedMagicSpecializationMarkId?: string;
  private selectedMagicAimMarkId?: string;
  private selectedMagicExtraEffectMarkId?: string;
  private magicActionError?: string;
  private open = false;
  private loading = false;
  private pendingMagicAction = false;
  private pendingItemAction?: PendingItemAction;
  private itemActionStatus?: string;
  private itemActionStatusTone: "default" | "error" = "default";
  private error?: string;
  private requestId = 0;
  private itemActionRequestSequence = 0;
  private itemActionGeneration = 0;
  private readonly itemActionRequestGenerations = new Map<string, number>();
  private abortController?: AbortController;
  private readonly clock: CharacterItemActionClock;

  constructor(private readonly options: CharacterControllerOptions) {
    this.clock = options.clock ?? {
      setTimeout: (callback, delayMs) => window.setTimeout(callback, delayMs),
      clearTimeout: (handle) => window.clearTimeout(handle as number)
    };
    this.options.shell.bindCharacterActions({
      onOpen: () => {
        void this.openModal();
      },
      onClose: () => {
        this.closeModal();
      },
      onSelectTab: (tab) => {
        this.activeTab = tab;
        if (tab === "magic-marks") {
          this.ensureMagicSelectionExists();
        }
        this.render();
      },
      onSelectEquipmentSlot: (slot) => {
        this.activeTab = "items";
        this.selectedEquipmentSlot = slot;
        this.selectedInventoryItemId = undefined;
        this.clearItemActionStatus();
        this.render();
      },
      onSelectInventoryItem: (instanceId) => {
        this.activeTab = "items";
        this.selectedInventoryItemId = instanceId;
        this.reconcileSelectedEquipmentSlot();
        this.clearItemActionStatus();
        this.render();
      },
      onSelectMagicCrystalMark: (markId) => {
        this.activeTab = "magic-marks";
        this.selectMagicCrystalMark(markId);
        this.render();
      },
      onSelectMagicSpecializationMark: (markId) => {
        this.activeTab = "magic-marks";
        this.selectMagicSpecializationMark(markId);
        this.render();
      },
      onSelectMagicAimMark: (markId) => {
        this.activeTab = "magic-marks";
        this.selectMagicAimMark(markId);
        this.render();
      },
      onSelectMagicExtraEffectMark: (markId) => {
        this.activeTab = "magic-marks";
        this.selectMagicExtraEffectMark(markId);
        this.render();
      },
      onSpendMagicSpecializationPoint: () => {
        this.spendMagicSpecializationPoint();
      },
      onEquipSelected: () => {
        this.equipSelected();
      },
      onUnequipSelected: () => {
        this.unequipSelected();
      },
      onUseSelected: () => {
        this.useSelected();
      }
    });
  }

  async openModal() {
    this.open = true;
    this.summary = undefined;
    this.magicActionError = undefined;
    this.clearItemActionStatus();
    this.render();
    await this.refresh();
  }

  closeModal() {
    this.open = false;
    this.error = undefined;
    this.magicActionError = undefined;
    this.loading = false;
    this.pendingMagicAction = false;
    this.itemActionGeneration++;
    this.clearPendingItemAction();
    this.itemActionRequestGenerations.clear();
    this.abortController?.abort();
    this.render();
  }

  refreshIfOpen() {
    if (!this.open) {
      return;
    }

    void this.refresh();
  }

  applyMagicSpecializationPointSpendFailed(reason: string) {
    this.pendingMagicAction = false;
    this.magicActionError = reason || "Could not spend specialization point";
    this.render();
  }

  applyItemActionSucceeded(message: ItemActionSucceededMessage) {
    const responseGeneration = this.itemActionRequestGenerations.get(message.payload.requestId);
    if (
      responseGeneration === undefined ||
      responseGeneration !== this.itemActionGeneration ||
      !this.open ||
      message.payload.summary.playerId !== this.options.getPlayer()?.playerId
    ) {
      this.itemActionRequestGenerations.delete(message.payload.requestId);
      return;
    }

    const pending = this.pendingItemAction;
    if (
      pending &&
      (pending.requestId !== message.payload.requestId ||
        pending.action !== message.payload.action)
    ) {
      this.itemActionRequestGenerations.delete(message.payload.requestId);
      return;
    }
    if (pending) {
      this.clearPendingItemAction();
    }
    this.itemActionRequestGenerations.delete(message.payload.requestId);
    this.summary = message.payload.summary;
    this.loading = false;
    this.error = undefined;
    this.itemActionStatus = itemActionSuccessMessage(message);
    this.itemActionStatusTone = "default";
    this.ensureSelectionExists();
    this.render();
  }

  applyItemActionFailed(message: ItemActionFailedMessage) {
    const pending = this.pendingItemAction;
    if (
      !pending ||
      pending.generation !== this.itemActionGeneration ||
      pending.requestId !== message.payload.requestId ||
      pending.action !== message.payload.action
    ) {
      return;
    }

    this.clearPendingItemAction();
    this.itemActionRequestGenerations.delete(message.payload.requestId);
    this.itemActionStatus = itemActionFailureMessage(message);
    this.itemActionStatusTone = "error";
    this.render();
  }

  destroy() {
    this.abortController?.abort();
    this.itemActionGeneration++;
    this.clearPendingItemAction();
    this.itemActionRequestGenerations.clear();
  }

  private async refresh(settleMagicAction = true) {
    const player = this.options.getPlayer();
    if (!player) {
      this.error = "Enter the world before opening the character sheet.";
      this.loading = false;
      if (settleMagicAction) {
        this.pendingMagicAction = false;
      }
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
      const summary = await this.options.loadCharacterSummary(player.playerId, abortController.signal);
      if (requestId !== this.requestId) {
        return;
      }

      this.summary = summary;
      this.loading = false;
      if (settleMagicAction) {
        this.pendingMagicAction = false;
      }
      this.magicActionError = undefined;
      this.ensureSelectionExists();
      this.render();
    } catch (error) {
      if (abortController.signal.aborted || requestId !== this.requestId) {
        return;
      }

      this.error = error instanceof Error ? error.message : String(error);
      this.loading = false;
      if (settleMagicAction) {
        this.pendingMagicAction = false;
      }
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

    this.beginItemAction({
      action: "equip",
      inventoryItemId: inventoryItem.instanceId,
      equipmentSlot: slot
    });
  }

  private unequipSelected() {
    const player = this.options.getPlayer();
    if (!player || !this.selectedEquipmentSlot) {
      return;
    }

    this.beginItemAction({
      action: "unequip",
      equipmentSlot: this.selectedEquipmentSlot
    });
  }

  private useSelected() {
    const player = this.options.getPlayer();
    const inventoryItem = this.selectedInventoryItem();
    if (!player || !inventoryItem || inventoryItem.definition.itemKind !== "consumable") {
      return;
    }
    this.beginItemAction({
      action: "use",
      inventoryItemId: inventoryItem.instanceId
    });
  }

  private spendMagicSpecializationPoint() {
    if (
      this.pendingMagicAction ||
      !this.selectedMagicCrystalMarkId ||
      !this.selectedMagicSpecializationMarkId
    ) {
      return;
    }

    this.pendingMagicAction = true;
    this.magicActionError = undefined;
    this.options.connection.sendSpendMagicSpecializationPoint(
      this.selectedMagicCrystalMarkId,
      this.selectedMagicSpecializationMarkId
    );
    this.render();
  }

  private beginItemAction(request: ItemActionRequest) {
    if (this.pendingItemAction) {
      return;
    }
    this.itemActionRequestGenerations.clear();
    const requestId = `item-action-${++this.itemActionRequestSequence}`;
    const generation = this.itemActionGeneration;
    const timer = this.clock.setTimeout(() => {
      const pending = this.pendingItemAction;
      if (
        !pending ||
        pending.requestId !== requestId ||
        pending.generation !== generation
      ) {
        return;
      }
      this.pendingItemAction = undefined;
      this.itemActionStatus = "Item action was not confirmed. Refreshing character data.";
      this.itemActionStatusTone = "error";
      this.render();
      void this.refresh(false);
    }, CHARACTER_ITEM_ACTION_TIMEOUT_MS);
    this.pendingItemAction = {
      requestId,
      action: request.action,
      inventoryItemId: "inventoryItemId" in request ? request.inventoryItemId : undefined,
      equipmentSlot: "equipmentSlot" in request ? request.equipmentSlot : undefined,
      generation,
      timer
    };
    this.itemActionRequestGenerations.set(requestId, generation);
    this.clearItemActionStatus();
    this.render();

    if (!this.options.connection.sendPerformItemAction(requestId, request)) {
      this.clearPendingItemAction();
      this.itemActionRequestGenerations.delete(requestId);
      this.itemActionStatus = "Could not send the item action.";
      this.itemActionStatusTone = "error";
      this.render();
    }
  }

  private clearPendingItemAction() {
    const pending = this.pendingItemAction;
    if (!pending) {
      return;
    }
    this.pendingItemAction = undefined;
    this.clock.clearTimeout(pending.timer);
  }

  private clearItemActionStatus() {
    this.itemActionStatus = undefined;
    this.itemActionStatusTone = "default";
  }

  private render() {
    const state: CharacterModalState = {
      open: this.open,
      activeTab: this.activeTab,
      loading: this.loading,
      error: this.error,
      pendingMagicAction: this.pendingMagicAction,
      itemActionPending: Boolean(this.pendingItemAction),
      itemActionStatus: this.itemActionStatus,
      itemActionStatusTone: this.itemActionStatusTone,
      summary: this.summary,
      selectedEquipmentSlot: this.selectedEquipmentSlot,
      selectedInventoryItemId: this.selectedInventoryItemId,
      selectedMagicCrystalMarkId: this.selectedMagicCrystalMarkId,
      selectedMagicSpecializationMarkId: this.selectedMagicSpecializationMarkId,
      selectedMagicAimMarkId: this.selectedMagicAimMarkId,
      selectedMagicExtraEffectMarkId: this.selectedMagicExtraEffectMarkId,
      magicActionError: this.magicActionError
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

    const definition = inventoryItem.definition;
    if (definition.itemKind !== "equipment" || !definition.equipment) {
      this.selectedEquipmentSlot = undefined;
      return;
    }

    if (
      this.selectedEquipmentSlot &&
      definition.equipment.allowedSlots.includes(this.selectedEquipmentSlot)
    ) {
      return;
    }

    this.selectedEquipmentSlot = definition.equipment.allowedSlots[0];
  }

  private selectMagicCrystalMark(markId: string) {
    const ownsMark = this.summary?.magic.ownedElements.some((mark) => mark.markId === markId);
    if (!ownsMark) {
      return;
    }

    this.magicActionError = undefined;
    this.selectedMagicCrystalMarkId = markId;
    this.selectedMagicSpecializationMarkId = this.firstMagicPathForCrystal(markId)
      ?.specialization.markId;
    this.selectedMagicAimMarkId = this.firstSelectableMagicAimMarkId();
    this.selectedMagicExtraEffectMarkId = this.firstSelectableMagicExtraEffectMarkId();
  }

  private selectMagicSpecializationMark(markId: string) {
    if (!this.canSelectMagicSpecializationMark(markId)) {
      return;
    }

    this.magicActionError = undefined;
    this.selectedMagicSpecializationMarkId = markId;
    this.selectedMagicAimMarkId = this.firstSelectableMagicAimMarkId();
    this.selectedMagicExtraEffectMarkId = this.firstSelectableMagicExtraEffectMarkId();
  }

  private selectMagicAimMark(markId: string) {
    if (!this.canSelectMagicAimMark(markId)) {
      return;
    }

    this.magicActionError = undefined;
    this.selectedMagicAimMarkId = markId;
    this.selectedMagicExtraEffectMarkId = this.firstSelectableMagicExtraEffectMarkId();
  }

  private selectMagicExtraEffectMark(markId: string) {
    if (!this.canSelectMagicExtraEffectMark(markId)) {
      return;
    }

    this.magicActionError = undefined;
    this.selectedMagicExtraEffectMarkId = markId;
  }

  private ensureSelectionExists() {
    if (
      this.selectedInventoryItemId &&
      !this.summary?.inventory.some((item) => item.instanceId === this.selectedInventoryItemId)
    ) {
      this.selectedInventoryItemId = undefined;
    }

    this.reconcileSelectedEquipmentSlot();
    this.ensureMagicSelectionExists();
  }

  private ensureMagicSelectionExists() {
    const magic = this.summary?.magic;
    if (!magic) {
      this.clearMagicSelection();
      return;
    }

    if (
      this.selectedMagicCrystalMarkId &&
      !magic.ownedElements.some((mark) => mark.markId === this.selectedMagicCrystalMarkId)
    ) {
      this.clearMagicSelection();
    }

    if (!this.selectedMagicCrystalMarkId) {
      this.selectedMagicCrystalMarkId = magic.ownedElements[0]?.markId;
    }

    if (!this.selectedMagicCrystalMarkId) {
      this.clearMagicSelection();
      return;
    }

    if (
      this.selectedMagicSpecializationMarkId &&
      !this.canSelectMagicSpecializationMark(this.selectedMagicSpecializationMarkId)
    ) {
      this.selectedMagicSpecializationMarkId = undefined;
    }

    if (!this.selectedMagicSpecializationMarkId) {
      this.selectedMagicSpecializationMarkId = this.firstMagicPathForCrystal(
        this.selectedMagicCrystalMarkId
      )?.specialization.markId;
    }

    if (!this.canSelectMagicAimMark(this.selectedMagicAimMarkId)) {
      this.selectedMagicAimMarkId = this.firstSelectableMagicAimMarkId();
    }

    if (!this.canSelectMagicExtraEffectMark(this.selectedMagicExtraEffectMarkId)) {
      this.selectedMagicExtraEffectMarkId = this.firstSelectableMagicExtraEffectMarkId();
    }
  }

  private clearMagicSelection() {
    this.selectedMagicCrystalMarkId = undefined;
    this.selectedMagicSpecializationMarkId = undefined;
    this.selectedMagicAimMarkId = undefined;
    this.selectedMagicExtraEffectMarkId = undefined;
  }

  private firstMagicPathForCrystal(elementMarkId: string) {
    return this.summary?.magic.paths.find((path) => path.element.markId === elementMarkId);
  }

  private magicPathForSelection(
    elementMarkId: string | undefined,
    specializationMarkId: string | undefined
  ) {
    if (!elementMarkId || !specializationMarkId) {
      return undefined;
    }

    return this.summary?.magic.paths.find((path) =>
      path.element.markId === elementMarkId &&
      path.specialization.markId === specializationMarkId
    );
  }

  private selectedMagicPath() {
    return this.magicPathForSelection(
      this.selectedMagicCrystalMarkId,
      this.selectedMagicSpecializationMarkId
    );
  }

  private canSelectMagicSpecializationMark(markId: string | undefined) {
    if (!this.selectedMagicCrystalMarkId || !markId) {
      return false;
    }

    return specializationsForElement(this.selectedMagicCrystalMarkId).some((mark) =>
      mark.markId === markId
    );
  }

  private firstSelectableMagicAimMarkId() {
    const path = this.selectedMagicPath();
    if (!path || path.depth < MAGIC_TIER_AIM) {
      return undefined;
    }

    return aimsForPath(path.element.markId, path.specialization.markId)
      .find((mark) => this.knowsMagicMark(mark))?.markId;
  }

  private firstSelectableMagicExtraEffectMarkId() {
    const path = this.selectedMagicPath();
    const aimMarkId = this.selectedMagicAimMarkId;
    if (!path || !aimMarkId || path.depth < MAGIC_TIER_EXTRA_EFFECT) {
      return undefined;
    }

    return extraEffectsForPath(path.element.markId, path.specialization.markId, aimMarkId)
      .find((mark) => this.knowsMagicMark(mark))?.markId;
  }

  private canSelectMagicAimMark(markId: string | undefined) {
    const path = this.selectedMagicPath();
    if (!path || !markId || path.depth < MAGIC_TIER_AIM) {
      return false;
    }

    return aimsForPath(path.element.markId, path.specialization.markId).some((mark) =>
      mark.markId === markId && this.knowsMagicMark(mark)
    );
  }

  private canSelectMagicExtraEffectMark(markId: string | undefined) {
    const path = this.selectedMagicPath();
    const aimMarkId = this.selectedMagicAimMarkId;
    if (!path || !aimMarkId || !markId || path.depth < MAGIC_TIER_EXTRA_EFFECT) {
      return false;
    }

    return extraEffectsForPath(path.element.markId, path.specialization.markId, aimMarkId).some(
      (mark) => mark.markId === markId && this.knowsMagicMark(mark)
    );
  }

  private knowsMagicMark(mark: MagicMarkSummary) {
    return Boolean(
      this.summary?.magic.learnedMarks.some((learnedMark) =>
        learnedMark.mark.category === mark.category &&
        learnedMark.mark.markId === mark.markId &&
        learnedMark.unlocked
      )
    );
  }
}

function itemActionSuccessMessage(message: ItemActionSucceededMessage) {
  switch (message.payload.action) {
    case "equip":
      return "Item equipped.";
    case "unequip":
      return "Item unequipped.";
    case "use":
      return `Restored ${message.payload.healthRestored ?? 0} life.`;
  }
}

function itemActionFailureMessage(message: ItemActionFailedMessage) {
  switch (message.payload.reason) {
    case "health_full":
      return "Your life is already full.";
    case "player_dead":
      return "Dead characters cannot use items.";
    case "item_unavailable":
      return "That item is no longer available.";
    case "level_requirement":
      return "Your level is too low to equip that item.";
    case "skill_requirement":
      return "Learn Dual Wielding before equipping an off-hand weapon.";
    case "inventory_limit":
      return "That inventory stack cannot accept another item.";
    case "invalid_slot":
      return "That equipment slot is not available.";
    case "player_not_in_world":
      return "Enter the world before using items.";
    case "invalid_payload":
    case "action_unavailable":
      return "That item action is not available.";
  }
}
