export type GameShellOptions = {
  root: HTMLDivElement;
  characterId: string;
  onBackToCharacters: () => void | Promise<void>;
};

export class GameShell {
  private statusEl?: HTMLElement;
  private removeBackHandler?: () => void;

  constructor(private readonly options: GameShellOptions) {}

  mount() {
    this.options.root.className = "game-client-shell";
    this.options.root.innerHTML = `
      <div class="game-client-stage" data-game-stage></div>
      <div class="game-client-overlay">
        <button type="button" class="game-client-back" data-back-to-characters>Back</button>
        <section class="game-client-panel" aria-label="Game status">
          <div>
            <p class="game-client-kicker">Nahuin</p>
            <h1>Entering World</h1>
          </div>
          <div class="game-client-meta">
            <span>Character</span>
            <strong>${escapeHtml(this.options.characterId)}</strong>
          </div>
          <p class="game-client-status" data-game-status>Booting renderer</p>
        </section>
      </div>
      <div class="touch-joystick touch-joystick-dynamic" data-touch-joystick aria-label="Movement joystick">
        <div class="touch-joystick-knob" data-touch-joystick-knob></div>
      </div>
    `;

    this.statusEl = this.options.root.querySelector<HTMLElement>("[data-game-status]") ?? undefined;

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

  destroy() {
    this.removeBackHandler?.();
    this.removeBackHandler = undefined;
    this.options.root.replaceChildren();
    this.options.root.className = "";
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
