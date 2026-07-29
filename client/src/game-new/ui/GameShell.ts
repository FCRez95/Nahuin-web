import type {
  InformationDialogue,
  LootContainerPayload,
  LocalMonsterRenderState,
  AuthoritativeMonsterState,
  MonsterStatusEffect,
  PlayerStatusEffect,
  LocalPlayerState,
  SpellCreatedMessage
} from "../../shared/types";
import {
  CharacterModal,
  type CharacterModalActions,
  type CharacterModalState
} from "./CharacterModal";
import { ConversationModal, type Conversation } from "./ConversationModal";
import { InformationDialogueModal } from "./InformationDialogueModal";
import { LootModal, type LootModalActions } from "./LootModal";
import { MagicPanel, type MagicPanelActions, type MagicPanelState } from "./MagicPanel";
import {
  MerchantModal,
  type MerchantModalActions,
  type MerchantModalState
} from "./MerchantModal";
import { formatNumber } from "./itemDetails";

type PreparedSpellHudState = SpellCreatedMessage["payload"];
type CharacterModalControllerActions = Omit<CharacterModalActions, "onExit">;

export type GameShellOptions = {
  root: HTMLDivElement;
  characterId: string;
  onBackToCharacters: () => void | Promise<void>;
};

export class GameShell {
  private statusEl?: HTMLElement;
  private statusMessage = "";
  private statusTone: "default" | "error" = "default";
  private preparedSpell?: PreparedSpellHudState;
  private preparedSpellError?: string;
  private playerVitalsEl?: HTMLElement;
  private playerNameEl?: HTMLElement;
  private hpFillEl?: HTMLElement;
  private hpValueEl?: HTMLElement;
  private manaFillEl?: HTMLElement;
  private manaValueEl?: HTMLElement;
  private playerEffectsEl?: HTMLElement;
  private playerEffectRefreshTimer?: number;
  private playerSnapshot?: LocalPlayerState;
  private selectedTargetEl?: HTMLElement;
  private targetHpFillEl?: HTMLElement;
  private targetHpValueEl?: HTMLElement;
  private targetEffectsEl?: HTMLElement;
  private targetEffectRefreshTimer?: number;
  private selectedTargetSnapshot?: AuthoritativeMonsterState | LocalMonsterRenderState;
  private lootModal?: LootModal;
  private characterModal?: CharacterModal;
  private magicPanel?: MagicPanel;
  private conversationModal?: ConversationModal;
  private informationDialogueModal?: InformationDialogueModal;
  private merchantModal?: MerchantModal;

  constructor(private readonly options: GameShellOptions) {}

