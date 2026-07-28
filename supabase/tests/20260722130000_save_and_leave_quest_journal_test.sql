begin;
create extension if not exists pgtap with schema extensions;
select plan(46);

select has_column('public', 'characters', 'running_distance_remainder', 'characters store Running remainder');
select has_column('public', 'characters', 'coins', 'characters store coins');
select has_column('public', 'character_quest_requirements', 'partial_count', 'requirements store fractional distance');
select ok(to_regprocedure('public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)') is null, 'old full-save signature is absent');
select ok(to_regprocedure('public.save_runtime_character_state(uuid,text,double precision,double precision,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)') is null, 'pre-coin full-save signature is absent');
select is(
  (select count(*)::integer from pg_proc where oid = to_regprocedure('public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)')),
  1,
  'exactly one new full-save signature exists'
);
select ok(not exists (
  select 1
  from information_schema.routine_privileges
  where specific_schema = 'public'
    and routine_name = 'save_runtime_character_state'
    and grantee = 'PUBLIC'
    and privilege_type = 'EXECUTE'
), 'public cannot execute full save');
select ok(not has_function_privilege('anon', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'anon cannot execute full save');
select ok(not has_function_privilege('authenticated', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'authenticated cannot execute full save');
select ok(has_function_privilege('service_role', 'public.save_runtime_character_state(uuid,bigint,bigint,uuid,text,text,double precision,double precision,integer,integer,integer,integer,integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb)', 'EXECUTE'), 'service role can execute full save');
select ok(not has_function_privilege('service_role', 'public.accept_character_quest(uuid,text,jsonb)', 'EXECUTE'), 'service role cannot call dormant accept RPC');
select ok(not has_function_privilege('service_role', 'public.advance_character_quest_requirement(uuid,text,text)', 'EXECUTE'), 'service role cannot call dormant advancement RPC');
select ok(not has_function_privilege('service_role', 'public.complete_character_quest(uuid,text)', 'EXECUTE'), 'service role cannot call dormant completion RPC');

insert into auth.users(instance_id, id, aud, role, email, encrypted_password, email_confirmed_at, raw_app_meta_data, raw_user_meta_data, created_at, updated_at)
values (
  '00000000-0000-0000-0000-000000000000',
  '10000000-0000-0000-0000-000000000002',
  'authenticated', 'authenticated', 'save-contract@example.test', crypt('test-password', gen_salt('bf')), now(),
  '{}'::jsonb, '{}'::jsonb, now(), now()
);
insert into public.characters(id, account_id, name)
values ('20000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000002', 'SaveTest');

set local role service_role;
select lives_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000002',1,0,'30000000-0000-4000-8000-000000000002','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','rookguard_zone2',5,8,1,0,100,100,0,0,0,
    '[]','[]','[]','[]','[]','[]','[]'
  )$$,
  'fresh character saves empty non-null collections'
);
reset role;
select is((select count(*)::integer from public.character_skills where character_id = '20000000-0000-0000-0000-000000000002'), 0, 'fresh save has zero skills');
select is((select count(*)::integer from public.character_quests where character_id = '20000000-0000-0000-0000-000000000002'), 0, 'fresh save has empty journal');
select is((select running_distance_remainder from public.characters where id = '20000000-0000-0000-0000-000000000002'), 0::double precision, 'fresh save has zero Running remainder');

