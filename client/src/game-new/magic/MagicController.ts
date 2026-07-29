import type {
  CharacterMagicSummary,
  LocalPlayerState,
  SpellCreatedMessage,
  SpellCreationFailedMessage,
  SpellResultMessage
} from "../../shared/types";
import type { CharacterSummaryLoader } from "../character/characterSummaryApi";
import { distance } from "../map/coordinates";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";
import type { GameShell } from "../ui/GameShell";
import type { PreparedSpellState } from "../ui/MagicPanel";

const MANA_CHARGE_PER_SECOND = 15;
const MANA_CHARGE_TICK_MS = 80;

export type MagicControllerOptions = {
  shell: GameShell;
  connection: GameConnection;
  scene: GameScene;
  getPlayer: () => LocalPlayerState | undefined;
  getSelectedTargetId: () => string | undefined;
  loadCharacterSummary: CharacterSummaryLoader;
};

export class MagicController {
  private playerId?: string;
  private magic: CharacterMagicSummary = emptyMagic();
  private selectedElementMarkId?: string;
  private selectedSpecializationMarkId?: string;
  private manaCharged = 1;
  private preparedSpell?: PreparedSpellState;
  private nextSpellCastUnix = 0;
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
      onBeginCreation: (elementMarkId) => {
        this.beginCreation(elementMarkId);
      },
      onPreviewSpecialization: (specializationMarkId) => {
        this.previewSpecialization(specializationMarkId);
      },
      onCancelCreation: () => {
        this.cancelCreation();
      },
      onCompleteCreation: (specializationMarkId) => {
        this.completeCreation(specializationMarkId);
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
      this.magic = emptyMagic();
      this.selectedElementMarkId = undefined;
      this.selectedSpecializationMarkId = undefined;
      this.preparedSpell = undefined;
      this.nextSpellCastUnix = 0;
      this.creationActive = false;
      this.clearChargeTimer();
      this.render();
      void this.refreshMagic();
      return;
    }