  mount() {
    this.options.root.className = "game-client-shell";
    this.options.root.innerHTML = `
      <div class="game-client-stage" data-game-stage></div>
      <div class="game-client-overlay">
        <div class="game-client-hud-row">
          <section class="game-client-panel" data-game-ui data-player-vitals hidden aria-label="Player status">
            <div class="game-client-panel-main">
              <div class="game-client-player-name" data-player-name>Player</div>
              <div class="game-client-player-resources">
                <div class="game-client-resource">
                  <div class="game-client-resource-row">
                    <span>HP</span>
                    <strong data-hp-value>0/0</strong>
                  </div>
                  <span class="game-client-resource-track">
                    <span class="game-client-resource-fill game-client-resource-fill-hp" data-hp-fill></span>
                  </span>
                </div>
                <div class="game-client-resource">
                  <div class="game-client-resource-row">
                    <span>Mana</span>
                    <strong data-mana-value>0/0</strong>
                  </div>
                  <span class="game-client-resource-track">
                    <span class="game-client-resource-fill game-client-resource-fill-mana" data-mana-fill></span>
                  </span>
                </div>
              </div>
            </div>
            <div class="game-client-effects" data-player-effects aria-label="Player effects">
              <span class="game-client-effects-label">Status</span>
              <div class="game-client-effects-list" data-player-effects-list>
                <span class="game-client-effect-pill is-empty">None</span>
              </div>
            </div>
          </section>
          <section class="game-client-target-panel" data-game-ui data-selected-target hidden aria-label="Selected target">
            <div class="game-client-target-main">
              <div class="game-client-target-name" data-target-name>Target</div>
              <div class="game-client-resource">
                <div class="game-client-resource-row">
                  <span>HP</span>
                  <strong data-target-hp-value>0/0</strong>
                </div>
                <span class="game-client-resource-track">
                  <span class="game-client-resource-fill game-client-resource-fill-hp" data-target-hp-fill></span>
                </span>
              </div>
            </div>
            <div class="game-client-target-effects" aria-label="Target effects">
              <span class="game-client-effects-label">Status</span>
              <div class="game-client-effects-list" data-target-effects-list>
                <span class="game-client-effect-pill is-empty">None</span>
              </div>
            </div>
          </section>
        </div>
        <section class="game-client-status" data-game-ui data-game-status role="status"></section>
        <button type="button" class="game-client-character-button" data-game-ui data-open-character aria-label="Menu" title="Menu">
          <img src="/assets/ui/character_btn.png" alt="" draggable="false" />
		  <span class="game-client-character-button-label">Menu</span>
        </button>
      </div>
      <div class="touch-joystick touch-joystick-dynamic" data-touch-joystick aria-label="Movement joystick">
        <div class="touch-joystick-knob" data-touch-joystick-knob></div>
      </div>
    `;

    this.lootModal = new LootModal(this.options.root);
    this.lootModal.mount();
    this.characterModal = new CharacterModal(this.options.root);
    this.characterModal.mount();
    this.magicPanel = new MagicPanel(this.options.root);
    this.magicPanel.mount();
    this.conversationModal = new ConversationModal(this.options.root);
    this.conversationModal.mount();
    this.informationDialogueModal = new InformationDialogueModal(this.options.root);
    this.informationDialogueModal.mount();
    this.merchantModal = new MerchantModal(this.options.root);
    this.merchantModal.mount();

    this.statusEl = this.options.root.querySelector<HTMLElement>("[data-game-status]") ?? undefined;
    this.playerVitalsEl = this.options.root.querySelector<HTMLElement>("[data-player-vitals]") ?? undefined;
    this.playerNameEl = this.options.root.querySelector<HTMLElement>("[data-player-name]") ?? undefined;
    this.hpFillEl = this.options.root.querySelector<HTMLElement>("[data-hp-fill]") ?? undefined;
    this.hpValueEl = this.options.root.querySelector<HTMLElement>("[data-hp-value]") ?? undefined;
    this.manaFillEl = this.options.root.querySelector<HTMLElement>("[data-mana-fill]") ?? undefined;
    this.manaValueEl = this.options.root.querySelector<HTMLElement>("[data-mana-value]") ?? undefined;
    this.playerEffectsEl = this.options.root.querySelector<HTMLElement>("[data-player-effects-list]") ?? undefined;
    this.selectedTargetEl = this.options.root.querySelector<HTMLElement>("[data-selected-target]") ?? undefined;
    this.targetHpFillEl = this.options.root.querySelector<HTMLElement>("[data-target-hp-fill]") ?? undefined;
    this.targetHpValueEl = this.options.root.querySelector<HTMLElement>("[data-target-hp-value]") ?? undefined;
    this.targetEffectsEl = this.options.root.querySelector<HTMLElement>("[data-target-effects-list]") ?? undefined;
  }

  stageElement() {
    const stage = this.options.root.querySelector<HTMLElement>("[data-game-stage]");
    if (!stage) {
      throw new Error("Missing game stage");
    }

    return stage;
  }

  setStatus(message: string, tone: "default" | "error" = "default") {
    this.statusMessage = message;
    this.statusTone = tone;
    this.renderStatus();
  }

  setPreparedSpell(spell: PreparedSpellHudState | undefined, error?: string) {
    this.preparedSpell = spell;
    this.preparedSpellError = error;
    this.renderStatus();
  }

  setPlayer(player: LocalPlayerState | undefined) {
    if (!this.playerVitalsEl) {
      return;
    }

    if (!player) {
      this.playerVitalsEl.hidden = true;
      this.playerSnapshot = undefined;
      this.clearPlayerEffectRefreshTimer();
      return;
    }

    this.playerSnapshot = player;
    this.playerVitalsEl.hidden = false;
    if (this.playerNameEl) {
      this.playerNameEl.textContent = `${player.name} - Lvl ${player.level}`;
    }
    this.updateResource(this.hpFillEl, this.hpValueEl, player.currentHp, player.maxHp);
    this.updateResource(this.manaFillEl, this.manaValueEl, player.currentMana, player.maxMana);
    this.renderPlayerEffects(player);
  }

