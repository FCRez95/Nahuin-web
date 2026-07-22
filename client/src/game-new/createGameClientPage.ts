import { GameClient } from "./GameClient";
import { createCharacterSummaryLoader } from "./character/characterSummaryApi";

export type GameClientPageOptions = {
  characterId: string;
  accessToken: string;
  getAccessToken: () => Promise<string | undefined>;
  isFirstLogin: boolean;
  onFirstLoginSeen?: () => void | Promise<void>;
  onBackToCharacters: () => void | Promise<void>;
};

export function createGameClientPage(
  root: HTMLDivElement,
  options: GameClientPageOptions
) {
  const client = new GameClient({
    root,
    characterId: options.characterId,
    accessToken: options.accessToken,
    loadCharacterSummary: createCharacterSummaryLoader(options.getAccessToken),
    isFirstLogin: options.isFirstLogin,
    onFirstLoginSeen: options.onFirstLoginSeen,
    onBackToCharacters: options.onBackToCharacters
  });

  void client.start().catch((error: unknown) => {
    console.error(error);
  });

  return () => {
    client.destroy();
  };
}
