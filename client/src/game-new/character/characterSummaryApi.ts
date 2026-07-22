import type { CharacterSummaryResponse } from "../../shared/types";

export async function fetchCharacterSummary(
  playerId: string,
  accessToken: string,
  signal?: AbortSignal
): Promise<CharacterSummaryResponse> {
  const response = await fetch(
    `/dev/player/character-summary?playerId=${encodeURIComponent(playerId)}`,
    { signal, headers: { Authorization: `Bearer ${accessToken}` } }
  );

  if (!response.ok) {
    throw new Error(await responseText(response));
  }

  return response.json() as Promise<CharacterSummaryResponse>;
}

export type CharacterSummaryLoader = (
  playerId: string,
  signal?: AbortSignal
) => Promise<CharacterSummaryResponse>;

export function createCharacterSummaryLoader(
  getAccessToken: () => Promise<string | undefined>
): CharacterSummaryLoader {
  return async (playerId, signal) => {
    const accessToken = await getAccessToken();
    if (!accessToken) {
      throw new Error("Your session has expired. Sign in again.");
    }
    return fetchCharacterSummary(playerId, accessToken, signal);
  };
}

async function responseText(response: Response) {
  const text = await response.text();
  if (text.trim()) {
    return text.trim();
  }

  return `Character summary request failed (${response.status})`;
}