  setSelectedTarget(
    monster: AuthoritativeMonsterState | LocalMonsterRenderState | undefined
  ) {
    if (!this.selectedTargetEl) {
      return;
    }

    if (!monster) {
      this.selectedTargetEl.hidden = true;
      this.selectedTargetSnapshot = undefined;
      this.clearTargetEffectRefreshTimer();
      return;
    }

    this.selectedTargetSnapshot = monster;
    this.selectedTargetEl.hidden = false;
    const targetNameEl = this.selectedTargetEl.querySelector<HTMLElement>("[data-target-name]");
    if (targetNameEl) {
      targetNameEl.textContent = formatMonsterName(monster.monsterType);
    }
    this.updateResource(
      this.targetHpFillEl,
      this.targetHpValueEl,
      monster.currentHp,
      monster.maxHp
    );
    this.renderTargetEffects(monster);
  }

  setLootContainer(payload: LootContainerPayload | undefined, selectedItemInstanceId?: string) {
    this.lootModal?.setContainer(payload, selectedItemInstanceId);
  }

  bindLootActions(options: LootModalActions) {
    this.lootModal?.bindActions(options);
  }

  setCharacterState(state: CharacterModalState) {
    this.characterModal?.setState(state);
  }

  bindCharacterActions(options: CharacterModalControllerActions) {
    this.characterModal?.bindActions({
      ...options,
      onExit: this.options.onBackToCharacters
    });
  }

  setMagicState(state: MagicPanelState) {
    this.magicPanel?.setState(state);
  }

  bindMagicActions(options: MagicPanelActions) {
    this.magicPanel?.bindActions(options);
  }

  setMerchantState(state: MerchantModalState) {
    if (state.open) {
      this.conversationModal?.close(false);
      this.informationDialogueModal?.close(false);
    }
    this.merchantModal?.setState(state);
  }

  bindMerchantActions(options: MerchantModalActions) {
    this.merchantModal?.bindActions(options);
  }

  showConversation(conversation: Conversation) {
    this.merchantModal?.close();
    const focusTarget = this.informationDialogueModal?.close(false);
    this.conversationModal?.show(conversation, focusTarget);
  }

  showInformationDialogue(information: InformationDialogue) {
    this.merchantModal?.close();
    const focusTarget = this.conversationModal?.close(false);
    this.informationDialogueModal?.show(information, focusTarget);
  }

  closeConversation() {
    this.conversationModal?.close();
  }

  closeInformationDialogue() {
    this.informationDialogueModal?.close();
  }

  closeMerchant() {
    this.merchantModal?.close();
  }

  isBlockingInteractionOpen() {
    return (this.conversationModal?.isOpen() ?? false) ||
      (this.informationDialogueModal?.isOpen() ?? false) ||
      (this.merchantModal?.isOpen() ?? false);
  }

  destroy() {
    this.clearPlayerEffectRefreshTimer();
    this.clearTargetEffectRefreshTimer();
    this.lootModal?.destroy();
    this.lootModal = undefined;
    this.characterModal?.destroy();
    this.characterModal = undefined;
    this.magicPanel?.destroy();
    this.magicPanel = undefined;
    this.conversationModal?.destroy();
    this.conversationModal = undefined;
    this.informationDialogueModal?.destroy();
    this.informationDialogueModal = undefined;
    this.merchantModal?.destroy();
    this.merchantModal = undefined;
    this.options.root.replaceChildren();
    this.options.root.className = "";
  }

  private renderPlayerEffects(player: LocalPlayerState) {
    if (!this.playerEffectsEl) {
      return;
    }

    this.playerEffectsEl.replaceChildren();
    const activeEffects = activePlayerEffects(player.activeEffects ?? []);
    const hasBuff = activeEffects.some((effect) => effect.effectType === "buff");

    if (hasBuff) {
      this.playerEffectsEl.append(createEffectPill("Buff", "buff"));
    } else {
      this.playerEffectsEl.append(createEffectPill("None", "empty"));
    }

    this.schedulePlayerEffectRefresh(activeEffects);
  }

  private schedulePlayerEffectRefresh(activeEffects: PlayerStatusEffect[]) {
    this.clearPlayerEffectRefreshTimer();

    const now = Date.now();
    const nextExpiry = activeEffects
      .map((effect) => effect.expiresAtUnix)
      .filter((expiresAtUnix) => expiresAtUnix > now)
      .sort((a, b) => a - b)[0];

    if (!nextExpiry || !this.playerSnapshot) {
      return;
    }

    this.playerEffectRefreshTimer = window.setTimeout(() => {
      this.playerEffectRefreshTimer = undefined;
      if (this.playerSnapshot) {
        this.renderPlayerEffects(this.playerSnapshot);
      }
    }, Math.max(0, nextExpiry - now + 50));
  }

