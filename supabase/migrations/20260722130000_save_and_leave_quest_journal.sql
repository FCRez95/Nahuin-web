alter table public.characters
  add column running_distance_remainder double precision not null default 0,
  add constraint characters_running_distance_remainder_bound
    check (running_distance_remainder >= 0 and running_distance_remainder < 100);

alter table public.character_quest_requirements
  add column partial_count double precision not null default 0,
  add constraint character_quest_requirements_partial_count_bound
    check (partial_count >= 0 and partial_count < 1),
  add constraint character_quest_requirements_completed_partial_zero
    check (current_count < required_count or partial_count = 0);

revoke all on function public.accept_character_quest(uuid, text, jsonb) from service_role;
revoke all on function public.advance_character_quest_requirement(uuid, text, text) from service_role;
revoke all on function public.complete_character_quest(uuid, text) from service_role;

revoke all on function public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) from public, anon, authenticated, service_role;

drop function if exists public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
);

create function public.save_runtime_character_state(
  p_character_id uuid,
  p_zone_id text,
  p_position_x double precision,
  p_position_y double precision,
  p_level integer,
  p_current_experience integer,
  p_current_hp integer,
  p_current_mana integer,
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
returns void
language plpgsql
security definer
set search_path = public
as $$
declare
  input_count integer;
  valid_count integer;
  distinct_count integer;
  running_count integer;
  quest_row record;
  requirement_row_count integer;
  complete_count integer;
  last_current_count integer;
  earlier_incomplete_count integer;
begin
  if not exists (select 1 from public.characters where id = p_character_id) then
    raise exception 'character_not_found';
  end if;
  if btrim(coalesce(p_zone_id, '')) = ''
     or p_zone_id <> btrim(p_zone_id)
     or p_position_x is null
     or p_position_y is null
     or p_position_x in ('Infinity'::double precision, '-Infinity'::double precision, 'NaN'::double precision)
     or p_position_y in ('Infinity'::double precision, '-Infinity'::double precision, 'NaN'::double precision)
     or p_level < 1
     or p_current_experience < 0
     or p_current_hp < 0
     or p_current_mana < 0
     or p_magic_specialization_points < 0
     or p_running_distance_remainder is null
     or not (p_running_distance_remainder >= 0 and p_running_distance_remainder < 100) then
    raise exception 'invalid_character_snapshot';
  end if;

  if jsonb_typeof(p_skills) is distinct from 'array'
     or jsonb_typeof(p_equipment) is distinct from 'array'
     or jsonb_typeof(p_inventory) is distinct from 'array'
     or jsonb_typeof(p_elemental_marks) is distinct from 'array'
     or jsonb_typeof(p_magic_paths) is distinct from 'array'
     or jsonb_typeof(p_learned_magic_marks) is distinct from 'array'
     or jsonb_typeof(p_quests) is distinct from 'array' then
    raise exception 'invalid_collection_snapshot';
  end if;

  input_count := jsonb_array_length(p_skills);
  select count(*), count(distinct skill_id), count(*) filter (where skill_id = 'running')
  into valid_count, distinct_count, running_count
  from jsonb_to_recordset(p_skills) as rows(skill_id text, level integer, current_experience integer)
  where skill_id in (
      'running', 'dodging', 'blocking', 'unarmed_combat', 'axe_fighting',
      'sword_fighting', 'club_fighting', 'distance_fighting', 'shield', 'magic'
    )
    and skill_id = btrim(skill_id)
    and level >= 1
    and current_experience >= 0
    and current_experience::numeric < 50::numeric * level::numeric * level::numeric;
  if valid_count <> input_count or distinct_count <> input_count then
    raise exception 'invalid_skill_snapshot';
  end if;
  if (p_running_distance_remainder <> 0 and running_count <> 1) then
    raise exception 'unlearned_running_remainder';
  end if;

  input_count := jsonb_array_length(p_equipment);
  select count(*), count(distinct slot)
  into valid_count, distinct_count
  from jsonb_to_recordset(p_equipment) as rows(slot text, item_id text)
  where slot in ('head', 'chest', 'legs', 'feet', 'main_hand', 'off_hand')
    and item_id = btrim(item_id)
    and item_id <> '';
  if valid_count <> input_count or distinct_count <> input_count then
    raise exception 'invalid_equipment_snapshot';
  end if;

  input_count := jsonb_array_length(p_inventory);
  select count(*), count(distinct item_id)
  into valid_count, distinct_count
  from jsonb_to_recordset(p_inventory) as rows(item_id text, quantity integer)
  where item_id = btrim(item_id) and item_id <> '' and quantity > 0;
  if valid_count <> input_count or distinct_count <> input_count then
    raise exception 'invalid_inventory_snapshot';
  end if;

  input_count := jsonb_array_length(p_elemental_marks);
  select count(*), count(distinct element_mark_id)
  into valid_count, distinct_count
  from jsonb_to_recordset(p_elemental_marks) as rows(element_mark_id text, acquired_at timestamptz)
  where element_mark_id in ('fire', 'air', 'earth', 'water');
  if valid_count <> input_count or distinct_count <> input_count then
    raise exception 'invalid_elemental_mark_snapshot';
  end if;

  input_count := jsonb_array_length(p_magic_paths);
  select count(*), count(distinct (element_mark_id, specialization_mark_id))
  into valid_count, distinct_count
  from jsonb_to_recordset(p_magic_paths) as rows(element_mark_id text, specialization_mark_id text, depth integer)
  where element_mark_id in ('fire', 'air', 'earth', 'water')
    and specialization_mark_id in ('attack', 'buff', 'mobility', 'utility', 'heal')
    and depth between 1 and 3;
  if valid_count <> input_count or distinct_count <> input_count then
    raise exception 'invalid_magic_path_snapshot';
  end if;

  input_count := jsonb_array_length(p_learned_magic_marks);
  select count(*), count(distinct (mark_category, mark_id))
  into valid_count, distinct_count
  from jsonb_to_recordset(p_learned_magic_marks) as rows(
    mark_category text,
    mark_id text,
    unlocked boolean,
    level integer,
    current_progress integer,
    progress_to_next integer
  )
  where mark_category in ('aim', 'extra_effect')
    and mark_id in (
      'selected_target', 'self', 'projectile', 'line', 'cone', 'area', 'stripe', 'ground_point',
      'burn', 'slow', 'push', 'pull', 'root', 'regenerate', 'pierce', 'lingering', 'chain',
      'duration', 'enhance'
    )
    and unlocked is not null
    and level >= 1
    and current_progress >= 0
    and progress_to_next > 0
    and current_progress < progress_to_next;
  if valid_count <> input_count or distinct_count <> input_count then
    raise exception 'invalid_learned_magic_snapshot';
  end if;

  input_count := jsonb_array_length(p_quests);
  select count(*), count(distinct quest_id)
  into valid_count, distinct_count
  from jsonb_to_recordset(p_quests) as rows(
    quest_id text,
    status text,
    accepted_at timestamptz,
    completed_at timestamptz,
    requirement_count integer,
    requirements jsonb
  )
  where quest_id = btrim(quest_id)
    and quest_id <> ''
    and status in ('active', 'ready_to_turn_in', 'completed')
    and accepted_at is not null
    and requirement_count > 0
    and jsonb_typeof(requirements) = 'array'
    and jsonb_array_length(requirements) = requirement_count
    and (
      (status = 'completed' and completed_at is not null and completed_at >= accepted_at)
      or (status <> 'completed' and completed_at is null)
    );
  if valid_count <> input_count or distinct_count <> input_count then
    raise exception 'invalid_quest_snapshot';
  end if;

  for quest_row in
    select *
    from jsonb_to_recordset(p_quests) as rows(
      quest_id text,
      status text,
      accepted_at timestamptz,
      completed_at timestamptz,
      requirement_count integer,
      requirements jsonb
    )
  loop
    select
      count(*),
      count(distinct requirement_id),
      count(distinct sequence_index),
      count(*) filter (where current_count = required_count)
    into requirement_row_count, distinct_count, valid_count, complete_count
    from jsonb_to_recordset(quest_row.requirements) as requirements(
      requirement_id text,
      current_count integer,
      required_count integer,
      sequence_index integer,
      partial_count double precision
    )
    where requirement_id = btrim(requirement_id)
      and requirement_id <> ''
      and current_count >= 0
      and required_count > 0
      and current_count <= required_count
      and sequence_index >= 0
      and partial_count is not null
      and partial_count >= 0
      and partial_count < 1
      and (current_count < required_count or partial_count = 0);

    if requirement_row_count <> quest_row.requirement_count
       or distinct_count <> requirement_row_count
       or valid_count <> requirement_row_count
       or not exists (
         select 1
         from jsonb_to_recordset(quest_row.requirements) as requirements(sequence_index integer)
         having min(sequence_index) = 0
            and max(sequence_index) = requirement_row_count - 1
       ) then
      raise exception 'invalid_quest_requirement_snapshot';
    end if;

    select current_count
    into last_current_count
    from jsonb_to_recordset(quest_row.requirements) as requirements(current_count integer, sequence_index integer)
    where sequence_index = requirement_row_count - 1;

    select count(*)
    into earlier_incomplete_count
    from jsonb_to_recordset(quest_row.requirements) as requirements(current_count integer, required_count integer, sequence_index integer)
    where sequence_index < requirement_row_count - 1 and current_count < required_count;

    if (last_current_count > 0 and earlier_incomplete_count > 0)
       or (quest_row.status = 'active' and complete_count = requirement_row_count)
       or (quest_row.status in ('ready_to_turn_in', 'completed') and complete_count <> requirement_row_count) then
      raise exception 'invalid_quest_requirement_state';
    end if;
  end loop;

  update public.characters
  set
    zone_id = p_zone_id,
    position_x = p_position_x,
    position_y = p_position_y,
    level = p_level,
    current_experience = p_current_experience,
    current_hp = p_current_hp,
    current_mana = p_current_mana,
    magic_specialization_points = p_magic_specialization_points,
    running_distance_remainder = p_running_distance_remainder
  where id = p_character_id;

  delete from public.character_quest_requirements where character_id = p_character_id;
  delete from public.character_quests where character_id = p_character_id;
  delete from public.character_learned_magic_marks where character_id = p_character_id;
  delete from public.character_magic_paths where character_id = p_character_id;
  delete from public.character_elemental_marks where character_id = p_character_id;
  delete from public.character_inventory where character_id = p_character_id;
  delete from public.character_equipment where character_id = p_character_id;
  delete from public.character_skills where character_id = p_character_id;

  insert into public.character_skills(character_id, skill_id, level, current_experience)
  select p_character_id, skill_id, level, current_experience
  from jsonb_to_recordset(p_skills) as rows(skill_id text, level integer, current_experience integer);

  insert into public.character_equipment(character_id, slot, item_id)
  select p_character_id, slot, item_id
  from jsonb_to_recordset(p_equipment) as rows(slot text, item_id text);

  insert into public.character_inventory(character_id, item_id, quantity)
  select p_character_id, item_id, quantity
  from jsonb_to_recordset(p_inventory) as rows(item_id text, quantity integer);

  insert into public.character_elemental_marks(character_id, element_mark_id, acquired_at)
  select p_character_id, element_mark_id, coalesce(acquired_at, now())
  from jsonb_to_recordset(p_elemental_marks) as rows(element_mark_id text, acquired_at timestamptz);

  insert into public.character_magic_paths(character_id, element_mark_id, specialization_mark_id, depth)
  select p_character_id, element_mark_id, specialization_mark_id, depth
  from jsonb_to_recordset(p_magic_paths) as rows(element_mark_id text, specialization_mark_id text, depth integer);

  insert into public.character_learned_magic_marks(
    character_id, mark_category, mark_id, unlocked, level, current_progress, progress_to_next
  )
  select p_character_id, mark_category, mark_id, unlocked, level, current_progress, progress_to_next
  from jsonb_to_recordset(p_learned_magic_marks) as rows(
    mark_category text,
    mark_id text,
    unlocked boolean,
    level integer,
    current_progress integer,
    progress_to_next integer
  );

  insert into public.character_quests(
    character_id, quest_id, status, accepted_at, completed_at, requirement_count
  )
  select p_character_id, quest_id, status, accepted_at, completed_at, requirement_count
  from jsonb_to_recordset(p_quests) as rows(
    quest_id text,
    status text,
    accepted_at timestamptz,
    completed_at timestamptz,
    requirement_count integer,
    requirements jsonb
  );

  for quest_row in
    select quest_id, requirements
    from jsonb_to_recordset(p_quests) as rows(quest_id text, requirements jsonb)
  loop
    insert into public.character_quest_requirements(
      character_id, quest_id, requirement_id, current_count, required_count, sequence_index, partial_count
    )
    select
      p_character_id,
      quest_row.quest_id,
      requirement_id,
      current_count,
      required_count,
      sequence_index,
      partial_count
    from jsonb_to_recordset(quest_row.requirements) as requirements(
      requirement_id text,
      current_count integer,
      required_count integer,
      sequence_index integer,
      partial_count double precision
    );
  end loop;
end;
$$;

revoke all on function public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, double precision, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) from public, anon, authenticated;

grant execute on function public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, double precision, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) to service_role;
