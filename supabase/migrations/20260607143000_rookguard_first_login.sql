alter table public.characters
add column is_first_login boolean;

update public.characters
set is_first_login = false
where is_first_login is null;

alter table public.characters
alter column is_first_login set default true;

alter table public.characters
alter column is_first_login set not null;

alter table public.characters
alter column zone_id set default 'rookguard_zone1';

alter table public.characters
alter column position_x set default 13;

alter table public.characters
alter column position_y set default 9;

create or replace function public.mark_character_first_login_seen(
  p_character_id uuid
)
returns void
language plpgsql
security definer
set search_path = public
as $$
begin
  update public.characters
  set is_first_login = false
  where id = p_character_id
    and account_id = (select auth.uid());

  if not found then
    raise exception 'character not found';
  end if;
end;
$$;

revoke all on function public.mark_character_first_login_seen(uuid) from public;

grant execute on function public.mark_character_first_login_seen(uuid) to authenticated;
