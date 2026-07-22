import { afterEach, describe, expect, it, vi } from "vitest";
import { createCharacterSummaryLoader } from "./characterSummaryApi";

afterEach(() => vi.unstubAllGlobals());

describe("createCharacterSummaryLoader", () => {
  it("obtains the current token for every request", async () => {
    const tokens = ["first", "rotated"];
    const getAccessToken = vi.fn(async () => tokens.shift());
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => new Response("{}", { status: 200, headers: { "Content-Type": "application/json" } }));
    vi.stubGlobal("fetch", fetchMock);
    const load = createCharacterSummaryLoader(getAccessToken);
    await load("player");
    await load("player");
    expect(getAccessToken).toHaveBeenCalledTimes(2);
    expect((fetchMock.mock.calls[0][1] as RequestInit).headers).toEqual({ Authorization: "Bearer first" });
    expect((fetchMock.mock.calls[1][1] as RequestInit).headers).toEqual({ Authorization: "Bearer rotated" });
  });

  it("fails before fetch when there is no current session", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const load = createCharacterSummaryLoader(async () => undefined);
    await expect(load("player")).rejects.toThrow("session has expired");
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
