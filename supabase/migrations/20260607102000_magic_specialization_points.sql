alter table public.characters
add column magic_specialization_points integer not null default 0;

alter table public.characters
add constraint characters_magic_specialization_points_non_negative
check (magic_specialization_points >= 0);
