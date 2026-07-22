do $$
begin
  if exists (select 1 from public.character_quests limit 1)
     or exists (select 1 from public.character_quest_requirements limit 1) then
    raise exception 'crys quest migration requires empty character quest tables';
  end if;
end;
$$;

drop function if exists public.accept_character_quest(uuid, text);

alter table public.character_quests
  add column requirement_count integer not null check (requirement_count > 0);

alter table public.character_quest_requirements
  add column required_count integer not null check (required_count > 0),
  add column sequence_index integer not null check (sequence_index >= 0),
  add constraint character_quest_requirement_count_bound check (current_count <= required_count),
  add constraint character_quest_requirement_sequence_unique unique (character_id, quest_id, sequence_index);

create or replace function public.character_quest_progress_json(p_character_id uuid, p_quest_id text)
returns jsonb
language sql
stable
security definer
set search_path = public
as $$
  select jsonb_build_object(
    'quest_id', q.quest_id,
    'status', q.status,
    'accepted_at', q.accepted_at,
    'completed_at', q.completed_at,
    'requirement_count', q.requirement_count,
    'requirements', coalesce((
      select jsonb_agg(jsonb_build_object(
        'requirement_id', r.requirement_id,
        'current_count', r.current_count,
        'required_count', r.required_count,
        'sequence_index', r.sequence_index
      ) order by r.sequence_index)
      from public.character_quest_requirements r
      where r.character_id = q.character_id and r.quest_id = q.quest_id
    ), '[]'::jsonb)
  )
  from public.character_quests q
  where q.character_id = p_character_id and q.quest_id = p_quest_id;
$$;

revoke all on function public.character_quest_progress_json(uuid, text) from public, anon, authenticated;
grant execute on function public.character_quest_progress_json(uuid, text) to service_role;

create or replace function public.accept_character_quest(
  p_character_id uuid,
  p_quest_id text,
  p_requirements jsonb
)
returns jsonb
language plpgsql
security definer
set search_path = public
as $$
declare
  requirement_total integer;
  distinct_id_total integer;
  distinct_sequence_total integer;
  minimum_sequence integer;
  maximum_sequence integer;
  inserted_parent boolean := false;
  stored_definition jsonb;
  incoming_definition jsonb;
begin
  if not exists (select 1 from public.characters where id = p_character_id) then
    raise exception 'character_not_found';
  end if;
  if btrim(coalesce(p_quest_id, '')) = '' then
    raise exception 'invalid_quest_id';
  end if;
  if jsonb_typeof(p_requirements) <> 'array' then
    raise exception 'invalid_requirement_snapshot';
  end if;

  select count(*), count(distinct btrim(requirement_id)), count(distinct sequence_index), min(sequence_index), max(sequence_index)
  into requirement_total, distinct_id_total, distinct_sequence_total, minimum_sequence, maximum_sequence
  from jsonb_to_recordset(p_requirements) as input(requirement_id text, required_count integer, sequence_index integer)
  where btrim(coalesce(requirement_id, '')) <> '' and required_count > 0 and sequence_index >= 0;

  if requirement_total = 0
     or requirement_total <> jsonb_array_length(p_requirements)
     or distinct_id_total <> requirement_total
     or distinct_sequence_total <> requirement_total
     or minimum_sequence <> 0
     or maximum_sequence <> requirement_total - 1 then
    raise exception 'invalid_requirement_snapshot';
  end if;

  insert into public.character_quests(character_id, quest_id, status, requirement_count)
  values (p_character_id, p_quest_id, 'active', requirement_total)
  on conflict do nothing
  returning true into inserted_parent;

  perform 1 from public.character_quests
  where character_id = p_character_id and quest_id = p_quest_id
  for update;

  if inserted_parent then
    insert into public.character_quest_requirements(
      character_id, quest_id, requirement_id, current_count, required_count, sequence_index
    )
    select p_character_id, p_quest_id, btrim(requirement_id), 0, required_count, sequence_index
    from jsonb_to_recordset(p_requirements) as input(requirement_id text, required_count integer, sequence_index integer)
    order by sequence_index;
  end if;

  select jsonb_agg(jsonb_build_object(
    'requirement_id', r.requirement_id,
    'required_count', r.required_count,
    'sequence_index', r.sequence_index
  ) order by r.sequence_index)
  into stored_definition
  from public.character_quest_requirements r
  where r.character_id = p_character_id and r.quest_id = p_quest_id;

  select jsonb_agg(jsonb_build_object(
    'requirement_id', btrim(requirement_id),
    'required_count', required_count,
    'sequence_index', sequence_index
  ) order by sequence_index)
  into incoming_definition
  from jsonb_to_recordset(p_requirements) as input(requirement_id text, required_count integer, sequence_index integer);

  if stored_definition is distinct from incoming_definition then
    raise exception 'quest_definition_mismatch';
  end if;
  if (select requirement_count from public.character_quests where character_id = p_character_id and quest_id = p_quest_id) <> requirement_total then
    raise exception 'quest_definition_mismatch';
  end if;
  return public.character_quest_progress_json(p_character_id, p_quest_id);
