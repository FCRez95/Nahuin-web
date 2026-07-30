begin;
create extension if not exists pgtap with schema extensions;
select plan(19);

select ok(exists (
  select 1
  from pg_constraint
  join pg_class on pg_class.oid = pg_constraint.conrelid
  join pg_namespace on pg_namespace.oid = pg_class.relnamespace
  where pg_namespace.nspname = 'public'
    and pg_class.relname = 'character_skills'
    and pg_constraint.conname = 'character_skills_skill_id_valid'
    and pg_get_constraintdef(pg_constraint.oid) like '%dual_wielding%'
), 'the character skill constraint includes dual wielding');

insert into auth.users(instance_id, id, aud, role, email, encrypted_password, email_confirmed_at, raw_app_meta_data, raw_user_meta_data, created_at, updated_at)
values (
  '00000000-0000-0000-0000-000000000000',
  '10000000-0000-0000-0000-000000000017',
  'authenticated', 'authenticated', 'dual-wielding@example.test', crypt('test-password', gen_salt('bf')), now(),
  '{}'::jsonb, '{}'::jsonb, now(), now()
);
insert into public.characters(id, account_id, name)
values ('20000000-0000-0000-0000-000000000017', '10000000-0000-0000-0000-000000000017', 'DualWieldTest');

select lives_ok(
  $$insert into public.character_skills(character_id, skill_id, level, current_experience)
    values ('20000000-0000-0000-0000-000000000017', 'dual_wielding', 1, 3)$$,
  'a direct character skill row accepts dual wielding'
);
select is(
  (select current_experience from public.character_skills
   where character_id = '20000000-0000-0000-0000-000000000017'
     and skill_id = 'dual_wielding'),
  3,
  'the direct dual wielding skill row is retained'
);
select throws_ok(
  $$insert into public.character_skills(character_id, skill_id, level, current_experience)
    values ('20000000-0000-0000-0000-000000000017', 'unknown_skill', 1, 0)$$,
  '23514', null, 'the character skill constraint still rejects unknown skills'
);

select ok(not exists (
  select 1 from information_schema.routine_privileges
  where specific_schema = 'public'
    and routine_name = 'save_runtime_character_state_unversioned'
    and grantee = 'PUBLIC'
    and privilege_type = 'EXECUTE'
), 'public cannot execute the inner unversioned save');
select ok(not has_function_privilege(
  'anon',
  'public.save_runtime_character_state_unversioned(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)',
  'EXECUTE'
), 'anon cannot execute the inner unversioned save');
select ok(not has_function_privilege(
  'authenticated',
  'public.save_runtime_character_state_unversioned(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)',
  'EXECUTE'
), 'authenticated cannot execute the inner unversioned save');
select ok(not has_function_privilege(
  'service_role',
  'public.save_runtime_character_state_unversioned(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)',
  'EXECUTE'
), 'service role cannot bypass the versioned save through the inner function');

select ok(not exists (
  select 1 from information_schema.routine_privileges
  where specific_schema = 'public'
    and routine_name = 'save_runtime_character_state'
    and grantee = 'PUBLIC'
    and privilege_type = 'EXECUTE'
), 'public cannot execute the versioned save');
select ok(not has_function_privilege(
  'anon',
  'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)',
  'EXECUTE'
), 'anon cannot execute the versioned save');
select ok(not has_function_privilege(
  'authenticated',
  'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)',
  'EXECUTE'
), 'authenticated cannot execute the versioned save');
select ok(has_function_privilege(
  'service_role',
  'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)',
  'EXECUTE'
), 'service role retains access to the versioned save');

set local role service_role;
select lives_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000017',1,0,
    '30000000-0000-4000-8000-000000000017',
    'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
    'zone_1',23,23,1,0,100,100,0,0,0,
    '[{"skill_id":"dual_wielding","level":1,"current_experience":7}]',
    '[]','[]','[]','[]','[]','[]'
  )$$,
  'the versioned runtime save accepts dual wielding'
);
reset role;

select is(
  (select current_experience from public.character_skills
   where character_id = '20000000-0000-0000-0000-000000000017'
     and skill_id = 'dual_wielding'),
  7,
  'the versioned save persists dual wielding progress'
);
select is(
  (select persistence_revision from public.characters
   where id = '20000000-0000-0000-0000-000000000017'),
  1::bigint,
  'the valid dual wielding snapshot advances persistence revision'
);

set local role service_role;
select throws_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000017',2,1,
    '30000000-0000-4000-8000-000000000017',
    'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
    'zone_1',23,23,2,0,100,100,0,0,0,
    '[{"skill_id":"unknown_skill","level":1,"current_experience":0}]',
    '[]','[]','[]','[]','[]','[]'
  )$$,
  'P0001', 'invalid_skill_snapshot', 'an invalid skill rejects the complete versioned save'
);
reset role;

select is(
  (select persistence_revision from public.characters
   where id = '20000000-0000-0000-0000-000000000017'),
  1::bigint,
  'the invalid skill snapshot leaves persistence revision unchanged'
);
select is(
  (select level from public.characters
   where id = '20000000-0000-0000-0000-000000000017'),
  1,
  'the invalid skill snapshot leaves the parent character unchanged'
);
select is(
  (select current_experience from public.character_skills
   where character_id = '20000000-0000-0000-0000-000000000017'
     and skill_id = 'dual_wielding'),
  7,
  'the invalid skill snapshot leaves the prior skill projection unchanged'
);

select * from finish();
rollback;
