import type { SupabaseClient, User } from "@supabase/supabase-js";

export type CharacterSummary = {
  id: string;
  name: string;
  zoneId: string;
  isFirstLogin: boolean;
  level: number;
  currentExperience: number;
  createdAt: string;
  updatedAt: string;
};

export const ROOKGUARD_STARTER_ZONE_ID = "rookguard_zone1";
export const ROOKGUARD_STARTER_POSITION = {
  x: 7,
  y: 4
};

type CharacterRow = {
  id: string;
  name: string;
  zone_id: string;
  is_first_login: boolean;
  level: number;
  current_experience: number;
  created_at: string;
  updated_at: string;
};

export async function listCharacters(client: SupabaseClient): Promise<CharacterSummary[]> {
  const { data, error } = await client
    .from("characters")
    .select("id,name,zone_id,is_first_login,level,current_experience,created_at,updated_at")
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
      name,
      zone_id: ROOKGUARD_STARTER_ZONE_ID,
      position_x: ROOKGUARD_STARTER_POSITION.x,
      position_y: ROOKGUARD_STARTER_POSITION.y,
      is_first_login: true
    })
    .select("id,name,zone_id,is_first_login,level,current_experience,created_at,updated_at")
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

export async function markCharacterFirstLoginSeen(
  client: SupabaseClient,
  characterId: string
): Promise<void> {
  const { error } = await client.rpc("mark_character_first_login_seen", {
    p_character_id: characterId
  });

  if (error) {
    throw error;
  }
}

function characterFromRow(row: CharacterRow): CharacterSummary {
  return {
    id: row.id,
    name: row.name,
    zoneId: row.zone_id,
    isFirstLogin: row.is_first_login,
    level: row.level,
    currentExperience: row.current_experience,
    createdAt: row.created_at,
    updatedAt: row.updated_at
  };
}
