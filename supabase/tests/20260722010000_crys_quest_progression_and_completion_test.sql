begin;
create extension if not exists pgtap with schema extensions;
select plan(19);

select has_column('public', 'characters', 'running_distance_remainder', 'characters store Running remainder');
select has_column('public', 'characters', 'coins', 'characters store coins');
select has_column('public', 'character_quest_requirements', 'partial_count', 'quest requirements store fractions');
select ok(not has_function_privilege('service_role', 'public.accept_character_quest(uuid,text,jsonb)', 'EXECUTE'), 'service role cannot use dormant quest acceptance RPC');
select ok(not has_function_privilege('service_role', 'public.advance_character_quest_requirement(uuid,text,text)', 'EXECUTE'), 'service role cannot use dormant quest advancement RPC');
select ok(not has_function_privilege('service_role', 'public.complete_character_quest(uuid,text)', 'EXECUTE'), 'service role cannot use dormant quest completion RPC');
select ok(to_regprocedure('public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)') is null, 'old defaulted full-save signature is absent');
select ok(to_regprocedure('public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)') is null, 'pre-coin full-save signature is absent');
select ok(to_regprocedure('public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)') is not null, 'versioned full-save signature exists');
select ok(not has_function_privilege('authenticated', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'authenticated cannot save runtime state');
select ok(not has_function_privilege('anon', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'anon cannot save runtime state');
select ok(has_function_privilege('service_role', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'service role can save runtime state');

insert into auth.users(instance_id, id, aud, role, email, encrypted_password, email_confirmed_at, raw_app_meta_data, raw_user_meta_data, created_at, updated_at)
values (
  '00000000-0000-0000-0000-000000000000',
  '10000000-0000-0000-0000-000000000001',
  'authenticated', 'authenticated', 'quest-contract@example.test', crypt('test-password', gen_salt('bf')), now(),
  '{}'::jsonb, '{}'::jsonb, now(), now()
);
insert into public.characters(id, account_id, name)
values ('20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', 'QuestTest');

insert into public.character_quests(character_id, quest_id, status, accepted_at, requirement_count)
values ('20000000-0000-0000-0000-000000000001', 'rookguard_first_steps_beyond_stone', 'active', '2026-07-22T20:00:00Z', 2);
insert into public.character_quest_requirements(character_id, quest_id, requirement_id, current_count, required_count, sequence_index, partial_count)
values
  ('20000000-0000-0000-0000-000000000001', 'rookguard_first_steps_beyond_stone', 'speak_with_crys', 1, 1, 0, 0),
  ('20000000-0000-0000-0000-000000000001', 'rookguard_first_steps_beyond_stone', 'return_to_gateway_crystal', 0, 1, 1, 0);

select is((select requirement_count from public.character_quests where character_id = '20000000-0000-0000-0000-000000000001'), 2, 'direct Quest 1 fixture uses final schema');
select is((select count(*)::integer from public.character_quest_requirements where character_id = '20000000-0000-0000-0000-000000000001'), 2, 'direct Quest 1 requirements are present');

set local role authenticated;
select set_config('request.jwt.claim.sub', '10000000-0000-0000-0000-000000000001', true);
select throws_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000001',1,0,'30000000-0000-4000-8000-000000000001','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','zone_1',1,1,1,0,100,100,0,0,0,
    '[]','[]','[]','[]','[]','[]','[]'
  )$$,
  '42501', null, 'owning authenticated user cannot forge runtime state'
);
reset role;

set local role service_role;
select lives_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000001',1,0,'30000000-0000-4000-8000-000000000001','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','zone_1',2,3,2,25,90,80,37,0,0,
    '[]','[]','[]','[]','[]','[]',
    '[{"quest_id":"rookguard_first_steps_beyond_stone","status":"active","accepted_at":"2026-07-22T20:00:00Z","completed_at":null,"requirement_count":2,"requirements":[{"requirement_id":"speak_with_crys","current_count":1,"required_count":1,"sequence_index":0,"partial_count":0},{"requirement_id":"return_to_gateway_crystal","current_count":0,"required_count":1,"sequence_index":1,"partial_count":0}]}]'
  )$$,
  'service role saves the final Quest 1 snapshot'
);
reset role;

select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000001'), 2, 'service-role save updates runtime character projection');
select is((select coins from public.characters where id = '20000000-0000-0000-0000-000000000001'), 37, 'service-role save updates coins');
select is((select current_count from public.character_quest_requirements where character_id = '20000000-0000-0000-0000-000000000001' and requirement_id = 'speak_with_crys'), 1, 'service-role save replaces Quest 1 progress');

select * from finish();
rollback;
