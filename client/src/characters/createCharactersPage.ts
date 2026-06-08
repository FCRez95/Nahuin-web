import type { Session, SupabaseClient } from "@supabase/supabase-js";
import {
  createCharacter,
  deleteCharacter,
  listCharacters,
  type CharacterSummary
} from "./characterRepository";
import { activateMobileGameMode } from "../game-new/mobile/MobileGameMode";

export type CharactersPageOptions = {
  supabase: SupabaseClient;
  session: Session;
  onEnterWorld: (character: CharacterSummary) => void | Promise<void>;
  onSignOut: () => void | Promise<void>;
};

export function createCharactersPage(root: HTMLDivElement, options: CharactersPageOptions) {
  let characters: CharacterSummary[] = [];
  let selectedCharacterId: string | undefined;
  let createFormVisible = false;
  const usesMobileGameMode = isTouchDevice();
  const mobileGameMode = usesMobileGameMode
    ? activateMobileGameMode(root, { immersive: false })
    : undefined;

  const setShellClass = () => {
    const fallbackClass = root.classList.contains("is-mobile-landscape-fallback")
      ? " is-mobile-landscape-fallback"
      : "";
    const mobileClass = usesMobileGameMode ? " is-mobile-game-mode" : "";
    root.className = `characters-shell${mobileClass}${fallbackClass}`;
  };

  const render = () => {
    const selectedCharacter = characters.find((character) => character.id === selectedCharacterId);

    setShellClass();
    root.innerHTML = `
      <main class="characters-view">
        <section class="characters-panel" aria-labelledby="characters-title">
          <header class="characters-header">
            <div>
              <p class="auth-kicker">Nahuin</p>
              <h1 id="characters-title">Characters</h1>
            </div>
            <button type="button" class="ghost-button" data-sign-out>Sign out</button>
          </header>
          <div class="characters-toolbar">
            <p data-character-count>${characters.length} character${characters.length === 1 ? "" : "s"}</p>
            <button type="button" data-show-create>Create Character</button>
          </div>
          <form class="character-create-form" data-create-form ${createFormVisible ? "" : "hidden"}>
            <label>
              <span>Name</span>
              <input type="text" name="name" autocomplete="off" minlength="3" maxlength="24" required />
            </label>
            <div>
              <button type="button" class="ghost-button" data-cancel-create>Cancel</button>
              <button type="submit">Create</button>
            </div>
          </form>
          <div class="characters-list" data-characters-list>
            ${characters.length === 0 ? emptyStateMarkup() : characters.map((character) => characterMarkup(character, character.id === selectedCharacterId)).join("")}
          </div>
          <div class="character-actions" data-character-actions ${selectedCharacter ? "" : "hidden"}>
            <button type="button" data-enter-world ${selectedCharacter ? "" : "disabled"}>Enter World</button>
            <button type="button" class="danger-button" data-delete-character ${selectedCharacter ? "" : "disabled"}>Delete Character</button>
          </div>
          <p class="auth-message" data-character-message role="status"></p>
        </section>
      </main>
    `;

    bindEvents(selectedCharacter);
  };

  const bindEvents = (selectedCharacter: CharacterSummary | undefined) => {
    const messageEl = requireEl<HTMLParagraphElement>(root, "[data-character-message]");

    requireEl<HTMLButtonElement>(root, "[data-sign-out]").addEventListener("click", async () => {
      await options.supabase.auth.signOut();
      await options.onSignOut();
    });

    requireEl<HTMLButtonElement>(root, "[data-show-create]").addEventListener("click", () => {
      createFormVisible = true;
      render();
      root.querySelector<HTMLInputElement>("input[name='name']")?.focus();
    });

    root.querySelector<HTMLButtonElement>("[data-cancel-create]")?.addEventListener("click", () => {
      createFormVisible = false;
      render();
    });

    root.querySelector<HTMLFormElement>("[data-create-form]")?.addEventListener("submit", async (event) => {
      event.preventDefault();
      const form = event.currentTarget;
      if (!(form instanceof HTMLFormElement)) {
        return;
      }

      const formData = new FormData(form);
      const name = String(formData.get("name") ?? "").trim();

      setMessage(messageEl, "", "neutral");
      setFormDisabled(form, true);

      try {
        const character = await createCharacter(options.supabase, options.session.user, name);
        characters = [...characters, character];
        selectedCharacterId = character.id;
        createFormVisible = false;
        render();
      } catch (error) {
        setMessage(messageEl, errorMessage(error, "Could not create character"), "error");
        setFormDisabled(form, false);
      }
    });

    for (const item of root.querySelectorAll<HTMLButtonElement>("[data-character-id]")) {
      item.addEventListener("click", () => {
        selectedCharacterId = item.dataset.characterId;
        render();
      });
    }

    root.querySelector<HTMLButtonElement>("[data-enter-world]")?.addEventListener("click", async () => {
      if (!selectedCharacter) {
        return;
      }

      await options.onEnterWorld(selectedCharacter);
    });

    root.querySelector<HTMLButtonElement>("[data-delete-character]")?.addEventListener("click", async () => {
      if (!selectedCharacter) {
        return;
      }

      const confirmed = window.confirm(`Delete ${selectedCharacter.name}?`);
      if (!confirmed) {
        return;
      }

      setMessage(messageEl, "", "neutral");

      try {
        await deleteCharacter(options.supabase, selectedCharacter.id);
        if (window.localStorage.getItem("nahuin.selectedCharacterId") === selectedCharacter.id) {
          window.localStorage.removeItem("nahuin.selectedCharacterId");
        }
        characters = characters.filter((character) => character.id !== selectedCharacter.id);
        selectedCharacterId = undefined;
        render();
      } catch (error) {
        setMessage(messageEl, errorMessage(error, "Could not delete character"), "error");
      }
    });
  };

  const load = async () => {
    setShellClass();
    root.innerHTML = `
      <main class="characters-view">
        <section class="characters-panel">
          <p class="auth-kicker">Nahuin</p>
          <h1>Characters</h1>
          <p class="auth-message">Loading characters</p>
        </section>
      </main>
    `;

    try {
      characters = await listCharacters(options.supabase);
      render();
    } catch (error) {
      root.innerHTML = `
        <main class="characters-view">
          <section class="characters-panel">
            <p class="auth-kicker">Nahuin</p>
            <h1>Characters</h1>
            <p class="auth-message" data-tone="error">${escapeHtml(errorMessage(error, "Could not load characters"))}</p>
          </section>
        </main>
      `;
    }
  };

  void load();

  return () => {
    mobileGameMode?.destroy();
  };
}

