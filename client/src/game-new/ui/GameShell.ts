import type {
  LootContainerPayload,
  MonsterSnapshot,
  PlayerSnapshot,
  SpellCreatedMessage
} from "../../shared/types";
import {
  CharacterModal,
  type CharacterModalActions,
  type CharacterModalState
} from "./CharacterModal";
import { LootModal, type LootModalActions } from "./LootModal";
import { MagicPanel, type MagicPanelActions, type MagicPanelState } from "./MagicPanel";
import { formatNumber } from "./itemDetails";

type PreparedSpellHudState = SpellCreatedMessage["payload"];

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
  private hpFillEl?: HTMLElement;
  private hpValueEl?: HTMLElement;
  private manaFillEl?: HTMLElement;
  private manaValueEl?: HTMLElement;
  private selectedTargetEl?: HTMLElement;
  private targetHpFillEl?: HTMLElement;
  private targetHpValueEl?: HTMLElement;
  private lootModal?: LootModal;
  private characterModal?: CharacterModal;
  private magicPanel?: MagicPanel;
  private removeBackHandler?: () => void;

  constructor(private readonly options: GameShellOptions) {}

  mount() {
    this.options.root.className = "game-client-shell";
    this.options.root.innerHTML = `
      <div class="game-client-stage" data-game-stage></div>
      <div class="game-client-overlay">
        <button type="button" class="game-client-back" data-game-ui data-back-to-characters>Back</button>
        <div class="game-client-hud-row">
          <section class="game-client-panel" data-game-ui data-player-vitals hidden aria-label="Player status">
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
          </section>
          <section class="game-client-target-panel" data-game-ui data-selected-target hidden aria-label="Selected target">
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
          </section>
        </div>
        <section class="game-client-status" data-game-ui data-game-status role="status"></section>
        <button type="button" class="game-client-character-button" data-game-ui data-open-character aria-label="Character">
          <img src="/assets/ui/character_btn.png" alt="" draggable="false" />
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

    this.statusEl = this.options.root.querySelector<HTMLElement>("[data-game-status]") ?? undefined;
    this.playerVitalsEl = this.options.root.querySelector<HTMLElement>("[data-player-vitals]") ?? undefined;
    this.hpFillEl = this.options.root.querySelector<HTMLElement>("[data-hp-fill]") ?? undefined;
    this.hpValueEl = this.options.root.querySelector<HTMLElement>("[data-hp-value]") ?? undefined;
    this.manaFillEl = this.options.root.querySelector<HTMLElement>("[data-mana-fill]") ?? undefined;
    this.manaValueEl = this.options.root.querySelector<HTMLElement>("[data-mana-value]") ?? undefined;
    this.selectedTargetEl = this.options.root.querySelector<HTMLElement>("[data-selected-target]") ?? undefined;
    this.targetHpFillEl = this.options.root.querySelector<HTMLElement>("[data-target-hp-fill]") ?? undefined;
    this.targetHpValueEl = this.options.root.querySelector<HTMLElement>("[data-target-hp-value]") ?? undefined;

    const backButton = this.options.root.querySelector<HTMLButtonElement>(
      "[data-back-to-characters]"
    );
    const onClick = () => {
      void this.options.onBackToCharacters();
    };
    backButton?.addEventListener("click", onClick);
    this.removeBackHandler = () => {
      backButton?.removeEventListener("click", onClick);
    };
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

  setPlayer(player: PlayerSnapshot | undefined) {
    if (!this.playerVitalsEl) {
      return;
    }

    if (!player) {
      this.playerVitalsEl.hidden = true;
      return;
    }

    this.playerVitalsEl.hidden = false;
    this.updateResource(this.hpFillEl, this.hpValueEl, player.currentHp, player.stats.maxHp);
    this.updateResource(this.manaFillEl, this.manaValueEl, player.currentMana, player.stats.maxMana);
  }

  setSelectedTarget(monster: MonsterSnapshot | undefined) {
    if (!this.selectedTargetEl) {
      return;
    }

    if (!monster) {
      this.selectedTargetEl.hidden = true;
      return;
    }

    this.selectedTargetEl.hidden = false;
    const targetNameEl = this.selectedTargetEl.querySelector<HTMLElement>("[data-target-name]");
    if (targetNameEl) {
      targetNameEl.textContent = monster.monsterType;
    }
    this.updateResource(
      this.targetHpFillEl,
      this.targetHpValueEl,
      monster.currentHp,
      monster.maxHp
    );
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

  bindCharacterActions(options: CharacterModalActions) {
    this.characterModal?.bindActions(options);
  }

  setMagicState(state: MagicPanelState) {
    this.magicPanel?.setState(state);
  }

  bindMagicActions(options: MagicPanelActions) {
    this.magicPanel?.bindActions(options);
  }

  destroy() {
    this.removeBackHandler?.();
    this.removeBackHandler = undefined;
    this.lootModal?.destroy();
    this.lootModal = undefined;
    this.characterModal?.destroy();
    this.characterModal = undefined;
    this.magicPanel?.destroy();
    this.magicPanel = undefined;
    this.options.root.replaceChildren();
    this.options.root.className = "";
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
    if ((spell.healingMax ?? 0) > 0) {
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
  const term = document.createElement("dt");
  term.textContent = label;
  const detail = document.createElement("dd");
  detail.textContent = value;
  parent.append(term, detail);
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
