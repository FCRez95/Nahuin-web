alter table public.characters
  add column persistence_revision bigint not null default 0,
  add column persistence_lineage_id uuid,
  add column persistence_snapshot_digest text,
  add constraint characters_persistence_revision_nonnegative check (
    persistence_revision >= 0
  ),
  add constraint characters_persistence_snapshot_identity check (
    (
      persistence_revision = 0
      and persistence_lineage_id is null
      and persistence_snapshot_digest is null
    )
    or
    (
      persistence_revision > 0
      and persistence_lineage_id is not null
      and persistence_snapshot_digest ~ '^[0-9a-f]{64}$'
    )
  );

alter function public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, integer, double precision, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) rename to save_runtime_character_state_unversioned;

revoke all on function public.save_runtime_character_state_unversioned(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, integer, double precision, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) from public, anon, authenticated, service_role;

create function public.save_runtime_character_state(
  p_character_id uuid,
  p_persistence_revision bigint,
  p_expected_persisted_revision bigint,
  p_persistence_lineage_id uuid,
  p_persistence_snapshot_digest text,
  p_zone_id text,
  p_position_x double precision,
  p_position_y double precision,
  p_level integer,
  p_current_experience integer,
  p_current_hp integer,
  p_current_mana integer,
  p_coins integer,
  p_magic_specialization_points integer,
  p_running_distance_remainder double precision,
  p_skills jsonb,
  p_equipment jsonb,
  p_inventory jsonb,
  p_elemental_marks jsonb,
  p_magic_paths jsonb,
  p_learned_magic_marks jsonb,
  p_quests jsonb
)
returns table (
  persisted_revision bigint,
  applied boolean,
  covered boolean,
  conflict_reason text
)
language plpgsql
security definer
set search_path = public
as $$
declare
  stored_revision bigint;
  stored_lineage_id uuid;
  stored_snapshot_digest text;
begin
  if p_persistence_revision is null
     or p_persistence_revision <= 0
     or p_expected_persisted_revision is null
     or p_expected_persisted_revision < 0
     or p_expected_persisted_revision > p_persistence_revision
     or p_persistence_lineage_id is null
     or p_persistence_snapshot_digest is null
     or p_persistence_snapshot_digest !~ '^[0-9a-f]{64}$' then
    raise exception 'invalid_persistence_identity';
  end if;

  select
    characters.persistence_revision,
    characters.persistence_lineage_id,
    characters.persistence_snapshot_digest
  into
    stored_revision,
    stored_lineage_id,
    stored_snapshot_digest
  from public.characters
  where id = p_character_id
  for update;

  if not found then
    raise exception 'character_not_found';
  end if;

  if p_persistence_revision = stored_revision then
    if p_persistence_snapshot_digest is not distinct from stored_snapshot_digest then
      return query select stored_revision, false, true, null::text;
    else
      return query select stored_revision, false, false, 'equal_revision_digest_mismatch'::text;
    end if;
    return;
  end if;

  if p_persistence_revision < stored_revision then
    if p_persistence_lineage_id is not distinct from stored_lineage_id then
      return query select stored_revision, false, true, null::text;
    else
      return query select stored_revision, false, false, 'different_lineage_stale_revision'::text;
    end if;
    return;
  end if;

  if stored_revision <> p_expected_persisted_revision
     and p_persistence_lineage_id is distinct from stored_lineage_id then
    return query select stored_revision, false, false, 'different_lineage_base_mismatch'::text;
    return;
  end if;

  perform public.save_runtime_character_state_unversioned(
    p_character_id,
    p_zone_id,
    p_position_x,
    p_position_y,
    p_level,
    p_current_experience,
    p_current_hp,
    p_current_mana,
    p_coins,
    p_magic_specialization_points,
    p_running_distance_remainder,
    p_skills,
    p_equipment,
    p_inventory,
    p_elemental_marks,
    p_magic_paths,
    p_learned_magic_marks,
    p_quests
  );

  update public.characters
  set
    persistence_revision = p_persistence_revision,
    persistence_lineage_id = p_persistence_lineage_id,
    persistence_snapshot_digest = p_persistence_snapshot_digest
  where id = p_character_id;

  return query select p_persistence_revision, true, true, null::text;
end;
$$;

revoke all on function public.save_runtime_character_state(
  uuid, bigint, bigint, uuid, text, text, double precision, double precision,
  integer, integer, integer, integer, integer, integer, double precision,
  jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) from public, anon, authenticated;

grant execute on function public.save_runtime_character_state(
  uuid, bigint, bigint, uuid, text, text, double precision, double precision,
  integer, integer, integer, integer, integer, integer, double precision,
  jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) to service_role;