function characterMarkup(character: CharacterSummary, selected: boolean) {
  return `
    <button type="button" class="character-row ${selected ? "is-selected" : ""}" data-character-id="${character.id}">
      <span>
        <strong>${escapeHtml(character.name)}</strong>
        <small>${escapeHtml(character.zoneId)}</small>
      </span>
      <span>Level ${character.level}</span>
    </button>
  `;
}

function emptyStateMarkup() {
  return `
    <div class="characters-empty">
      <p>No characters yet.</p>
    </div>
  `;
}

function setFormDisabled(form: HTMLFormElement, disabled: boolean) {
  for (const element of form.elements) {
    if (element instanceof HTMLInputElement || element instanceof HTMLButtonElement) {
      element.disabled = disabled;
    }
  }
}

function setMessage(
  element: HTMLElement,
  message: string,
  tone: "neutral" | "success" | "error"
) {
  element.textContent = message;
  element.dataset.tone = tone;
}

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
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

function requireEl<T extends HTMLElement>(root: HTMLElement, selector: string): T {
  const element = root.querySelector<T>(selector);
  if (!element) {
    throw new Error(`Missing element ${selector}`);
  }
  return element;
}

function isTouchDevice() {
  return navigator.maxTouchPoints > 0 || window.matchMedia("(pointer: coarse)").matches;
}
