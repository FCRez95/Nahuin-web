import { GameClient } from "./GameClient";

export type GameClientPageOptions = {
  characterId: string;
  accessToken: string;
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
    onBackToCharacters: options.onBackToCharacters
  });

  void client.start().catch((error: unknown) => {
    console.error(error);
  });

  return () => {
    client.destroy();
  };
}