set local role service_role;
select lives_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000002',2,1,'30000000-0000-4000-8000-000000000002','bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb','rookguard_zone2',6,9,2,25,90,80,41,1,25,
    '[{"skill_id":"running","level":1,"current_experience":0},{"skill_id":"unarmed_combat","level":1,"current_experience":5}]',
    '[{"slot":"main_hand","item_id":"training_axe"}]',
    '[{"item_id":"cloth_boots","quantity":2}]',
    '[{"element_mark_id":"fire","acquired_at":"2026-07-22T20:00:00Z"}]',
    '[{"element_mark_id":"fire","specialization_mark_id":"attack","depth":1}]',
    '[{"mark_category":"aim","mark_id":"projectile","unlocked":true,"level":1,"current_progress":0,"progress_to_next":10}]',
    '[{"quest_id":"rookguard_running_initiation","status":"active","accepted_at":"2026-07-22T20:00:00Z","completed_at":null,"requirement_count":2,"requirements":[{"requirement_id":"travel_200_world_units","current_count":25,"required_count":200,"sequence_index":0,"partial_count":0.5},{"requirement_id":"return_to_support_skills_instructor","current_count":0,"required_count":1,"sequence_index":1,"partial_count":0}]}]'
  )$$,
  'full durable projection saves atomically'
);
reset role;
select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000002'), 2, 'full save replaces character level');
select is((select coins from public.characters where id = '20000000-0000-0000-0000-000000000002'), 41, 'full save stores coins');
select is((select running_distance_remainder from public.characters where id = '20000000-0000-0000-0000-000000000002'), 25::double precision, 'full save stores Running remainder');
select is((select current_experience from public.character_skills where character_id = '20000000-0000-0000-0000-000000000002' and skill_id = 'unarmed_combat'), 5, 'action-learned Unarmed persists normally');
select is((select quantity from public.character_inventory where character_id = '20000000-0000-0000-0000-000000000002' and item_id = 'cloth_boots'), 2, 'inventory replacement persists');
select is((select status from public.character_quests where character_id = '20000000-0000-0000-0000-000000000002' and quest_id = 'rookguard_running_initiation'), 'active', 'quest parent persists');
select is((select partial_count from public.character_quest_requirements where character_id = '20000000-0000-0000-0000-000000000002' and requirement_id = 'travel_200_world_units'), 0.5::double precision, 'quest distance fraction persists');

set local role service_role;
select lives_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000002',2,1,'30000000-0000-4000-8000-000000000002','bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb','rookguard_zone2',6,9,2,25,90,80,41,1,25,
    '[{"skill_id":"running","level":1,"current_experience":0},{"skill_id":"unarmed_combat","level":1,"current_experience":5}]',
    '[{"slot":"main_hand","item_id":"training_axe"}]',
    '[{"item_id":"cloth_boots","quantity":2}]',
    '[{"element_mark_id":"fire","acquired_at":"2026-07-22T20:00:00Z"}]',
    '[{"element_mark_id":"fire","specialization_mark_id":"attack","depth":1}]',
    '[{"mark_category":"aim","mark_id":"projectile","unlocked":true,"level":1,"current_progress":0,"progress_to_next":10}]',
    '[{"quest_id":"rookguard_running_initiation","status":"active","accepted_at":"2026-07-22T20:00:00Z","completed_at":null,"requirement_count":2,"requirements":[{"requirement_id":"travel_200_world_units","current_count":25,"required_count":200,"sequence_index":0,"partial_count":0.5},{"requirement_id":"return_to_support_skills_instructor","current_count":0,"required_count":1,"sequence_index":1,"partial_count":0}]}]'
  )$$,
  'identical non-overlapping full save is semantically idempotent'
);
reset role;
select is((select count(*)::integer from public.character_inventory where character_id = '20000000-0000-0000-0000-000000000002' and item_id = 'cloth_boots'), 1, 'idempotent replacement leaves one semantic inventory row');

set local role service_role;
select throws_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000002',3,2,'30000000-0000-4000-8000-000000000002','cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc','zone_1',1,1,9,0,100,100,41,0,100,
    '[{"skill_id":"running","level":1,"current_experience":0}]','[]','[]','[]','[]','[]','[]'
  )$$,
  'P0001', 'invalid_character_snapshot', 'remainder 100 is rejected'
);
reset role;
select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000002'), 2, 'remainder-bound failure rolls back character');

set local role service_role;
select throws_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000002',3,2,'30000000-0000-4000-8000-000000000002','cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc','zone_1',1,1,9,0,100,100,41,0,1,
    '[]','[]','[]','[]','[]','[]','[]'
  )$$,
  'P0001', 'unlearned_running_remainder', 'nonzero remainder without Running is rejected'
);
reset role;
select is((select running_distance_remainder from public.characters where id = '20000000-0000-0000-0000-000000000002'), 25::double precision, 'unlearned-remainder failure rolls back state');

