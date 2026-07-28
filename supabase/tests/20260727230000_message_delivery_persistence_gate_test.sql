begin;
create extension if not exists pgtap with schema extensions;
select plan(39);

select has_column('public', 'characters', 'persistence_revision', 'characters store persistence revision');
select has_column('public', 'characters', 'persistence_lineage_id', 'characters store persistence lineage');
select has_column('public', 'characters', 'persistence_snapshot_digest', 'characters store persistence digest');
select col_not_null('public', 'characters', 'persistence_revision', 'persistence revision is not null');
select is(
  (select column_default from information_schema.columns where table_schema = 'public' and table_name = 'characters' and column_name = 'persistence_revision'),
  '0',
  'persistence revision defaults to zero'
);
select ok(exists (
  select 1
  from pg_constraint
  join pg_class on pg_class.oid = pg_constraint.conrelid
  join pg_namespace on pg_namespace.oid = pg_class.relnamespace
  where pg_namespace.nspname = 'public'
    and pg_class.relname = 'characters'
    and pg_constraint.conname = 'characters_persistence_snapshot_identity'
    and pg_constraint.contype = 'c'
), 'snapshot identity has a database check');
select ok(exists (
  select 1
  from pg_constraint
  join pg_class on pg_class.oid = pg_constraint.conrelid
  join pg_namespace on pg_namespace.oid = pg_class.relnamespace
  where pg_namespace.nspname = 'public'
    and pg_class.relname = 'characters'
    and pg_constraint.conname = 'characters_persistence_revision_nonnegative'
    and pg_constraint.contype = 'c'
), 'persistence revision has a named nonnegative check');

select ok(
  to_regprocedure('public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)') is not null,
  'versioned save function exists'
);
select ok(
  to_regprocedure('public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)') is null,
  'unversioned public save overload is absent'
);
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
), 'service role can execute the versioned save');

insert into auth.users(instance_id, id, aud, role, email, encrypted_password, email_confirmed_at, raw_app_meta_data, raw_user_meta_data, created_at, updated_at)
values (
  '00000000-0000-0000-0000-000000000000',
  '10000000-0000-0000-0000-000000000004',
  'authenticated', 'authenticated', 'persistence-gate@example.test', crypt('test-password', gen_salt('bf')), now(),
  '{}'::jsonb, '{}'::jsonb, now(), now()
);
insert into public.characters(id, account_id, name)
values
  ('20000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000004', 'GateTest'),
  ('20000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000004', 'CrashReplacementWins'),
  ('20000000-0000-0000-0000-000000000006', '10000000-0000-0000-0000-000000000004', 'CrashOldWins');

create function pg_temp.gate_save(
  character_id uuid,
  revision bigint,
  expected_revision bigint,
  lineage_id uuid,
  digest text,
  saved_level integer
)
returns table(persisted_revision bigint, applied boolean, covered boolean, conflict_reason text)
language sql
as $$
  select *
  from public.save_runtime_character_state(
    character_id, revision, expected_revision, lineage_id, digest,
    'zone_1', 1, 1, saved_level, 0, 100, 100, 0, 0, 0,
    '[]', '[]', '[]', '[]', '[]', '[]', '[]'
  );
$$;

select throws_ok(
  $$select * from pg_temp.gate_save(
    '20000000-0000-0000-0000-000000000004', -1, 0,
    '30000000-0000-4000-8000-000000000004',
    'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 1
  )$$,
  'P0001', 'invalid_persistence_identity', 'negative persistence revision is rejected'
);
select throws_ok(
  $$select * from pg_temp.gate_save(
    '20000000-0000-0000-0000-000000000004', 1, 2,
    '30000000-0000-4000-8000-000000000004',
    'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 1
  )$$,
  'P0001', 'invalid_persistence_identity', 'expected revision above incoming revision is rejected'
);
select throws_ok(
  $$select * from pg_temp.gate_save(
    '20000000-0000-0000-0000-000000000004', 1, 0,
    '30000000-0000-4000-8000-000000000004', 'bad-digest', 1
  )$$,
  'P0001', 'invalid_persistence_identity', 'malformed digest is rejected'
);

