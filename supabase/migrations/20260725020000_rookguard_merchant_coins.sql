alter table public.characters
  add column coins integer not null default 0,
  add constraint characters_coins_nonnegative check (coins >= 0);

do $migration$
declare
  old_signature constant text :=
    'public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)';
  definition text;
  updated_definition text;
begin
  select pg_get_functiondef(old_signature::regprocedure) into definition;

  updated_definition := replace(
    definition,
    'p_current_mana integer,',
    E'p_current_mana integer,\n    p_coins integer,'
  );
  updated_definition := replace(
    updated_definition,
    'or p_current_mana < 0',
    E'or p_current_mana < 0\n     or p_coins is null\n     or p_coins < 0'
  );
  updated_definition := replace(
    updated_definition,
    'current_mana = p_current_mana,',
    E'current_mana = p_current_mana,\n    coins = p_coins,'
  );

  if updated_definition = definition
     or position('p_coins integer' in updated_definition) = 0
     or position('p_coins is null' in updated_definition) = 0
     or position('coins = p_coins' in updated_definition) = 0 then
    raise exception 'could not construct coin-bearing full-save function';
  end if;

  execute 'revoke all on function ' || old_signature || ' from public, anon, authenticated, service_role';
  execute 'drop function ' || old_signature;
  execute updated_definition;
end;
$migration$;

revoke all on function public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, integer, double precision, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) from public, anon, authenticated;

grant execute on function public.save_runtime_character_state(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, integer, double precision, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) to service_role;
