import type { SupabaseClient, User } from "@supabase/supabase-js";

export type CharacterSummary = {
  id: string;
  name: string;
  zoneId: string;
  level: number;
  currentExperience: number;
  createdAt: string;
  updatedAt: string;
};

type CharacterRow = {
  id: string;
  name: string;
  zone_id: string;
  level: number;
  current_experience: number;
  created_at: string;
  updated_at: string;
};

export async function listCharacters(client: SupabaseClient): Promise<CharacterSummary[]> {
  const { data, error } = await client
    .from("characters")
    .select("id,name,zone_id,level,current_experience,created_at,updated_at")
    .order("created_at", { ascending: true });

  if (error) {
    throw error;
  }

  return ((data ?? []) as CharacterRow[]).map(characterFromRow);
}

export async function createCharacter(
  client: SupabaseClient,
  user: User,
  name: string
): Promise<CharacterSummary> {
  const { data, error } = await client
    .from("characters")
    .insert({
      account_id: user.id,
      name
    })
    .select("id,name,zone_id,level,current_experience,created_at,updated_at")
    .single();

  if (error) {
    throw error;
  }

  return characterFromRow(data as CharacterRow);
}

export async function deleteCharacter(
  client: SupabaseClient,
  characterId: string
): Promise<void> {
  const { error } = await client
    .from("characters")
    .delete()
    .eq("id", characterId);

  if (error) {
    throw error;
  }
}

function characterFromRow(row: CharacterRow): CharacterSummary {
  return {
    id: row.id,
    name: row.name,
    zoneId: row.zone_id,
    level: row.level,
    currentExperience: row.current_experience,
    createdAt: row.created_at,
    updatedAt: row.updated_at
  };
}
