import { GameClient } from "./GameClient";
import { GameClientPageSession } from "./GameClientPageSession";
import { createCharacterSummaryLoader } from "./character/characterSummaryApi";
import type { AccessTokenSubscription } from "./network/GameConnection";
import { mountTerminalSessionModal } from "./ui/TerminalSessionModal";

export type GameClientPageOptions = {
  characterId: string;
  accessToken: string;
  subscribeToAccessToken: AccessTokenSubscription;
  getAccessToken: () => Promise<string | undefined>;
  isFirstLogin: boolean;
  onFirstLoginSeen?: () => void | Promise<void>;
  onBackToCharacters: () => void | Promise<void>;
};

export function createGameClientPage(
  root: HTMLDivElement,
  options: GameClientPageOptions
) {
  const session = new GameClientPageSession({
    createClient: (onTerminal) =>
      new GameClient({
        root,
        characterId: options.characterId,
        accessToken: options.accessToken,
        subscribeToAccessToken: options.subscribeToAccessToken,
        loadCharacterSummary: createCharacterSummaryLoader(options.getAccessToken),
        isFirstLogin: options.isFirstLogin,
        onFirstLoginSeen: options.onFirstLoginSeen,
        onBackToCharacters: options.onBackToCharacters,
        onTerminal
      }),
    mountTerminalView: (terminalOptions) =>
      mountTerminalSessionModal(root, terminalOptions)
  }, options.onBackToCharacters);

  session.start();

  return () => {
    session.dispose();
  };
}
