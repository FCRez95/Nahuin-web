import type {
  CharacterMarkSummary,
  PlayerSnapshot,
  SpellCreatedMessage,
  SpellCreationFailedMessage,
  SpellResultMessage
} from "../../shared/types";
import { fetchCharacterSummary } from "../character/characterSummaryApi";
import { distance } from "../map/coordinates";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";
import type { GameShell } from "../ui/GameShell";
import type { PreparedSpellState } from "../ui/MagicPanel";

const MANA_CHARGE_PER_SECOND = 1;
const MANA_CHARGE_TICK_MS = 80;

export type MagicControllerOptions = {
  shell: GameShell;
  connection: GameConnection;
  scene: GameScene;
  getPlayer: () => PlayerSnapshot | undefined;
  getSelectedTargetId: () => string | undefined;
};

export class MagicController {
  private playerId?: string;
  private marks: CharacterMarkSummary[] = [];
  private selectedCrystalMarkId?: string;
  private selectedSpellTypeMarkId?: string;
  private manaCharged = 1;
  private preparedSpell?: PreparedSpellState;
  private creationActive = false;
  private loading = false;
  private pending = false;
  private error?: string;
  private requestId = 0;
  private abortController?: AbortController;
  private chargeStartedAt?: number;
  private chargeTimer?: number;

  constructor(private readonly options: MagicControllerOptions) {
    this.options.shell.bindMagicActions({
      onBeginCreation: (crystalMarkId) => {
        this.beginCreation(crystalMarkId);
      },
      onPreviewSpellType: (spellTypeMarkId) => {
        this.previewSpellType(spellTypeMarkId);
      },
      onCancelCreation: () => {
        this.cancelCreation();
      },
      onCompleteCreation: (spellTypeMarkId) => {
        this.completeCreation(spellTypeMarkId);
      },
      onCastSpell: () => {
        this.castSpell();
      }
    });

    this.render();
  }

  syncWithPlayer() {
    const player = this.options.getPlayer();
    if (!player) {
      this.reset();
      return;
    }

    if (this.playerId !== player.playerId) {
      this.playerId = player.playerId;
      this.marks = [];
      this.selectedCrystalMarkId = undefined;
      this.selectedSpellTypeMarkId = undefined;
      this.preparedSpell = undefined;
      this.creationActive = false;
      this.clearChargeTimer();
      void this.refreshMarks();
      return;
    }

    this.ensureSelectedMarks();
    this.render();
  }

  refreshCharacterSummary() {
    if (!this.options.getPlayer()) {
      return;
    }

    void this.refreshMarks();
  }

  applySpellCreated(message: SpellCreatedMessage) {
    if (!this.isLocalPlayerMessage(message.payload.playerId)) {
      return;
    }

    this.pending = false;
    this.error = undefined;
    this.preparedSpell = message.payload;
    this.creationActive = false;
    this.selectedCrystalMarkId = undefined;
    this.selectedSpellTypeMarkId = undefined;
    this.clearChargeTimer();
    this.applyPlayerVitals(message.payload.currentHp, message.payload.currentMana);
    this.render();
  }

  applySpellCreationFailed(message: SpellCreationFailedMessage) {
    const localPlayerMessage = this.isLocalPlayerMessage(message.payload.playerId);
    if (
      message.payload.playerId &&
      !localPlayerMessage
    ) {
      return;
    }

    this.pending = false;
    this.creationActive = false;
    this.clearPreparedSpell();
    this.clearCreationSelection();
    this.error = message.payload.reason || "Spell creation failed";
    if (localPlayerMessage) {
      this.applyPlayerVitals(message.payload.currentHp, message.payload.currentMana);
      this.showBacklash(message.payload.backlashDamage);
    }
    this.render();
  }

  applySpellResult(message: SpellResultMessage) {
    const player = this.options.getPlayer();
    const spell = this.preparedSpell;
    if (!player || !spell || message.payload.playerId !== player.playerId) {
      return;
    }

    if (message.payload.spellId !== spell.spellId) {
      return;
    }

    this.clearPreparedSpell();
    this.clearCreationSelection();
    this.error = undefined;
    this.render();
  }

