export type TerminalSessionPresentation =
  | { kind: "disconnected" }
  | { kind: "session_ended" }
  | { kind: "entry_failed" }
  | { kind: "persistence_pending" }
  | { kind: "world_incompatible" };

export type GameClientLike = {
  start(): Promise<void>;
  destroy(): void;
};

export type TerminalViewHandle = {
  destroy(): void;
};

export type GameClientPageSessionDependencies = {
  createClient: (
    onTerminal: (presentation: TerminalSessionPresentation) => void
  ) => GameClientLike;
  mountTerminalView: (options: {
    presentation: TerminalSessionPresentation;
    onReturnToCharacters: () => void;
  }) => TerminalViewHandle;
};

export class GameClientPageSession {
  private state: "active" | "terminal" | "disposed" = "active";
  private readonly client: GameClientLike;
  private terminalView?: TerminalViewHandle;
  private returnInvoked = false;

  constructor(
    private readonly dependencies: GameClientPageSessionDependencies,
    private readonly onBackToCharacters: () => void | Promise<void>
  ) {
    this.client = dependencies.createClient((presentation) => this.terminate(presentation));
  }

  start() {
    void this.client.start().catch((error: unknown) => {
      console.error(error);
      this.terminate({ kind: "entry_failed" });
    });
  }

  dispose() {
    if (this.state === "disposed") {
      return;
    }

    const previousState = this.state;
    this.state = "disposed";
    if (previousState === "active") {
      this.client.destroy();
    }
    this.terminalView?.destroy();
    this.terminalView = undefined;
  }

  private terminate(presentation: TerminalSessionPresentation) {
    if (this.state !== "active") {
      return;
    }

    this.state = "terminal";
    this.client.destroy();
    this.terminalView = this.dependencies.mountTerminalView({
      presentation,
      onReturnToCharacters: () => this.returnToCharacters()
    });
  }

  private returnToCharacters() {
    if (this.state !== "terminal" || this.returnInvoked) {
      return;
    }

    this.returnInvoked = true;
    void this.onBackToCharacters();
  }
}
