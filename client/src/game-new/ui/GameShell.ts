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
import { MagicPanel, type MagicPanelActions, type MagicPanelState } from "./MagicPanel";

export type GameShellOptions = {
  root: HTMLDivElement;
  characterId: string;
  onBackToCharacters: () => void | Promise<void>;
};

export class GameShell {
  private statusEl?: HTMLElement;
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
        <p class="game-client-status" data-game-ui data-game-status role="status"></p>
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
}
