create table public.character_elemental_marks (
  character_id uuid not null references public.characters(id) on delete cascade,
  element_mark_id text not null,
  acquired_at timestamptz not null default now(),

  primary key (character_id, element_mark_id),

  constraint character_elemental_marks_element_valid check (
    element_mark_id in ('fire', 'air', 'earth', 'water')
  )
);

create table public.character_magic_paths (
  character_id uuid not null,
  element_mark_id text not null,
  specialization_mark_id text not null,
  depth integer not null default 1,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),

  primary key (character_id, element_mark_id, specialization_mark_id),
  foreign key (character_id, element_mark_id)
    references public.character_elemental_marks(character_id, element_mark_id)
    on delete cascade,

  constraint character_magic_paths_specialization_valid check (
    specialization_mark_id in ('attack', 'buff', 'mobility', 'utility', 'heal')
  ),
  constraint character_magic_paths_depth_valid check (depth between 1 and 3)
);

create table public.character_learned_magic_marks (
  character_id uuid not null references public.characters(id) on delete cascade,
  mark_category text not null,
  mark_id text not null,
  unlocked boolean not null default false,
  level integer not null default 1,
  current_progress integer not null default 0,
  progress_to_next integer not null default 1,
  updated_at timestamptz not null default now(),

  primary key (
    character_id,
    mark_category,
    mark_id
  ),

  constraint character_learned_magic_marks_category_valid check (
    mark_category in ('aim', 'extra_effect')
  ),
  constraint character_learned_magic_marks_mark_valid check (
    mark_id in (
      'selected_target',
      'self',
      'projectile',
      'line',
      'cone',
      'area',
      'stripe',
      'ground_point',
      'burn',
      'slow',
      'push',
      'pull',
      'root',
      'regenerate',
      'pierce',
      'lingering',
      'chain',
      'duration',
      'enhance'
    )
  ),
  constraint character_learned_magic_marks_level_positive check (level >= 1),
  constraint character_learned_magic_marks_progress_non_negative check (current_progress >= 0),
  constraint character_learned_magic_marks_progress_to_next_positive check (progress_to_next > 0)
);

create index character_magic_paths_character_id_idx
on public.character_magic_paths(character_id);

create index character_learned_magic_marks_character_id_idx
on public.character_learned_magic_marks(character_id);

create trigger character_magic_paths_set_updated_at
before update on public.character_magic_paths
for each row
execute function public.set_updated_at();

create trigger character_learned_magic_marks_set_updated_at
before update on public.character_learned_magic_marks
for each row
execute function public.set_updated_at();

insert into public.character_elemental_marks (character_id, element_mark_id)
select id, 'fire'
from public.characters
on conflict do nothing;

insert into public.character_magic_paths (character_id, element_mark_id, specialization_mark_id, depth)
select id, 'fire', 'attack', 1
from public.characters
on conflict do nothing;

create or replace function public.bootstrap_default_magic_v2()
returns trigger
language plpgsql
security definer
set search_path = public
as $$
begin
  insert into public.character_elemental_marks (character_id, element_mark_id)
  values (new.id, 'fire')
  on conflict do nothing;

  insert into public.character_magic_paths (
    character_id,
    element_mark_id,
    specialization_mark_id,
    depth
  )
  values (new.id, 'fire', 'attack', 1)
  on conflict do nothing;

  return new;
end;
$$;

create trigger characters_bootstrap_default_magic_v2
after insert on public.characters
for each row
execute function public.bootstrap_default_magic_v2();

alter table public.character_elemental_marks enable row level security;
alter table public.character_magic_paths enable row level security;
alter table public.character_learned_magic_marks enable row level security;

create policy "Players can view their own elemental marks"
on public.character_elemental_marks
for select
to authenticated
using (
  exists (
    select 1
    from public.characters
    where characters.id = character_elemental_marks.character_id
      and characters.account_id = (select auth.uid())
  )
);

create policy "Players can view their own magic paths"
on public.character_magic_paths
for select
to authenticated
using (
  exists (
    select 1
    from public.characters
    where characters.id = character_magic_paths.character_id
      and characters.account_id = (select auth.uid())
  )
);

create policy "Players can view their own learned magic marks"
on public.character_learned_magic_marks
for select
to authenticated
using (
  exists (
    select 1
    from public.characters
    where characters.id = character_learned_magic_marks.character_id
      and characters.account_id = (select auth.uid())
  )
);