  destroy() {
    this.abortController?.abort();
    this.clearChargeTimer();
  }

  private async refreshMarks() {
    const player = this.options.getPlayer();
    if (!player) {
      this.reset();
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

      this.marks = summary.marks ?? [];
      this.loading = false;
      this.ensureSelectedMarks();
      this.render();
    } catch (error) {
      if (abortController.signal.aborted || requestId !== this.requestId) {
        return;
      }

      this.loading = false;
      this.error = error instanceof Error ? error.message : String(error);
      this.render();
    }
  }

  private beginCreation(crystalMarkId: string) {
    const player = this.options.getPlayer();
    const crystalMark = this.marks.find((mark) =>
      mark.markId === crystalMarkId && mark.category === "crystal"
    );
    if (!player || !crystalMark || this.pending || this.preparedSpell) {
      return;
    }

    if (player.currentMana <= 0) {
      this.error = "No mana";
      this.render();
      return;
    }

    this.clearPreparedSpell();
    this.creationActive = true;
    this.selectedCrystalMarkId = crystalMark.markId;
    this.selectedSpellTypeMarkId = undefined;
    this.manaCharged = this.clampManaCharged(1);
    this.chargeStartedAt = performance.now();
    this.error = undefined;
    this.startChargeTimer();
    this.render();
  }

  private previewSpellType(spellTypeMarkId: string | undefined) {
    if (!this.creationActive || this.pending) {
      return;
    }

    if (
      spellTypeMarkId &&
      !this.marks.some((mark) => mark.markId === spellTypeMarkId && mark.category === "function")
    ) {
      return;
    }

    if (this.selectedSpellTypeMarkId === spellTypeMarkId) {
      return;
    }

    this.selectedSpellTypeMarkId = spellTypeMarkId;
    this.render();
  }

  private cancelCreation() {
    this.creationActive = false;
    this.pending = false;
    this.error = undefined;
    this.clearChargeTimer();
    this.clearCreationSelection();
    this.render();
  }

  private completeCreation(spellTypeMarkId: string) {
    const player = this.options.getPlayer();
    const crystalMark = this.selectedCrystalMarkId;
    const spellTypeMark = this.marks.find((mark) =>
      mark.markId === spellTypeMarkId && mark.category === "function"
    );
    if (!this.creationActive || !player || !crystalMark || !spellTypeMark) {
      this.error = "Missing marks";
      this.render();
      return;
    }

    if (player.currentMana <= 0) {
      this.error = "No mana";
      this.render();
      return;
    }

    this.updateChargedMana();
    this.selectedSpellTypeMarkId = spellTypeMark.markId;
    this.creationActive = false;
    this.pending = true;
    this.clearChargeTimer();
    this.error = undefined;
    this.options.connection.sendCreateSpell(
      player.playerId,
      [crystalMark, spellTypeMark.markId],
      this.clampManaCharged(this.manaCharged)
    );
    this.render();
  }

  private castSpell() {
    const player = this.options.getPlayer();
    const spell = this.preparedSpell;
    if (!player || !spell) {
      this.error = "No spell";
      this.render();
      return;
    }

    const selectedTargetId = this.options.getSelectedTargetId();
    if (!selectedTargetId) {
      this.error = "No target";
      this.render();
      return;
    }

    const targetDistance = this.selectedTargetDistance(selectedTargetId);
    if (targetDistance === undefined) {
      this.error = "No target";
      this.render();
      return;
    }

    if (targetDistance > spell.range) {
      this.error = "Out of range";
      this.render();
      return;
    }

    this.error = undefined;
    this.options.connection.sendCastSpell(player.playerId);
    this.render();
  }

  private selectedTargetDistance(targetId: string) {
    const player = this.options.scene.playerSnapshot();
    const target = this.options.scene.monsterById(targetId);
    if (!player || !target) {
      return undefined;
    }

    return distance(player.position, target.targetPosition);
  }