select is((select applied from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000004', 10, 0,
  '30000000-0000-4000-8000-000000000004',
  'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 10
)), true, 'revision 10 applies over the migrated baseline');
select is((select applied from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000004', 11, 10,
  '30000000-0000-4000-8000-000000000004',
  'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', 11
)), true, 'revision 11 applies over expected revision 10');
select is((select covered from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000004', 11, 10,
  '30000000-0000-4000-8000-000000000004',
  'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', 99
)), true, 'equal revision and digest is idempotently covered');
select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000004'), 11, 'idempotent coverage does not rewrite the parent');
select is((select conflict_reason from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000004', 11, 10,
  '30000000-0000-4000-8000-000000000004',
  'cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc', 99
)), 'equal_revision_digest_mismatch', 'equal revision with another digest conflicts');
select is((select covered from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000004', 10, 0,
  '30000000-0000-4000-8000-000000000004',
  'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 99
)), true, 'lower same-lineage work is covered');
select is((select conflict_reason from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000004', 10, 0,
  '40000000-0000-4000-8000-000000000004',
  'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 99
)), 'different_lineage_stale_revision', 'lower different-lineage work conflicts');
select is((select conflict_reason from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000004', 12, 10,
  '40000000-0000-4000-8000-000000000004',
  'dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd', 99
)), 'different_lineage_base_mismatch', 'greater different-lineage work with an obsolete base conflicts');
select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000004'), 11, 'conflicts leave the stored parent unchanged');
select is((select persistence_lineage_id::text from public.characters where id = '20000000-0000-0000-0000-000000000004'), '30000000-0000-4000-8000-000000000004', 'conflicts leave lineage unchanged');
select is((select persistence_snapshot_digest from public.characters where id = '20000000-0000-0000-0000-000000000004'), 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', 'conflicts leave digest unchanged');

select is((select applied from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000005', 10, 0,
  '50000000-0000-4000-8000-000000000005',
  'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 10
)), true, 'crash fixture baseline applies');
select is((select applied from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000005', 11, 10,
  '60000000-0000-4000-8000-000000000005',
  'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', 11
)), true, 'replacement lineage can win from its loaded base');
select is((select conflict_reason from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000005', 11, 10,
  '50000000-0000-4000-8000-000000000005',
  'cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc', 12
)), 'equal_revision_digest_mismatch', 'delayed old equal revision conflicts after replacement wins');
select is((select conflict_reason from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000005', 12, 10,
  '50000000-0000-4000-8000-000000000005',
  'dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd', 12
)), 'different_lineage_base_mismatch', 'delayed old higher revision conflicts after replacement wins');
select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000005'), 11, 'crash-overlap loser cannot change stored projection');
select is((select persistence_revision from public.characters where id = '20000000-0000-0000-0000-000000000005'), 11::bigint, 'crash-overlap loser cannot change stored revision');

select is((select applied from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000006', 10, 0,
  '70000000-0000-4000-8000-000000000006',
  'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 10
)), true, 'old-lineage crash fixture baseline applies');
select is((select applied from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000006', 11, 10,
  '70000000-0000-4000-8000-000000000006',
  'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', 11
)), true, 'delayed old lineage can win first from the loaded base');
insert into public.character_skills(character_id, skill_id, level, current_experience)
values ('20000000-0000-0000-0000-000000000006', 'running', 2, 3);
select is((select conflict_reason from pg_temp.gate_save(
  '20000000-0000-0000-0000-000000000006', 11, 10,
  '80000000-0000-4000-8000-000000000006',
  'cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc', 12
)), 'equal_revision_digest_mismatch', 'replacement equal revision conflicts after the old lineage wins first');
select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000006'), 11, 'old-lineage winner retains its parent projection');
select is((select level from public.character_skills where character_id = '20000000-0000-0000-0000-000000000006' and skill_id = 'running'), 2, 'a conflict leaves child rows unchanged');

select throws_ok(
  $$select * from pg_temp.gate_save(
    '20000000-0000-0000-0000-000000000005', 12, 11,
    '60000000-0000-4000-8000-000000000005',
    'eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee', 0
  )$$,
  'P0001', 'invalid_character_snapshot', 'invalid projection rolls back the versioned transaction'
);
select is((select persistence_revision from public.characters where id = '20000000-0000-0000-0000-000000000005'), 11::bigint, 'invalid projection leaves revision unchanged');

select * from finish();
rollback;
