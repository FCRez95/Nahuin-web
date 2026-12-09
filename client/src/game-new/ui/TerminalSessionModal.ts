import type {
  TerminalSessionPresentation,
  TerminalViewHandle
} from "../GameClientPageSession";

export function mountTerminalSessionModal(
  root: HTMLDivElement,
  options: {
    presentation: TerminalSessionPresentation;
    onReturnToCharacters: () => void;
  }
): TerminalViewHandle {
  const copy = terminalCopy(options.presentation);
  root.className = "game-terminal-session";
  root.innerHTML = `
    <div class="game-terminal-session-backdrop">
      <section
        class="game-terminal-session-modal"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="game-terminal-title"
        aria-describedby="game-terminal-description"
      >
        <h1 id="game-terminal-title">${copy.title}</h1>
        <p id="game-terminal-description">${copy.description}</p>
        <button type="button" data-return-to-characters>Return to character selection</button>
      </section>
    </div>
  `;

  const button = root.querySelector<HTMLButtonElement>("[data-return-to-characters]");
  if (!button) {
    root.replaceChildren();
    root.className = "";
    throw new Error("Terminal session action is missing");
  }

  button.addEventListener("click", options.onReturnToCharacters);
  button.focus();

  let destroyed = false;
  return {
    destroy() {
      if (destroyed) {
        return;
      }
      destroyed = true;
      button.removeEventListener("click", options.onReturnToCharacters);
      root.replaceChildren();
      root.className = "";
    }
  };
}

function terminalCopy(presentation: TerminalSessionPresentation) {
  switch (presentation.kind) {
    case "session_ended":
      return {
        title: "Game session ended",
        description:
          "We could not verify your sign-in. Return to character selection to enter the world again."
      };
    case "world_incompatible":
      return {
        title: "World content changed",
        description:
          "This game session has an incompatible world version. Return to character selection and enter again to load the current world."
      };
    case "persistence_pending":
      return {
        title: "Character is still saving",
        description:
          "Your latest progress is still being saved. Return to character selection and try again in a moment."
      };
    case "entry_failed":
      return {
        title: "Unable to enter the world",
        description:
          "This game session could not be started safely. Return to character selection to try again."
      };
    case "disconnected":
      return {
        title: "Connection ended",
        description:
          "This game session can no longer continue safely. Return to character selection before entering the world again."
      };
  }
}
