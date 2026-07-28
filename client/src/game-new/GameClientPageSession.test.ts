import { describe, expect, it, vi } from "vitest";
import {
  GameClientPageSession,
  type TerminalSessionPresentation,
  type TerminalViewHandle
} from "./GameClientPageSession";

describe("GameClientPageSession", () => {
  it("destroys the client before mounting one terminal view", () => {
    const events: string[] = [];
    let terminate!: (presentation: TerminalSessionPresentation) => void;
    const client = {
      start: vi.fn(async () => {}),
      destroy: vi.fn(() => events.push("destroy-client"))
    };
    const view = { destroy: vi.fn(() => events.push("destroy-view")) };
    const mountTerminalView = vi.fn(
      (_options: {
        presentation: TerminalSessionPresentation;
        onReturnToCharacters: () => void;
      }): TerminalViewHandle => {
      events.push("mount-view");
      return view;
      }
    );
    const session = new GameClientPageSession(
      {
        createClient: (onTerminal) => {
          terminate = onTerminal;
          return client;
        },
        mountTerminalView
      },
      vi.fn()
    );

    session.start();
    terminate({ kind: "disconnected" });
    terminate({ kind: "entry_failed" });

    expect(events).toEqual(["destroy-client", "mount-view"]);
    expect(mountTerminalView).toHaveBeenCalledTimes(1);
    expect(mountTerminalView.mock.calls[0]?.[0].presentation).toEqual({
      kind: "disconnected"
    });

    session.dispose();
    session.dispose();
    expect(client.destroy).toHaveBeenCalledTimes(1);
    expect(view.destroy).toHaveBeenCalledTimes(1);
  });

  it("invokes return-to-characters once without exposing a save action", () => {
    let terminate!: (presentation: TerminalSessionPresentation) => void;
    let returnToCharacters!: () => void;
    const onBackToCharacters = vi.fn();
    const session = new GameClientPageSession(
      {
        createClient: (onTerminal) => {
          terminate = onTerminal;
          return { start: async () => {}, destroy: vi.fn() };
        },
        mountTerminalView: (options) => {
          returnToCharacters = options.onReturnToCharacters;
          expect(Object.keys(options).sort()).toEqual([
            "onReturnToCharacters",
            "presentation"
          ]);
          return { destroy: vi.fn() };
        }
      },
      onBackToCharacters
    );

    terminate({ kind: "persistence_pending" });
    returnToCharacters();
    returnToCharacters();

    expect(onBackToCharacters).toHaveBeenCalledTimes(1);
  });

  it("disposes an active client idempotently and ignores stale termination", () => {
    let terminate!: (presentation: TerminalSessionPresentation) => void;
    const client = { start: vi.fn(async () => {}), destroy: vi.fn() };
    const mountTerminalView = vi.fn(() => ({ destroy: vi.fn() }));
    const session = new GameClientPageSession(
      {
        createClient: (onTerminal) => {
          terminate = onTerminal;
          return client;
        },
        mountTerminalView
      },
      vi.fn()
    );

    session.dispose();
    session.dispose();
    terminate({ kind: "disconnected" });

    expect(client.destroy).toHaveBeenCalledTimes(1);
    expect(mountTerminalView).not.toHaveBeenCalled();
  });
});