    this.ensureSelectedPath();
    this.render();
  }

  refreshCharacterSummary() {
    if (!this.options.getPlayer()) {
      return;
    }

    void this.refreshMagic();
  }

  applySpellCreated(message: SpellCreatedMessage) {
    if (!this.isLocalPlayerMessage(message.payload.playerId)) {
      return;
    }

    this.pending = false;
    this.error = undefined;
    this.preparedSpell = message.payload;
    this.nextSpellCastUnix = message.payload.nextSpellCastUnix ?? this.nextSpellCastUnix;
    this.creationActive = false;
    this.selectedElementMarkId = undefined;
    this.selectedSpecializationMarkId = undefined;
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
    if (localPlayerMessage) {
      if (message.payload.nextSpellCastUnix) {
        this.nextSpellCastUnix = message.payload.nextSpellCastUnix;
      }
      const cooldownRemainingMs = this.spellCooldownRemainingMs();
      this.error = cooldownRemainingMs > 0
        ? `Cooldown ${formatCooldown(cooldownRemainingMs)}`
        : message.payload.reason || "Spell creation failed";
      this.applyPlayerVitals(message.payload.currentHp, message.payload.currentMana);
      this.showBacklash(message.payload.backlashDamage);
    } else {
      this.error = message.payload.reason || "Spell creation failed";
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

    if (message.payload.nextSpellCastUnix) {
      this.nextSpellCastUnix = message.payload.nextSpellCastUnix;
    }
    this.clearPreparedSpell();
    this.clearCreationSelection();
    this.error = undefined;
    this.render();
  }

  destroy() {
    this.abortController?.abort();
    this.clearChargeTimer();
    this.options.shell.setPreparedSpell(undefined);
  }

  private async refreshMagic() {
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
      const summary = await this.options.loadCharacterSummary(player.playerId, abortController.signal);
      if (requestId !== this.requestId) {
        return;
      }

      this.magic = summary.magic ?? emptyMagic();
      this.loading = false;
      this.ensureSelectedPath();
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

  private beginCreation(elementMarkId: string) {
    const player = this.options.getPlayer();
    const elementMark = this.magic.ownedElements.find((mark) => mark.markId === elementMarkId);
    if (!player || !elementMark || this.pending || this.preparedSpell) {
      return;
    }

    if (player.currentMana <= 0) {
      this.error = "No mana";
      this.render();
      return;
    }

    const cooldownRemainingMs = this.spellCooldownRemainingMs();
    if (cooldownRemainingMs > 0) {
      this.error = `Cooldown ${formatCooldown(cooldownRemainingMs)}`;
      this.render();
      return;
    }

    this.clearPreparedSpell();
    this.creationActive = true;
    this.selectedElementMarkId = elementMark.markId;
    this.selectedSpecializationMarkId = undefined;
    this.manaCharged = this.clampManaCharged(1);
    this.chargeStartedAt = performance.now();
    this.error = undefined;
    this.startChargeTimer();
    this.render();
  }

  private previewSpecialization(specializationMarkId: string | undefined) {
    if (!this.creationActive || this.pending) {
      return;
    }

    if (
      specializationMarkId &&
      !this.pathForSelection(this.selectedElementMarkId, specializationMarkId)
    ) {
      return;
    }

    if (this.selectedSpecializationMarkId === specializationMarkId) {
      return;
    }

    this.selectedSpecializationMarkId = specializationMarkId;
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

  private completeCreation(specializationMarkId: string) {
    const player = this.options.getPlayer();
    const elementMarkId = this.selectedElementMarkId;
    const path = this.pathForSelection(elementMarkId, specializationMarkId);
    if (!this.creationActive || !player || !elementMarkId || !path) {
      this.error = "Missing path";
      this.render();
      return;
    }

    if (player.currentMana <= 0) {
      this.error = "No mana";
      this.render();
      return;
    }

    this.updateChargedMana();
    this.selectedSpecializationMarkId = specializationMarkId;
    this.creationActive = false;
    this.pending = true;
    this.clearChargeTimer();
    this.error = undefined;
    this.options.connection.sendCreateSpell(
      player.playerId,
      {
        element: path.element.markId,
        specialization: path.specialization.markId
      },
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

    const cooldownRemainingMs = this.spellCooldownRemainingMs();
    if (cooldownRemainingMs > 0) {
      this.error = `Cooldown ${formatCooldown(cooldownRemainingMs)}`;
      this.render();
      return;
    }

    if (spell.aimType === "selected_target") {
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

  private ensureSelectedPath() {
    if (
      this.selectedElementMarkId &&
      !this.magic.ownedElements.some((mark) => mark.markId === this.selectedElementMarkId)
    ) {
      this.selectedElementMarkId = undefined;
    }

    if (
      this.selectedSpecializationMarkId &&
      !this.pathForSelection(this.selectedElementMarkId, this.selectedSpecializationMarkId)
    ) {
      this.selectedSpecializationMarkId = undefined;
    }

    this.manaCharged = this.clampManaCharged(this.manaCharged);
  }

  private availableSpecializations() {
    const elementMarkId = this.selectedElementMarkId;
    if (!elementMarkId) {
      return [];
    }

    return this.magic.paths
      .filter((path) => path.element.markId === elementMarkId)
      .map((path) => path.specialization);
  }

  private pathForSelection(elementMarkId: string | undefined, specializationMarkId: string | undefined) {
    if (!elementMarkId || !specializationMarkId) {
      return undefined;
    }

    return this.magic.paths.find((path) =>
      path.element.markId === elementMarkId &&
      path.specialization.markId === specializationMarkId
    );
  }

  private clearPreparedSpell() {
    this.preparedSpell = undefined;
  }

  private clearCreationSelection() {
    this.selectedElementMarkId = undefined;
    this.selectedSpecializationMarkId = undefined;
    this.manaCharged = this.clampManaCharged(1);
  }

  private reset() {
    this.playerId = undefined;
    this.magic = emptyMagic();
    this.selectedElementMarkId = undefined;
    this.selectedSpecializationMarkId = undefined;
    this.preparedSpell = undefined;
    this.nextSpellCastUnix = 0;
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
      ownedElements: this.magic.ownedElements,
      availableSpecializations: this.availableSpecializations(),
      selectedElementMarkId: this.selectedElementMarkId,
      selectedSpecializationMarkId: this.selectedSpecializationMarkId,
      manaCharged: this.clampManaCharged(this.manaCharged),
      maxMana,
      currentMana: Math.max(0, player?.currentMana ?? 0),
      preparedSpell: this.preparedSpell
    });
    this.options.shell.setPreparedSpell(
      this.preparedSpell,
      this.preparedSpell ? this.error : undefined
    );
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

  private spellCooldownRemainingMs() {
    if (this.nextSpellCastUnix <= 0) {
      return 0;
    }

    return Math.max(0, this.nextSpellCastUnix - Date.now());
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

function formatCooldown(remainingMs: number) {
  return `${Math.max(1, Math.ceil(remainingMs / 1000))}s`;
}

function emptyMagic(): CharacterMagicSummary {
  return {
    ownedElements: [],
    paths: [],
    learnedMarks: [],
    specializationPoints: 0
  };
}
