import type { CharacterSummaryResponse } from "../../shared/types";

export async function fetchCharacterSummary(
  playerId: string,
  signal?: AbortSignal
): Promise<CharacterSummaryResponse> {
  const response = await fetch(
    `/dev/player/character-summary?playerId=${encodeURIComponent(playerId)}`,
    { signal }
  );

  if (!response.ok) {
    throw new Error(await responseText(response));
  }

  return response.json() as Promise<CharacterSummaryResponse>;
}

async function responseText(response: Response) {
  const text = await response.text();
  if (text.trim()) {
    return text.trim();
  }

  return `Character summary request failed (${response.status})`;
}
