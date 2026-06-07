alter table public.characters
alter column position_x set default 9;

alter table public.characters
alter column position_y set default 4;

update public.characters
set
  position_x = 9,
  position_y = 4
where zone_id = 'rookguard_zone1'
  and is_first_login = true
  and (
    (position_x = 13 and position_y = 9)
    or (position_x = 7 and position_y = 4)
  );

delete from public.character_learned_magic_marks
where character_id in (
  select id
  from public.characters
  where zone_id = 'rookguard_zone1'
    and is_first_login = true
);

delete from public.character_magic_paths
where character_id in (
  select id
  from public.characters
  where zone_id = 'rookguard_zone1'
    and is_first_login = true
);

delete from public.character_elemental_marks
where character_id in (
  select id
  from public.characters
  where zone_id = 'rookguard_zone1'
    and is_first_login = true
);

delete from public.character_skills
where skill_id = 'magic'
  and character_id in (
    select id
    from public.characters
    where zone_id = 'rookguard_zone1'
      and is_first_login = true
  );

create or replace function public.bootstrap_default_magic_v2()
returns trigger
language plpgsql
security definer
set search_path = public
as $$
begin
  return new;
end;
$$;
