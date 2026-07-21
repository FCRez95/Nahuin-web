create table public.character_quests (
  character_id uuid not null references public.characters(id) on delete cascade,
  quest_id text not null check (btrim(quest_id) <> ''),
  status text not null check (status in ('active', 'ready_to_turn_in', 'completed')),
  accepted_at timestamptz not null default now(),
  completed_at timestamptz,
  primary key (character_id, quest_id),
  check ((status = 'completed' and completed_at is not null) or (status <> 'completed' and completed_at is null)),
  check (completed_at is null or completed_at >= accepted_at)
);

create table public.character_quest_requirements (
  character_id uuid not null,
  quest_id text not null,
  requirement_id text not null check (btrim(requirement_id) <> ''),
  current_count integer not null default 0 check (current_count >= 0),
  primary key (character_id, quest_id, requirement_id),
  foreign key (character_id, quest_id) references public.character_quests(character_id, quest_id) on delete cascade
);

alter table public.character_quests enable row level security;
alter table public.character_quest_requirements enable row level security;
revoke all on public.character_quests, public.character_quest_requirements from anon, authenticated;
grant select on public.character_quests, public.character_quest_requirements to authenticated;

create policy character_quests_select_own on public.character_quests for select to authenticated using (
  exists (select 1 from public.characters where characters.id = character_quests.character_id and characters.account_id = (select auth.uid()))
);
create policy character_quest_requirements_select_own on public.character_quest_requirements for select to authenticated using (
  exists (select 1 from public.characters where characters.id = character_quest_requirements.character_id and characters.account_id = (select auth.uid()))
);

create or replace function public.accept_character_quest(p_character_id uuid, p_quest_id text) returns jsonb
language plpgsql security definer set search_path = public as $$
declare result jsonb;
begin
  if not exists (select 1 from public.characters where id = p_character_id) then raise exception 'character_not_found'; end if;
  if p_quest_id <> 'rookguard_first_steps_beyond_stone' then raise exception 'quest_not_found'; end if;
  insert into public.character_quests(character_id, quest_id, status) values (p_character_id, p_quest_id, 'active') on conflict do nothing;
  insert into public.character_quest_requirements(character_id, quest_id, requirement_id, current_count) values
    (p_character_id, p_quest_id, 'speak_with_crys', 0),
    (p_character_id, p_quest_id, 'return_to_gateway_crystal', 0)
  on conflict do nothing;
  select jsonb_build_object(
    'quest_id', q.quest_id, 'status', q.status, 'accepted_at', q.accepted_at, 'completed_at', q.completed_at,
    'requirements', (select jsonb_agg(jsonb_build_object('requirement_id', r.requirement_id, 'current_count', r.current_count)
      order by case r.requirement_id when 'speak_with_crys' then 1 else 2 end) from public.character_quest_requirements r where r.character_id=q.character_id and r.quest_id=q.quest_id)
  ) into result from public.character_quests q where q.character_id=p_character_id and q.quest_id=p_quest_id;
  return result;
end;
$$;
revoke execute on function public.accept_character_quest(uuid, text) from public, anon, authenticated;
grant execute on function public.accept_character_quest(uuid, text) to service_role;
