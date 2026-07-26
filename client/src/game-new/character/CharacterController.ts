import type {
  CharacterSummaryResponse,
  EquipmentSlot,
  MagicMarkSummary,
  PlayerSnapshot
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
  shell: GameShell;
  connection: GameConnection;
  getPlayer: () => PlayerSnapshot | undefined;
  loadCharacterSummary: CharacterSummaryLoader;
};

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
        if (tab === "magic-marks") {
          this.ensureMagicSelectionExists();
        }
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
      }
    });
  }

  async openModal() {
    this.open = true;
    this.summary = undefined;
    this.magicActionError = undefined;
    this.render();
    await this.refresh();
  }

  closeModal() {
    this.open = false;
    this.error = undefined;
    this.magicActionError = undefined;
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

  applyMagicSpecializationPointSpendFailed(reason: string) {
    this.pendingAction = false;
    this.magicActionError = reason || "Could not spend specialization point";
    this.render();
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
      const summary = await this.options.loadCharacterSummary(player.playerId, abortController.signal);
      if (requestId !== this.requestId) {
        return;
      }

      this.summary = summary;
      this.loading = false;
      this.pendingAction = false;
      this.magicActionError = undefined;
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

  private spendMagicSpecializationPoint() {
    if (
      this.pendingAction ||
      !this.selectedMagicCrystalMarkId ||
      !this.selectedMagicSpecializationMarkId
    ) {
      return;
    }

    this.pendingAction = true;
    this.magicActionError = undefined;
    this.options.connection.sendSpendMagicSpecializationPoint(
      this.selectedMagicCrystalMarkId,
      this.selectedMagicSpecializationMarkId
    );
    this.render();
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