  private clearPlayerEffectRefreshTimer() {
    if (!this.playerEffectRefreshTimer) {
      return;
    }
    window.clearTimeout(this.playerEffectRefreshTimer);
    this.playerEffectRefreshTimer = undefined;
  }

  private renderTargetEffects(
    monster: AuthoritativeMonsterState | LocalMonsterRenderState
  ) {
    if (!this.targetEffectsEl) {
      return;
    }

    this.targetEffectsEl.replaceChildren();
    const activeEffects = activeMonsterEffects(monster.activeEffects ?? []);
    const effectTypes = uniqueMonsterEffectTypes(activeEffects);

    if (effectTypes.length === 0) {
      this.targetEffectsEl.append(createEffectPill("None", "empty"));
    } else {
      for (const effectType of effectTypes) {
        this.targetEffectsEl.append(
          createEffectPill(formatMonsterEffectLabel(effectType), effectTone(effectType))
        );
      }
    }

    this.scheduleTargetEffectRefresh(activeEffects);
  }

  private scheduleTargetEffectRefresh(activeEffects: MonsterStatusEffect[]) {
    this.clearTargetEffectRefreshTimer();

    const now = Date.now();
    const nextExpiry = activeEffects
      .map((effect) => effect.expiresAtUnix)
      .filter((expiresAtUnix) => expiresAtUnix > now)
      .sort((a, b) => a - b)[0];

    if (!nextExpiry || !this.selectedTargetSnapshot) {
      return;
    }

    this.targetEffectRefreshTimer = window.setTimeout(() => {
      this.targetEffectRefreshTimer = undefined;
      if (this.selectedTargetSnapshot) {
        this.renderTargetEffects(this.selectedTargetSnapshot);
      }
    }, Math.max(0, nextExpiry - now + 50));
  }

  private clearTargetEffectRefreshTimer() {
    if (!this.targetEffectRefreshTimer) {
      return;
    }
    window.clearTimeout(this.targetEffectRefreshTimer);
    this.targetEffectRefreshTimer = undefined;
  }

  private updateResource(
    fillEl: HTMLElement | undefined,
    valueEl: HTMLElement | undefined,
    current: number,
    max: number
  ) {
    const ratio = max > 0 ? Math.max(0, Math.min(current / max, 1)) : 0;
    if (fillEl) {
      fillEl.style.width = `${Math.round(ratio * 100)}%`;
    }
    if (valueEl) {
      valueEl.textContent = `${Math.max(0, current)}/${Math.max(0, max)}`;
    }
  }

  private renderStatus() {
    if (!this.statusEl) {
      return;
    }

    this.statusEl.replaceChildren();
    this.statusEl.className = `game-client-status${this.preparedSpell ? " is-spell" : ""}`;

    if (!this.preparedSpell) {
      this.statusEl.textContent = this.statusMessage;
      this.statusEl.dataset.tone = this.statusTone;
      this.statusEl.ariaLabel = "World status";
      return;
    }

    this.statusEl.dataset.tone = this.preparedSpellError ? "error" : "default";
    this.statusEl.ariaLabel = "Prepared spell";
    this.statusEl.append(this.renderPreparedSpellStatus(this.preparedSpell));
  }

  private renderPreparedSpellStatus(spell: PreparedSpellHudState) {
    const panel = document.createElement("div");
    panel.className = "game-client-spell-status";

    const header = document.createElement("header");
    header.className = "game-client-spell-status-header";

    const title = document.createElement("strong");
    title.textContent = spell.displayName;

    const aim = document.createElement("span");
    aim.textContent = formatSpellAimType(spell.aimType);

    header.append(title, aim);

    const stats = document.createElement("dl");
    stats.className = "game-client-spell-status-stats";
    appendSpellStatusStat(stats, "Cost", String(spell.manaCost));
    if (spell.buffEffect) {
      appendSpellStatusStat(stats, "Duration", `${formatNumber(spell.buffEffect.duration ?? 0)}s`);
      appendSpellBuffStats(stats, spell.buffEffect);
    } else if ((spell.healingMax ?? 0) > 0) {
      appendSpellStatusStat(stats, "Healing", `${spell.healingMin ?? 0}-${spell.healingMax ?? 0}`);
    } else {
      appendSpellStatusStat(stats, "Damage", `${spell.damageMin}-${spell.damageMax}`);
    }
    if (spell.range > 0) {
      appendSpellStatusStat(stats, "Range", formatNumber(spell.range));
    }
    if (spell.elementalEffect) {
      appendSpellStatusStat(stats, "Effect", formatSpellElementalEffect(spell.elementalEffect));
    }

    panel.append(header, stats);

    if (this.preparedSpellError) {
      const error = document.createElement("p");
      error.className = "game-client-spell-status-error";
      error.textContent = this.preparedSpellError;
      panel.append(error);
    }

    return panel;
  }
}

