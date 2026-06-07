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
  if not exists (
    select 1
    from public.characters
    where id = p_character_id
      and account_id = (select auth.uid())
  ) then
    raise exception 'character not found';
  end if;

  update public.characters
  set
    zone_id = p_zone_id,
    position_x = p_position_x,
    position_y = p_position_y,
    level = p_level,
    current_experience = p_current_experience,
    current_hp = p_current_hp,
    current_mana = p_current_mana,
    magic_specialization_points = p_magic_specialization_points
  where id = p_character_id;

  delete from public.character_learned_magic_marks
  where character_id = p_character_id;

  delete from public.character_magic_paths
  where character_id = p_character_id;

  delete from public.character_elemental_marks
  where character_id = p_character_id;

  delete from public.character_inventory
  where character_id = p_character_id;

  delete from public.character_equipment
  where character_id = p_character_id;

  delete from public.character_skills
  where character_id = p_character_id;

  insert into public.character_skills (
    character_id,
    skill_id,
    level,
    current_experience
  )
  select
    p_character_id,
    skill_id,
    level,
    current_experience
  from jsonb_to_recordset(coalesce(p_skills, '[]'::jsonb)) as skill_rows (
    skill_id text,
    level integer,
    current_experience integer
  );

  insert into public.character_equipment (
    character_id,
    slot,
    item_id
  )
  select
    p_character_id,
    slot,
    item_id
  from jsonb_to_recordset(coalesce(p_equipment, '[]'::jsonb)) as equipment_rows (
    slot text,
    item_id text
  );

  insert into public.character_inventory (
    character_id,
    item_id,
    quantity
  )
  select
    p_character_id,
    item_id,
    quantity
  from jsonb_to_recordset(coalesce(p_inventory, '[]'::jsonb)) as inventory_rows (
    item_id text,
    quantity integer
  );

  insert into public.character_elemental_marks (
    character_id,
    element_mark_id,
    acquired_at
  )
  select
    p_character_id,
    element_mark_id,
    coalesce(acquired_at, now())
  from jsonb_to_recordset(coalesce(p_elemental_marks, '[]'::jsonb)) as elemental_mark_rows (
    element_mark_id text,
    acquired_at timestamptz
  );

  insert into public.character_magic_paths (
    character_id,
    element_mark_id,
    specialization_mark_id,
    depth
  )
  select
    p_character_id,
    element_mark_id,
    specialization_mark_id,
    depth
  from jsonb_to_recordset(coalesce(p_magic_paths, '[]'::jsonb)) as magic_path_rows (
    element_mark_id text,
    specialization_mark_id text,
    depth integer
  );

  insert into public.character_learned_magic_marks (
    character_id,
    mark_category,
    mark_id,
    unlocked,
    level,
    current_progress,
    progress_to_next
  )
  select
    p_character_id,
    mark_category,
    mark_id,
    unlocked,
    level,
    current_progress,
    progress_to_next
  from jsonb_to_recordset(coalesce(p_learned_magic_marks, '[]'::jsonb)) as learned_mark_rows (
    mark_category text,
    mark_id text,
    unlocked boolean,
    level integer,
    current_progress integer,
    progress_to_next integer
  );
end;
$$;

revoke all on function public.save_runtime_character_state(
  uuid,
  text,
  double precision,
  double precision,
  integer,
  integer,
  integer,
  integer,
  integer,
  jsonb,
  jsonb,
  jsonb,
  jsonb,
  jsonb,
  jsonb
) from public;

grant execute on function public.save_runtime_character_state(
  uuid,
  text,
  double precision,
  double precision,
  integer,
  integer,
  integer,
  integer,
  integer,
  jsonb,
  jsonb,
  jsonb,
  jsonb,
  jsonb,
  jsonb
) to authenticated;
