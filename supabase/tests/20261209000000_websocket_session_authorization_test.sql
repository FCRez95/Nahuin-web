begin;
create extension if not exists pgtap with schema extensions;
set local search_path = public, extensions;
select plan(11);

select ok(has_function_privilege('authenticated', 'public.authorize_game_session(uuid)', 'execute'),
  'authenticated users can check their game entry');
select ok(not has_function_privilege('anon', 'public.authorize_game_session(uuid)', 'execute'),
  'anonymous callers have no access');
select ok(not has_function_privilege('service_role', 'public.authorize_game_session(uuid)', 'execute'),
  'the save credential has no game authorization access');

insert into auth.users (id, email) values
  ('8f2bb541-cbf5-46f5-9e40-fda4d4adba01', 'session-owner@example.test'),
  ('8f2bb541-cbf5-46f5-9e40-fda4d4adba02', 'session-other@example.test');

insert into auth.sessions (id, user_id, created_at, updated_at) values
  ('118a382d-fd0c-4c2f-8d1b-5f28e846ef01', '8f2bb541-cbf5-46f5-9e40-fda4d4adba01', now(), now()),
  ('118a382d-fd0c-4c2f-8d1b-5f28e846ef02', '8f2bb541-cbf5-46f5-9e40-fda4d4adba02', now(), now());

insert into public.characters (id, account_id, name) values
  ('60ca11ca-ba33-4dc1-ac3c-bf9135afc201', '8f2bb541-cbf5-46f5-9e40-fda4d4adba01', 'Session Owner'),
  ('60ca11ca-ba33-4dc1-ac3c-bf9135afc202', '8f2bb541-cbf5-46f5-9e40-fda4d4adba02', 'Other Owner');

set local role authenticated;
set local request.jwt.claim.sub = '';
set local request.jwt.claims = '{"sub":"8f2bb541-cbf5-46f5-9e40-fda4d4adba01","session_id":"118a382d-fd0c-4c2f-8d1b-5f28e846ef01","exp":4102444800}';

select results_eq(
  'select * from public.authorize_game_session(''60ca11ca-ba33-4dc1-ac3c-bf9135afc201'')',
  $$values ('8f2bb541-cbf5-46f5-9e40-fda4d4adba01'::uuid,
            '118a382d-fd0c-4c2f-8d1b-5f28e846ef01'::uuid, 4102444800::bigint)$$,
  'an active sign-in returns the matching identity and signed expiry');
select is_empty(
  'select * from public.authorize_game_session(''60ca11ca-ba33-4dc1-ac3c-bf9135afc202'')',
  'another account’s character receives no grant');
select is_empty(
  'select * from public.authorize_game_session(''60ca11ca-ba33-4dc1-ac3c-bf9135afc203'')',
  'an unknown character receives no grant');

set local request.jwt.claims = '{"sub":"8f2bb541-cbf5-46f5-9e40-fda4d4adba01","session_id":"118a382d-fd0c-4c2f-8d1b-5f28e846ef02","exp":4102444800}';
select is_empty(
  'select * from public.authorize_game_session(''60ca11ca-ba33-4dc1-ac3c-bf9135afc201'')',
  'the auth session must belong to the signed-in account');

set local request.jwt.claims = '{"sub":"8f2bb541-cbf5-46f5-9e40-fda4d4adba01","exp":4102444800}';
select is_empty(
  'select * from public.authorize_game_session(''60ca11ca-ba33-4dc1-ac3c-bf9135afc201'')',
  'a token must identify its sign-in session');

set local request.jwt.claims = '{"sub":"8f2bb541-cbf5-46f5-9e40-fda4d4adba01","session_id":"118a382d-fd0c-4c2f-8d1b-5f28e846ef01","exp":1}';
select is_empty(
  'select * from public.authorize_game_session(''60ca11ca-ba33-4dc1-ac3c-bf9135afc201'')',
  'an expired token receives no grant');

set local request.jwt.claims = '{"sub":"8f2bb541-cbf5-46f5-9e40-fda4d4adba01","session_id":"118a382d-fd0c-4c2f-8d1b-5f28e846ef01","exp":"invalid"}';
select is_empty(
  'select * from public.authorize_game_session(''60ca11ca-ba33-4dc1-ac3c-bf9135afc201'')',
  'an invalid expiry receives no grant');

reset role;
delete from auth.sessions where id = '118a382d-fd0c-4c2f-8d1b-5f28e846ef01';
set local role authenticated;
set local request.jwt.claims = '{"sub":"8f2bb541-cbf5-46f5-9e40-fda4d4adba01","session_id":"118a382d-fd0c-4c2f-8d1b-5f28e846ef01","exp":4102444800}';
select is_empty(
  'select * from public.authorize_game_session(''60ca11ca-ba33-4dc1-ac3c-bf9135afc201'')',
  'revocation invalidates a session even with an unexpired access token');

reset role;
select * from finish();
rollback;
