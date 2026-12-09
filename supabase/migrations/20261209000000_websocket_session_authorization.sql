create function public.authorize_game_session(p_character_id uuid)
returns table (account_id uuid, session_id uuid, expires_at bigint)
language sql
stable
security definer
set search_path = ''
as $$
  with claims as (
    select auth.uid() as account_id,
           case when pg_catalog.pg_input_is_valid(auth.jwt() ->> 'session_id', 'uuid')
                then (auth.jwt() ->> 'session_id')::uuid end as session_id,
           case when pg_catalog.pg_input_is_valid(auth.jwt() ->> 'exp', 'bigint')
                then (auth.jwt() ->> 'exp')::bigint end as expires_at
  )
  select claims.account_id, claims.session_id, claims.expires_at
  from claims
  join auth.sessions as active_session
    on active_session.id = claims.session_id and active_session.user_id = claims.account_id
  join public.characters as owned_character
    on owned_character.id = p_character_id and owned_character.account_id = claims.account_id
  where claims.expires_at > extract(epoch from pg_catalog.statement_timestamp());
$$;

revoke all on function public.authorize_game_session(uuid) from public, anon, authenticated, service_role;
grant execute on function public.authorize_game_session(uuid) to authenticated;
