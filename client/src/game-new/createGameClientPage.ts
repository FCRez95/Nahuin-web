import { GameClient } from "./GameClient";

export type GameClientPageOptions = {
  characterId: string;
  onBackToCharacters: () => void | Promise<void>;
};

export function createGameClientPage(
  root: HTMLDivElement,
  options: GameClientPageOptions
) {
  const client = new GameClient({
    root,
    characterId: options.characterId,
    onBackToCharacters: options.onBackToCharacters
  });

  void client.start().catch((error: unknown) => {
    console.error(error);
  });

  return () => {
    client.destroy();
  };
}