  private ensureSelectedMarks() {
    const crystalMarks = this.marks.filter((mark) => mark.category === "crystal");
    const spellTypeMarks = this.marks.filter((mark) => mark.category === "function");

    if (
      !this.selectedCrystalMarkId ||
      !crystalMarks.some((mark) => mark.markId === this.selectedCrystalMarkId)
    ) {
      this.selectedCrystalMarkId = undefined;
    }

    if (
      !this.selectedSpellTypeMarkId ||
      !spellTypeMarks.some((mark) => mark.markId === this.selectedSpellTypeMarkId)
    ) {
      this.selectedSpellTypeMarkId = undefined;
    }

    this.manaCharged = this.clampManaCharged(this.manaCharged);
  }

  private clearPreparedSpell() {
    this.preparedSpell = undefined;
  }

  private clearCreationSelection() {
    this.selectedCrystalMarkId = undefined;
    this.selectedSpellTypeMarkId = undefined;
    this.manaCharged = this.clampManaCharged(1);
  }

  private reset() {
    this.playerId = undefined;
    this.marks = [];
    this.selectedCrystalMarkId = undefined;
    this.selectedSpellTypeMarkId = undefined;
    this.preparedSpell = undefined;
    this.creationActive = false;
    this.loading = false;
    this.pending = false;
    this.error = undefined;
    this.abortController?.abort();
    this.clearChargeTimer();
    this.render();
  }

  private render() {
    const player = this.options.getPlayer();
    const maxMana = this.maxManaLimit();

    this.options.shell.setMagicState({
      playerReady: Boolean(player),
      loading: this.loading,
      pending: this.pending,
      error: this.error,
      creationActive: this.creationActive,
      marks: this.marks,
      selectedCrystalMarkId: this.selectedCrystalMarkId,
      selectedSpellTypeMarkId: this.selectedSpellTypeMarkId,
      manaCharged: this.clampManaCharged(this.manaCharged),
      maxMana,
      currentMana: Math.max(0, player?.currentMana ?? 0),
      preparedSpell: this.preparedSpell
    });
  }

  private clampManaCharged(manaCharged: number) {
    if (!Number.isFinite(manaCharged)) {
      return 1;
    }

    return Math.max(1, Math.min(Math.floor(manaCharged), this.maxManaLimit()));
  }

  private maxManaLimit() {
    const player = this.options.getPlayer();
    return Math.max(1, Math.floor(player?.currentMana ?? 0));
  }

  private startChargeTimer() {
    if (this.chargeTimer) {
      window.clearInterval(this.chargeTimer);
      this.chargeTimer = undefined;
    }
    this.chargeTimer = window.setInterval(() => {
      this.updateChargedMana();
    }, MANA_CHARGE_TICK_MS);
  }

  private updateChargedMana() {
    if (!this.creationActive || !this.chargeStartedAt) {
      this.clearChargeTimer();
      return;
    }

    const elapsedSeconds = Math.max(0, (performance.now() - this.chargeStartedAt) / 1000);
    const nextMana = this.clampManaCharged(1 + elapsedSeconds * MANA_CHARGE_PER_SECOND);
    if (nextMana !== this.manaCharged) {
      this.manaCharged = nextMana;
      this.render();
    }

    if (nextMana >= this.maxManaLimit()) {
      this.clearChargeTimer();
    }
  }

  private clearChargeTimer() {
    if (this.chargeTimer) {
      window.clearInterval(this.chargeTimer);
      this.chargeTimer = undefined;
    }
    this.chargeStartedAt = undefined;
  }

  private isLocalPlayerMessage(playerId: string) {
    return this.options.getPlayer()?.playerId === playerId;
  }

  private applyPlayerVitals(currentHp: number, currentMana: number) {
    const player = this.options.getPlayer();
    if (!player) {
      return;
    }

    player.currentHp = Math.max(0, currentHp);
    player.currentMana = Math.max(0, currentMana);
    this.options.shell.setPlayer(player);
  }

  private showBacklash(backlashDamage: number) {
    const player = this.options.scene.playerSnapshot();
    if (!player || backlashDamage <= 0) {
      return;
    }

    this.options.scene.showFloatingText(player.position, String(backlashDamage), 0xfca5a5);
  }
}
