export type NewGameClientPageOptions = {
  characterId: string;
  onBackToCharacters: () => void | Promise<void>;
};

export function createNewGameClientPage(
  root: HTMLDivElement,
  options: NewGameClientPageOptions
) {
  root.className = "new-game-shell";
  root.innerHTML = `
    <main class="new-game-view">
      <section class="new-game-panel" aria-labelledby="new-game-title">
        <p class="auth-kicker">Nahuin</p>
        <h1 id="new-game-title">Game Client</h1>
        <p class="new-game-copy">New Pixi client route ready.</p>
        <div class="new-game-meta">
          <span>Selected character</span>
          <strong>${escapeHtml(options.characterId)}</strong>
        </div>
        <button type="button" data-back-to-characters>Characters</button>
      </section>
    </main>
  `;

  root.querySelector<HTMLButtonElement>("[data-back-to-characters]")?.addEventListener(
    "click",
    () => {
      void options.onBackToCharacters();
    }
  );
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