function formatSpellAimType(aimType: string) {
  switch (aimType) {
    case "selected_target":
      return "Target";
    case "self":
      return "Self";
    default:
      return aimType;
  }
}

function appendSpellStatusStat(parent: HTMLDListElement, label: string, value: string) {
  const stat = document.createElement("div");
  stat.className = "game-client-spell-status-stat";
  const term = document.createElement("dt");
  term.textContent = label;
  const detail = document.createElement("dd");
  detail.textContent = value;
  stat.append(term, detail);
  parent.append(stat);
}

function activePlayerEffects(effects: PlayerStatusEffect[]) {
  const now = Date.now();
  return effects.filter((effect) => effect.expiresAtUnix <= 0 || effect.expiresAtUnix > now);
}

function activeMonsterEffects(effects: MonsterStatusEffect[]) {
  const now = Date.now();
  return effects.filter((effect) => effect.expiresAtUnix <= 0 || effect.expiresAtUnix > now);
}

function uniqueMonsterEffectTypes(effects: MonsterStatusEffect[]) {
  const effectTypes: string[] = [];
  for (const effect of effects) {
    if (effectTypes.includes(effect.effectType)) {
      continue;
    }
    effectTypes.push(effect.effectType);
  }
  return effectTypes;
}

type EffectPillTone = "buff" | "burn" | "slow" | "root" | "empty";

function createEffectPill(label: string, tone: EffectPillTone) {
  const pill = document.createElement("span");
  pill.className = `game-client-effect-pill is-${tone}`;
  pill.textContent = label;
  return pill;
}

function formatSpellElementalEffect(
  effect: NonNullable<PreparedSpellHudState["elementalEffect"]>
) {
  switch (effect.effectType) {
    case "weak_burn":
      return `Burn ${formatNumber(effect.damagePerSecond ?? 0)}/s`;
    case "weak_slow":
      return `Slow ${formatNumber(effect.slowPercent ?? 0)}%`;
    case "weak_root":
      return `Root ${formatNumber(effect.duration ?? 0)}s`;
    case "weak_push":
      return `Push ${formatNumber(effect.pushDistanceTiles ?? 0)}`;
    default:
      return effect.effectType;
  }
}

function appendSpellBuffStats(
  stats: HTMLDListElement,
  effect: NonNullable<PreparedSpellHudState["buffEffect"]>
) {
  appendSpellBuffStat(stats, "Atk Spd", effect.attackSpeedPercent);
  appendSpellBuffStat(stats, "Move", effect.movementSpeedPercent);
  appendSpellBuffStat(stats, "Defense", effect.defensePercent);
  appendSpellBuffStat(stats, "Dodge", effect.dodgeChancePercent);
  appendSpellBuffStat(stats, "Block", effect.blockChancePercent);
}

function appendSpellBuffStat(stats: HTMLDListElement, label: string, value: number | undefined) {
  if (!value) {
    return;
  }
  appendSpellStatusStat(stats, label, `+${formatNumber(value)}%`);
}

function formatMonsterEffectLabel(effectType: string) {
  switch (effectType) {
    case "burn":
      return "Burn";
    case "slow":
      return "Slow";
    case "root":
      return "Root";
    default:
      return effectType;
  }
}

function effectTone(effectType: string): EffectPillTone {
  switch (effectType) {
    case "burn":
      return "burn";
    case "slow":
      return "slow";
    case "root":
      return "root";
    default:
      return "empty";
  }
}

function formatMonsterName(monsterType: string) {
  if (!monsterType) {
    return "Monster";
  }

  return monsterType
    .split("_")
    .filter(Boolean)
    .map((part) => part[0].toUpperCase() + part.slice(1))
    .join(" ");
}
