import type {
  LootContainerPayload,
  MonsterSnapshot,
  PlayerSnapshot
} from "../../shared/types";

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
  private lootPanelEl?: HTMLElement;
  private lootListEl?: HTMLElement;
  private pickAllButton?: HTMLButtonElement;
  private closeLootButton?: HTMLButtonElement;
  private removeBackHandler?: () => void;
  private removeLootActionHandlers?: () => void;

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
      </div>
      <section class="game-client-loot-panel" data-game-ui data-loot-panel hidden aria-label="Loot">
        <div class="game-client-loot-header">
          <h2>Loot</h2>
          <button type="button" data-close-loot>Close</button>
        </div>
        <div class="game-client-loot-list" data-loot-list></div>
        <div class="game-client-loot-actions">
          <button type="button" data-pick-all>Pick All</button>
        </div>
      </section>
      <div class="touch-joystick touch-joystick-dynamic" data-touch-joystick aria-label="Movement joystick">
        <div class="touch-joystick-knob" data-touch-joystick-knob></div>
      </div>
    `;

    this.statusEl = this.options.root.querySelector<HTMLElement>("[data-game-status]") ?? undefined;
    this.playerVitalsEl = this.options.root.querySelector<HTMLElement>("[data-player-vitals]") ?? undefined;
    this.playerNameEl = this.options.root.querySelector<HTMLElement>("[data-player-name]") ?? undefined;
    this.hpFillEl = this.options.root.querySelector<HTMLElement>("[data-hp-fill]") ?? undefined;
    this.hpValueEl = this.options.root.querySelector<HTMLElement>("[data-hp-value]") ?? undefined;
    this.manaFillEl = this.options.root.querySelector<HTMLElement>("[data-mana-fill]") ?? undefined;
    this.manaValueEl = this.options.root.querySelector<HTMLElement>("[data-mana-value]") ?? undefined;
    this.selectedTargetEl = this.options.root.querySelector<HTMLElement>("[data-selected-target]") ?? undefined;
    this.lootPanelEl = this.options.root.querySelector<HTMLElement>("[data-loot-panel]") ?? undefined;
    this.lootListEl = this.options.root.querySelector<HTMLElement>("[data-loot-list]") ?? undefined;
    this.pickAllButton = this.options.root.querySelector<HTMLButtonElement>("[data-pick-all]") ?? undefined;
    this.closeLootButton = this.options.root.querySelector<HTMLButtonElement>("[data-close-loot]") ?? undefined;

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

  setLootContainer(payload: LootContainerPayload | undefined) {
    if (!this.lootPanelEl || !this.lootListEl) {
      return;
    }

    this.lootPanelEl.hidden = !payload;
    this.lootListEl.replaceChildren();

    if (!payload) {
      if (this.pickAllButton) {
        this.pickAllButton.disabled = true;
      }
      return;
    }

    const items = payload.items ?? [];
    if (this.pickAllButton) {
      this.pickAllButton.disabled = items.length === 0;
    }

    if (items.length === 0) {
      const empty = document.createElement("p");
      empty.className = "game-client-loot-empty";
      empty.textContent = "Empty";
      this.lootListEl.append(empty);
      return;
    }

    for (const item of items) {
      const row = document.createElement("div");
      row.className = "game-client-loot-item";

      const name = document.createElement("span");
      name.textContent = item.name;

      const quantity = document.createElement("strong");
      quantity.textContent = String(item.quantity);

      row.append(name, quantity);
      this.lootListEl.append(row);
    }
  }

  bindLootActions(options: {
    onPickAll: () => void;
    onClose: () => void;
  }) {
    this.removeLootActionHandlers?.();

    const onPickAll = () => {
      options.onPickAll();
    };
    const onClose = () => {
      options.onClose();
    };

    this.pickAllButton?.addEventListener("click", onPickAll);
    this.closeLootButton?.addEventListener("click", onClose);
    this.removeLootActionHandlers = () => {
      this.pickAllButton?.removeEventListener("click", onPickAll);
      this.closeLootButton?.removeEventListener("click", onClose);
    };
  }

  destroy() {
    this.removeBackHandler?.();
    this.removeBackHandler = undefined;
    this.removeLootActionHandlers?.();
    this.removeLootActionHandlers = undefined;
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