end;
$$;

create or replace function public.advance_character_quest_requirement(
  p_character_id uuid,
  p_quest_id text,
  p_requirement_id text
)
returns jsonb
language plpgsql
security definer
set search_path = public
as $$
declare
  parent public.character_quests%rowtype;
  target public.character_quest_requirements%rowtype;
  row_total integer;
  distinct_sequence_total integer;
  minimum_sequence integer;
  maximum_sequence integer;
  minimum_incomplete integer;
  all_complete boolean;
begin
  select * into parent from public.character_quests
  where character_id = p_character_id and quest_id = p_quest_id
  for update;
  if not found then raise exception 'quest_not_found'; end if;
  perform 1 from public.character_quest_requirements
  where character_id = p_character_id and quest_id = p_quest_id
  order by sequence_index for update;

  select count(*), count(distinct sequence_index), min(sequence_index), max(sequence_index),
         min(sequence_index) filter (where current_count < required_count), bool_and(current_count = required_count)
  into row_total, distinct_sequence_total, minimum_sequence, maximum_sequence, minimum_incomplete, all_complete
  from public.character_quest_requirements
  where character_id = p_character_id and quest_id = p_quest_id;
  if row_total <> parent.requirement_count
     or distinct_sequence_total <> row_total
     or minimum_sequence <> 0
     or maximum_sequence <> row_total - 1
     or exists (
       select 1 from public.character_quest_requirements later
       where later.character_id = p_character_id and later.quest_id = p_quest_id
         and later.current_count > 0
         and exists (
           select 1 from public.character_quest_requirements earlier
           where earlier.character_id = later.character_id and earlier.quest_id = later.quest_id
             and earlier.sequence_index < later.sequence_index
             and earlier.current_count < earlier.required_count
         )
     )
     or (parent.status = 'active' and all_complete)
     or (parent.status in ('ready_to_turn_in', 'completed') and not all_complete) then
    raise exception 'invalid_quest_state';
  end if;

  select * into target from public.character_quest_requirements
  where character_id = p_character_id and quest_id = p_quest_id and requirement_id = p_requirement_id;
  if not found then raise exception 'requirement_not_found'; end if;

  if parent.status = 'completed' or minimum_incomplete is null then
    return public.character_quest_progress_json(p_character_id, p_quest_id);
  end if;
  if target.current_count >= target.required_count then
    if target.sequence_index < minimum_incomplete then
      return public.character_quest_progress_json(p_character_id, p_quest_id);
    end if;
    raise exception 'requirement_out_of_order';
  end if;
  if parent.status <> 'active' or target.sequence_index <> minimum_incomplete then
    raise exception 'requirement_out_of_order';
  end if;

  update public.character_quest_requirements
  set current_count = current_count + 1
  where character_id = p_character_id and quest_id = p_quest_id and requirement_id = p_requirement_id;

  select bool_and(current_count = required_count) into all_complete
  from public.character_quest_requirements
  where character_id = p_character_id and quest_id = p_quest_id;
  update public.character_quests
  set status = case when all_complete then 'ready_to_turn_in' else 'active' end
  where character_id = p_character_id and quest_id = p_quest_id;
  return public.character_quest_progress_json(p_character_id, p_quest_id);
end;
$$;

create or replace function public.complete_character_quest(p_character_id uuid, p_quest_id text)
returns jsonb
language plpgsql
security definer
set search_path = public
as $$
declare
  parent public.character_quests%rowtype;
  row_total integer;
  distinct_sequence_total integer;
  minimum_sequence integer;
  maximum_sequence integer;
  all_complete boolean;
