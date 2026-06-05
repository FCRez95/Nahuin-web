import type {
  LootContainerPayload,
  MonsterSnapshot,
  PlayerSnapshot
} from "../../shared/types";
import {
  CharacterModal,
  type CharacterModalActions,
  type CharacterModalState
} from "./CharacterModal";
import { LootModal, type LootModalActions } from "./LootModal";

export type GameShellOptions = {
  root: HTMLDivElement;
  characterId: string;
  onBackToCharacters: () => void | Promise<void>;
};

export class GameShell {
  private statusEl?: HTMLElement;
  private playerVitalsEl?: HTMLElement;
  private playerNameEl?: HTMLElement;
  private hpFillEl?: HTMLElement;
  private hpValueEl?: HTMLElement;
  private manaFillEl?: HTMLElement;
  private manaValueEl?: HTMLElement;
  private selectedTargetEl?: HTMLElement;
  private lootModal?: LootModal;
  private characterModal?: CharacterModal;
  private removeBackHandler?: () => void;

  constructor(private readonly options: GameShellOptions) {}

  mount() {
    this.options.root.className = "game-client-shell";
    this.options.root.innerHTML = `
      <div class="game-client-stage" data-game-stage></div>
      <div class="game-client-overlay">
        <button type="button" class="game-client-back" data-game-ui data-back-to-characters>Back</button>
        <section class="game-client-panel" data-game-ui aria-label="Game status">
          <div>
            <p class="game-client-kicker">Nahuin</p>
            <h1>Entering World</h1>
          </div>
          <div class="game-client-meta">
            <span>Character</span>
            <strong>${escapeHtml(this.options.characterId)}</strong>
          </div>
          <div class="game-client-vitals" data-player-vitals hidden>
            <div class="game-client-resource">
              <div class="game-client-resource-row">
                <span data-player-name>Character</span>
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
            <div class="game-client-target" data-selected-target>No target</div>
          </div>
          <p class="game-client-status" data-game-status>Booting renderer</p>
        </section>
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

    this.statusEl = this.options.root.querySelector<HTMLElement>("[data-game-status]") ?? undefined;
    this.playerVitalsEl = this.options.root.querySelector<HTMLElement>("[data-player-vitals]") ?? undefined;
    this.playerNameEl = this.options.root.querySelector<HTMLElement>("[data-player-name]") ?? undefined;
    this.hpFillEl = this.options.root.querySelector<HTMLElement>("[data-hp-fill]") ?? undefined;
    this.hpValueEl = this.options.root.querySelector<HTMLElement>("[data-hp-value]") ?? undefined;
    this.manaFillEl = this.options.root.querySelector<HTMLElement>("[data-mana-fill]") ?? undefined;
    this.manaValueEl = this.options.root.querySelector<HTMLElement>("[data-mana-value]") ?? undefined;
    this.selectedTargetEl = this.options.root.querySelector<HTMLElement>("[data-selected-target]") ?? undefined;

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
    if (!this.statusEl) {
      return;
    }

    this.statusEl.textContent = message;
    this.statusEl.dataset.tone = tone;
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
    if (this.playerNameEl) {
      this.playerNameEl.textContent = `${player.name} L${player.characterLevel.level}`;
    }
    this.updateResource(this.hpFillEl, this.hpValueEl, player.currentHp, player.stats.maxHp);
    this.updateResource(this.manaFillEl, this.manaValueEl, player.currentMana, player.stats.maxMana);
  }

  setSelectedTarget(monster: MonsterSnapshot | undefined) {
    if (!this.selectedTargetEl) {
      return;
    }

    if (!monster) {
      this.selectedTargetEl.textContent = "No target";
      this.selectedTargetEl.dataset.active = "false";
      return;
    }

    this.selectedTargetEl.textContent =
      `${monster.monsterType} ${monster.currentHp}/${monster.maxHp}`;
    this.selectedTargetEl.dataset.active = "true";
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

  destroy() {
    this.removeBackHandler?.();
    this.removeBackHandler = undefined;
    this.lootModal?.destroy();
    this.lootModal = undefined;
    this.characterModal?.destroy();
    this.characterModal = undefined;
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
}

function escapeHtml(value: string) {
  return value.replace(/[&<>"']/g, (character) => {
    switch (character) {
      case "&":
        return "&amp;";
      case "<":
        return "&lt;";
      case ">":
        return "&gt;";
      case "\"":
        return "&quot;";
      case "'":
        return "&#39;";
      default:
        return character;
    }
  });
}
