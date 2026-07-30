alter table public.character_skills
  drop constraint character_skills_skill_id_valid,
  add constraint character_skills_skill_id_valid check (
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
      'magic',
      'dual_wielding'
    )
  );

do $migration$
declare
  function_signature constant text :=
    'public.save_runtime_character_state_unversioned(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)';
  old_allowlist constant text :=
    E'''running'', ''dodging'', ''blocking'', ''unarmed_combat'', ''axe_fighting'',\n      ''sword_fighting'', ''club_fighting'', ''distance_fighting'', ''shield'', ''magic''';
  new_allowlist constant text :=
    E'''running'', ''dodging'', ''blocking'', ''unarmed_combat'', ''axe_fighting'',\n      ''sword_fighting'', ''club_fighting'', ''distance_fighting'', ''shield'', ''magic'',\n      ''dual_wielding''';
  definition text;
  updated_definition text;
begin
  select pg_get_functiondef(function_signature::regprocedure) into definition;

  updated_definition := replace(definition, old_allowlist, new_allowlist);

  if updated_definition = definition
     or length(definition) - length(replace(definition, old_allowlist, '')) <> length(old_allowlist)
     or position('''dual_wielding''' in updated_definition) = 0 then
    raise exception 'could not extend runtime-save skill allowlist';
  end if;

  execute updated_definition;
end;
$migration$;

revoke all on function public.save_runtime_character_state_unversioned(
  uuid, text, double precision, double precision, integer, integer, integer, integer,
  integer, integer, double precision, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb, jsonb
) from public, anon, authenticated, service_role;