begin
  select * into parent from public.character_quests
  where character_id = p_character_id and quest_id = p_quest_id
  for update;
  if not found then raise exception 'quest_not_found'; end if;
  perform 1 from public.character_quest_requirements
  where character_id = p_character_id and quest_id = p_quest_id
  order by sequence_index for update;
  select count(*), count(distinct sequence_index), min(sequence_index), max(sequence_index), bool_and(current_count = required_count)
  into row_total, distinct_sequence_total, minimum_sequence, maximum_sequence, all_complete
  from public.character_quest_requirements
  where character_id = p_character_id and quest_id = p_quest_id;
  if row_total <> parent.requirement_count
     or distinct_sequence_total <> row_total
     or minimum_sequence <> 0
     or maximum_sequence <> row_total - 1
     or not all_complete then
    raise exception 'quest_not_ready';
  end if;
  if parent.status = 'completed' then
    return public.character_quest_progress_json(p_character_id, p_quest_id);
  end if;
  if parent.status <> 'ready_to_turn_in' or parent.completed_at is not null then
    raise exception 'quest_not_ready';
  end if;
  update public.character_quests
  set status = 'completed', completed_at = now()
  where character_id = p_character_id and quest_id = p_quest_id;
  return public.character_quest_progress_json(p_character_id, p_quest_id);
end;
$$;

revoke all on function public.accept_character_quest(uuid, text, jsonb) from public, anon, authenticated;
revoke all on function public.advance_character_quest_requirement(uuid, text, text) from public, anon, authenticated;
revoke all on function public.complete_character_quest(uuid, text) from public, anon, authenticated;
grant execute on function public.accept_character_quest(uuid, text, jsonb) to service_role;
grant execute on function public.advance_character_quest_requirement(uuid, text, text) to service_role;
grant execute on function public.complete_character_quest(uuid, text) to service_role;

create or replace function public.save_runtime_character_state(
  p_character_id uuid,
  p_zone_id text,
  p_position_x double precision,
  p_position_y double precision,
  p_level integer,
  p_current_experience integer,
  p_current_hp integer,
  p_current_mana integer,
  p_magic_specialization_points integer,
  p_skills jsonb default '[]'::jsonb,
  p_equipment jsonb default '[]'::jsonb,
  p_inventory jsonb default '[]'::jsonb,
  p_elemental_marks jsonb default '[]'::jsonb,
  p_magic_paths jsonb default '[]'::jsonb,
  p_learned_magic_marks jsonb default '[]'::jsonb
)
returns void
language plpgsql
security definer
set search_path = public
as $$
begin
  if not exists (select 1 from public.characters where id = p_character_id) then
    raise exception 'character not found';
  end if;
  update public.characters set
    zone_id = p_zone_id, position_x = p_position_x, position_y = p_position_y,
    level = p_level, current_experience = p_current_experience,
    current_hp = p_current_hp, current_mana = p_current_mana,
    magic_specialization_points = p_magic_specialization_points
  where id = p_character_id;
  delete from public.character_learned_magic_marks where character_id = p_character_id;
  delete from public.character_magic_paths where character_id = p_character_id;
  delete from public.character_elemental_marks where character_id = p_character_id;
  delete from public.character_inventory where character_id = p_character_id;
  delete from public.character_equipment where character_id = p_character_id;
  delete from public.character_skills where character_id = p_character_id;
  insert into public.character_skills(character_id, skill_id, level, current_experience)
    select p_character_id, skill_id, level, current_experience
    from jsonb_to_recordset(coalesce(p_skills, '[]'::jsonb)) as rows(skill_id text, level integer, current_experience integer);
  insert into public.character_equipment(character_id, slot, item_id)
    select p_character_id, slot, item_id
    from jsonb_to_recordset(coalesce(p_equipment, '[]'::jsonb)) as rows(slot text, item_id text);
  insert into public.character_inventory(character_id, item_id, quantity)
    select p_character_id, item_id, quantity
    from jsonb_to_recordset(coalesce(p_inventory, '[]'::jsonb)) as rows(item_id text, quantity integer);
  insert into public.character_elemental_marks(character_id, element_mark_id, acquired_at)
    select p_character_id, element_mark_id, coalesce(acquired_at, now())
    from jsonb_to_recordset(coalesce(p_elemental_marks, '[]'::jsonb)) as rows(element_mark_id text, acquired_at timestamptz);
  insert into public.character_magic_paths(character_id, element_mark_id, specialization_mark_id, depth)
    select p_character_id, element_mark_id, specialization_mark_id, depth
    from jsonb_to_recordset(coalesce(p_magic_paths, '[]'::jsonb)) as rows(element_mark_id text, specialization_mark_id text, depth integer);
  insert into public.character_learned_magic_marks(character_id, mark_category, mark_id, unlocked, level, current_progress, progress_to_next)
    select p_character_id, mark_category, mark_id, unlocked, level, current_progress, progress_to_next
    from jsonb_to_recordset(coalesce(p_learned_magic_marks, '[]'::jsonb)) as rows(mark_category text, mark_id text, unlocked boolean, level integer, current_progress integer, progress_to_next integer);
end;
$$;

revoke all on function public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) from public, anon, authenticated;
grant execute on function public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) to service_role;
