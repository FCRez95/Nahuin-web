create extension if not exists pgcrypto;

create table public.characters (
  id uuid primary key default gen_random_uuid(),
  account_id uuid not null references auth.users(id) on delete cascade,

  name text not null,
  zone_id text not null default 'zone_1',
  position_x double precision not null default 23,
  position_y double precision not null default 23,

  level integer not null default 1,
  current_experience integer not null default 0,

  current_hp integer not null default 100,
  current_mana integer not null default 100,

  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),

  constraint characters_name_length check (char_length(name) between 3 and 24),
  constraint characters_level_positive check (level >= 1),
  constraint characters_experience_non_negative check (current_experience >= 0),
  constraint characters_hp_non_negative check (current_hp >= 0),
  constraint characters_mana_non_negative check (current_mana >= 0)
);

create index characters_account_id_idx on public.characters(account_id);
create unique index characters_account_name_unique_idx on public.characters(account_id, lower(name));

create table public.character_skills (
  character_id uuid not null references public.characters(id) on delete cascade,
  skill_id text not null,
  level integer not null default 1,
  current_experience integer not null default 0,

  primary key (character_id, skill_id),

  constraint character_skills_skill_id_valid check (
    skill_id in (
      'running',
      'dodging',
      'blocking',
      'unarmed_combat',
      'axe_fighting',
      'sword_fighting',
      'club_fighting',
      'distance_fighting',
      'shield',
      'magic'
    )
  ),
  constraint character_skills_level_positive check (level >= 1),
  constraint character_skills_experience_non_negative check (current_experience >= 0)
);

create table public.character_equipment (
  character_id uuid not null references public.characters(id) on delete cascade,
  slot text not null,
  item_id text not null,

  primary key (character_id, slot),

  constraint character_equipment_slot_valid check (
    slot in ('head', 'chest', 'legs', 'feet', 'main_hand', 'off_hand')
  ),
  constraint character_equipment_item_id_not_blank check (char_length(item_id) > 0)
);

create table public.character_inventory (
  id uuid primary key default gen_random_uuid(),
  character_id uuid not null references public.characters(id) on delete cascade,
  item_id text not null,
  quantity integer not null default 1,
  created_at timestamptz not null default now(),

  constraint character_inventory_item_id_not_blank check (char_length(item_id) > 0),
  constraint character_inventory_quantity_positive check (quantity > 0)
);

create index character_inventory_character_id_idx on public.character_inventory(character_id);

create table public.character_marks (
  character_id uuid not null references public.characters(id) on delete cascade,
  mark_id text not null,
  quantity integer not null default 1,
  level integer not null default 1,

  primary key (character_id, mark_id),

  constraint character_marks_mark_id_valid check (
    mark_id in ('fire', 'water', 'air', 'earth', 'attack')
  ),
  constraint character_marks_quantity_positive check (quantity > 0),
  constraint character_marks_level_positive check (level >= 1)
);

create or replace function public.set_updated_at()
returns trigger
language plpgsql
as $$
begin
  new.updated_at = now();
  return new;
end;
$$;

create trigger characters_set_updated_at
before update on public.characters
for each row
execute function public.set_updated_at();

alter table public.characters enable row level security;
alter table public.character_skills enable row level security;
alter table public.character_equipment enable row level security;
alter table public.character_inventory enable row level security;
alter table public.character_marks enable row level security;

create policy "Players can view their own characters"
on public.characters
for select
to authenticated
using ((select auth.uid()) = account_id);

create policy "Players can view skills for their own characters"
on public.character_skills
for select
to authenticated
using (
  exists (
    select 1
    from public.characters
    where characters.id = character_skills.character_id
      and characters.account_id = (select auth.uid())
  )
);

create policy "Players can view equipment for their own characters"
on public.character_equipment
for select
to authenticated
using (
  exists (
    select 1
    from public.characters
    where characters.id = character_equipment.character_id
      and characters.account_id = (select auth.uid())
  )
);

create policy "Players can view inventory for their own characters"
on public.character_inventory
for select
to authenticated
using (
  exists (
    select 1
    from public.characters
    where characters.id = character_inventory.character_id
      and characters.account_id = (select auth.uid())
  )
);

create policy "Players can view marks for their own characters"
on public.character_marks
for select
to authenticated
using (
  exists (
    select 1
    from public.characters
    where characters.id = character_marks.character_id
      and characters.account_id = (select auth.uid())
  )
);
