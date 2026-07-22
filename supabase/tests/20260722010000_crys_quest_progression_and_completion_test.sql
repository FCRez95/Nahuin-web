begin;
create extension if not exists pgtap with schema extensions;
select plan(24);

select has_column('public', 'character_quests', 'requirement_count', 'parent snapshots requirement count');
select has_column('public', 'character_quest_requirements', 'required_count', 'requirements snapshot their bound');
select has_column('public', 'character_quest_requirements', 'sequence_index', 'requirements snapshot their order');
select ok(not has_function_privilege('authenticated', 'public.accept_character_quest(uuid,text,jsonb)', 'EXECUTE'), 'authenticated cannot accept quests');
select ok(not has_function_privilege('authenticated', 'public.advance_character_quest_requirement(uuid,text,text)', 'EXECUTE'), 'authenticated cannot advance quests');
select ok(not has_function_privilege('authenticated', 'public.complete_character_quest(uuid,text)', 'EXECUTE'), 'authenticated cannot complete quests');
select ok(not has_function_privilege('authenticated', 'public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'authenticated cannot save runtime state');
select ok(has_function_privilege('service_role', 'public.accept_character_quest(uuid,text,jsonb)', 'EXECUTE'), 'service role can accept quests');
select ok(has_function_privilege('service_role', 'public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'service role can save runtime state');

insert into auth.users(instance_id, id, aud, role, email, encrypted_password, email_confirmed_at, raw_app_meta_data, raw_user_meta_data, created_at, updated_at)
values (
  '00000000-0000-0000-0000-000000000000',
  '10000000-0000-0000-0000-000000000001',
  'authenticated', 'authenticated', 'quest-contract@example.test', crypt('test-password', gen_salt('bf')), now(),
  '{}'::jsonb, '{}'::jsonb, now(), now()
);
insert into public.characters(id, account_id, name)
values ('20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', 'QuestTest');

create temporary table quest_contract_state(value jsonb, first_completed_at text) on commit drop;
insert into quest_contract_state(value)
select public.accept_character_quest(
  '20000000-0000-0000-0000-000000000001',
  'generic_contract_quest',
  '[{"requirement_id":"first","required_count":1,"sequence_index":0},{"requirement_id":"second","required_count":1,"sequence_index":1}]'::jsonb
);

select is((select value->>'status' from quest_contract_state), 'active', 'generic snapshot acceptance starts active');
select is((select (value->>'requirement_count')::integer from quest_contract_state), 2, 'parent records the expected row count');
select is((select value->'requirements'->0->>'requirement_id' from quest_contract_state), 'first', 'canonical result preserves sequence order');
select throws_ok(
  $$select public.accept_character_quest('20000000-0000-0000-0000-000000000001','generic_contract_quest','[{"requirement_id":"changed","required_count":1,"sequence_index":0}]'::jsonb)$$,
  'P0001', 'quest_definition_mismatch', 'acceptance retry rejects a different definition'
);
select throws_ok(
  $$select public.accept_character_quest('20000000-0000-0000-0000-000000000001','bad_order','[{"requirement_id":"first","required_count":1,"sequence_index":1}]'::jsonb)$$,
  'P0001', 'invalid_requirement_snapshot', 'acceptance rejects a gapped sequence'
);
select throws_ok(
  $$select public.complete_character_quest('20000000-0000-0000-0000-000000000001','generic_contract_quest')$$,
  'P0001', 'quest_not_ready', 'completion rejects incomplete requirements'
);

update quest_contract_state set value = public.advance_character_quest_requirement(
  '20000000-0000-0000-0000-000000000001','generic_contract_quest','first'
);
select is((select value->'requirements'->0->>'current_count' from quest_contract_state), '1', 'first objective advances exactly once');
update quest_contract_state set value = public.advance_character_quest_requirement(
  '20000000-0000-0000-0000-000000000001','generic_contract_quest','first'
);
select is((select value->'requirements'->0->>'current_count' from quest_contract_state), '1', 'already-complete earlier objective replays unchanged');
update quest_contract_state set value = public.advance_character_quest_requirement(
  '20000000-0000-0000-0000-000000000001','generic_contract_quest','second'
);
select is((select value->>'status' from quest_contract_state), 'ready_to_turn_in', 'final advancement derives ready status');
update quest_contract_state set value = public.complete_character_quest(
  '20000000-0000-0000-0000-000000000001','generic_contract_quest'
);
update quest_contract_state set first_completed_at = value->>'completed_at';
select is((select value->>'status' from quest_contract_state), 'completed', 'turn-in derives completed status');
select ok((select first_completed_at is not null from quest_contract_state), 'turn-in records completion time');
update quest_contract_state set value = public.complete_character_quest(
  '20000000-0000-0000-0000-000000000001','generic_contract_quest'
);
select is((select value->>'completed_at' from quest_contract_state), (select first_completed_at from quest_contract_state), 'completion retry preserves timestamp');

set local role authenticated;
select set_config('request.jwt.claim.sub', '10000000-0000-0000-0000-000000000001', true);
select throws_ok(
  $$select public.save_runtime_character_state('20000000-0000-0000-0000-000000000001','zone_1',1,1,9,9,100,100,0)$$,
  '42501', null, 'owning authenticated user cannot forge runtime state'
);
reset role;
set local role service_role;
select lives_ok(
  $$select public.save_runtime_character_state('20000000-0000-0000-0000-000000000001','zone_1',2,3,2,25,90,80,0)$$,
  'service role can save disposable runtime state'
);
reset role;
select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000001'), 2, 'service-role save updates runtime character projection');

select * from finish();
rollback;
