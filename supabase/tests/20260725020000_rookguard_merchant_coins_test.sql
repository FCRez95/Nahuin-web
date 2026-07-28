begin;
create extension if not exists pgtap with schema extensions;
select plan(18);

select has_column('public', 'characters', 'coins', 'characters store coins');
select is(
  (select column_default from information_schema.columns where table_schema = 'public' and table_name = 'characters' and column_name = 'coins'),
  '0',
  'coins default to zero'
);
select col_not_null('public', 'characters', 'coins', 'coins are not null');
select ok(exists (
  select 1
  from pg_constraint
  join pg_class on pg_class.oid = pg_constraint.conrelid
  join pg_namespace on pg_namespace.oid = pg_class.relnamespace
  where pg_namespace.nspname = 'public'
    and pg_class.relname = 'characters'
    and pg_constraint.conname = 'characters_coins_nonnegative'
    and pg_constraint.contype = 'c'
), 'coins have a non-negative check');
select ok(
  to_regprocedure('public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)') is null,
  'pre-coin full-save overload is absent'
);
select is(
  (select count(*)::integer from pg_proc join pg_namespace on pg_namespace.oid = pg_proc.pronamespace where nspname = 'public' and proname = 'save_runtime_character_state'),
  1,
  'exactly one full-save overload exists'
);
select ok(not exists (
  select 1 from information_schema.routine_privileges
  where specific_schema = 'public' and routine_name = 'save_runtime_character_state'
    and grantee = 'PUBLIC' and privilege_type = 'EXECUTE'
), 'public cannot execute full save');
select ok(not has_function_privilege('anon', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'anon cannot execute full save');
select ok(not has_function_privilege('authenticated', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'authenticated cannot execute full save');
select ok(has_function_privilege('service_role', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'service role can execute full save');

insert into auth.users(instance_id, id, aud, role, email, encrypted_password, email_confirmed_at, raw_app_meta_data, raw_user_meta_data, created_at, updated_at)
values (
  '00000000-0000-0000-0000-000000000000',
  '10000000-0000-0000-0000-000000000003',
  'authenticated', 'authenticated', 'coin-contract@example.test', crypt('test-password', gen_salt('bf')), now(),
  '{}'::jsonb, '{}'::jsonb, now(), now()
);
insert into public.characters(id, account_id, name)
values ('20000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000003', 'CoinTest');

select is((select coins from public.characters where id = '20000000-0000-0000-0000-000000000003'), 0, 'new characters begin with zero coins');
select throws_ok(
  $$update public.characters set coins = -1 where id = '20000000-0000-0000-0000-000000000003'$$,
  '23514', null, 'direct negative coins are rejected'
);

set local role service_role;
select lives_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000003',1,0,'30000000-0000-4000-8000-000000000003','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','rookguard_zone2',5,8,1,0,100,100,25,0,0,
    '[]','[]','[{"item_id":"cloth_boots","quantity":2}]','[]','[]','[]','[]'
  )$$,
  'service-role full save persists coins with inventory'
);
reset role;
select is((select coins from public.characters where id = '20000000-0000-0000-0000-000000000003'), 25, 'full save writes coins');
select is((select quantity from public.character_inventory where character_id = '20000000-0000-0000-0000-000000000003' and item_id = 'cloth_boots'), 2, 'full save writes inventory');

set local role service_role;
select throws_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000003',2,1,'30000000-0000-4000-8000-000000000003','bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb','rookguard_zone2',5,8,1,0,100,100,-1,0,0,
    '[]','[]','[{"item_id":"cloth_hood","quantity":1}]','[]','[]','[]','[]'
  )$$,
  'P0001', 'invalid_character_snapshot', 'negative RPC coins are rejected'
);
reset role;
select is((select coins from public.characters where id = '20000000-0000-0000-0000-000000000003'), 25, 'negative RPC rolls back coins');
select is((select item_id from public.character_inventory where character_id = '20000000-0000-0000-0000-000000000003'), 'cloth_boots', 'negative RPC rolls back inventory');

select * from finish();
rollback;