set local role service_role;
select throws_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000002',3,2,'30000000-0000-4000-8000-000000000002','cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc','zone_1',1,1,9,0,100,100,41,0,0,
    '[]','[]','[]','[]','[]','[]',
    '[{"quest_id":"completed_bad_partial","status":"completed","accepted_at":"2026-07-22T20:00:00Z","completed_at":"2026-07-22T21:00:00Z","requirement_count":1,"requirements":[{"requirement_id":"return","current_count":1,"required_count":1,"sequence_index":0,"partial_count":0.5}]}]'
  )$$,
  'P0001', 'invalid_quest_requirement_snapshot', 'completed requirement rejects nonzero partial count'
);
reset role;
select is((select count(*)::integer from public.character_quests where character_id = '20000000-0000-0000-0000-000000000002'), 1, 'invalid quest fraction rolls back journal');

set local role service_role;
select throws_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000002',3,2,'30000000-0000-4000-8000-000000000002','cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc','zone_1',1,1,9,0,100,100,41,0,0,
    '[]','[]','[{"item_id":"cloth_hood","quantity":1}]','[]',
    '[{"element_mark_id":"fire","specialization_mark_id":"attack","depth":1}]','[]','[]'
  )$$,
  '23503', null, 'late invalid magic path rolls back already-attempted replacements'
);
reset role;
select is((select level from public.characters where id = '20000000-0000-0000-0000-000000000002'), 2, 'late SQL failure rolls back character replacement');
select is((select item_id from public.character_inventory where character_id = '20000000-0000-0000-0000-000000000002'), 'cloth_boots', 'late SQL failure rolls back inventory replacement');
select is((select quest_id from public.character_quests where character_id = '20000000-0000-0000-0000-000000000002'), 'rookguard_running_initiation', 'late SQL failure rolls back quest replacement');

set local role service_role;
select throws_ok(
  $$select public.save_runtime_character_state(
    '20000000-0000-0000-0000-000000000002',3,2,'30000000-0000-4000-8000-000000000002','cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc','zone_1',1,1,9,0,100,100,41,0,0,
    '[]','[]','[]','[]','[]','[]',
    '[{"quest_id":"early_return","status":"active","accepted_at":"2026-07-22T20:00:00Z","completed_at":null,"requirement_count":2,"requirements":[{"requirement_id":"work","current_count":0,"required_count":1,"sequence_index":0,"partial_count":0},{"requirement_id":"return","current_count":1,"required_count":1,"sequence_index":1,"partial_count":0}]}]'
  )$$,
  'P0001', 'invalid_quest_requirement_state', 'final return cannot progress before earlier requirements'
);
reset role;
select is((select quest_id from public.character_quests where character_id = '20000000-0000-0000-0000-000000000002'), 'rookguard_running_initiation', 'early-return failure preserves journal');

select throws_ok(
  $$update public.characters set running_distance_remainder = 100 where id = '20000000-0000-0000-0000-000000000002'$$,
  '23514', null, 'table constraint rejects Running remainder at 100'
);
select throws_ok(
  $$update public.character_quest_requirements set partial_count = 1 where character_id = '20000000-0000-0000-0000-000000000002'$$,
  '23514', null, 'table constraint rejects requirement partial count at 1'
);
select is((select count(*)::integer from public.character_skills where character_id = '20000000-0000-0000-0000-000000000002'), 2, 'failed saves preserve skills');
select is((select count(*)::integer from public.character_equipment where character_id = '20000000-0000-0000-0000-000000000002'), 1, 'failed saves preserve equipment');
select is((select count(*)::integer from public.character_elemental_marks where character_id = '20000000-0000-0000-0000-000000000002'), 1, 'failed saves preserve elemental marks');
select is((select count(*)::integer from public.character_magic_paths where character_id = '20000000-0000-0000-0000-000000000002'), 1, 'failed saves preserve magic paths');
select is((select count(*)::integer from public.character_learned_magic_marks where character_id = '20000000-0000-0000-0000-000000000002'), 1, 'failed saves preserve learned magic');

select * from finish();
rollback;
