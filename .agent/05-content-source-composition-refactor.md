# Extract authored content into explicit content sources

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.md` from the repository root.

## Purpose / Big Picture

After this refactor, adding another Gateway Crystal or information-only NPC has one obvious home instead of requiring authored IDs and prose to be mixed into generic registry files. Gateway Crystal NPCs, quests, and quest dialogue live in `server/internal/content/gateway_crystal_content.go`; Crys and future information-only NPCs live in `server/internal/content/information_content.go`; instructors remain in `server/internal/content/instructor_content.go`. `server/internal/content/registry.go` becomes a small composition root that explicitly gathers those sources and validates the finished catalog.

This is an internal organization change, not a gameplay change. A player entering RookGuard Stage 2 must still see the same six NPCs and receive the same Quest 1, Crys information topics, eight instructor lessons, rewards, and conversations. A developer can observe the improvement by reading the content package and by adding a fixture content source in a test without editing a generic quest, NPC, or dialogue implementation. The working result is demonstrated by exact catalog tests, construction-failure tests for broken cross-source references, the existing interaction and transport suites, and a server startup whose `/healthz` endpoint responds only after `content.NewDefaultRegistry` succeeds.

## Progress

- [x] (2026-07-24 03:10Z) Read `AGENTS.md`, `.agent/PLANS.md`, the relevant completed registry/information/instructor ExecPlans, and the current content, interaction, world, protocol, and transport references.
- [x] (2026-07-24 03:10Z) Inventoried the current ownership problem, exact default catalog, exported identifier consumers, cross-reference validation, defensive-copy behavior, and Crys's two-stage information construction.
- [x] (2026-07-24 03:10Z) Verified the clean baseline: the focused content/interaction/questflow/world/protocol/transport tests and `go test ./...` pass from `server`.
- [x] (2026-07-24 03:10Z) Created this implementation-ready ExecPlan. No application code, tests, product documentation, maps, protocol definitions, or database files were changed.
- [x] (2026-07-24 03:32Z) Milestone 1: introduced the common content bundle, converted instructor assembly without relocating authored content, added six-field merge coverage, and passed the focused content and consumer suites.
- [x] (2026-07-24 03:35Z) Milestone 2: extracted Gateway Crystal and Crys/information content, flattened the canonical ten-topic hierarchy, deleted the patch function, reduced `NewDefaultRegistry` to explicit composition, and passed source-membership, freshness, audit, and focused consumer checks.
- [x] (2026-07-24 03:38Z) Milestone 3: proved source-order independence and missing/duplicate failure behavior, passed the generic-source audit, `go vet`, full and race suites, and received HTTP 200 from the real server's `/healthz`.

## Surprises & Discoveries

- Observation: `dialogue.go`, `quest.go`, and `registry.go` mix two responsibilities because the Gateway Crystal preceded every other server-authored NPC interaction.
  Evidence: `server/internal/content/dialogue.go` begins with the Crystal dialogue-set and four variant IDs; `server/internal/content/quest.go` begins with Quest 1, Crystal, Crys, and requirement IDs; `server/internal/content/registry.go::NewDefaultRegistry` contains the complete Quest 1, Crystal, Crys, and Crystal dialogue literals. Git history shows those definitions arrived with the initial registry work, while the later instructor feature added `instructor_content.go`.

- Observation: the default registry already has a feature-source pattern, but `instructorContent` returns five parallel slices and cannot carry information dialogues.
  Evidence: `server/internal/content/instructor_content.go::instructorContent` returns quests, NPCs, dialogues, dialogue sets, and dialogue groups as separate return values. `NewDefaultRegistry` manually appends all five, then separately handles Crys information.

- Observation: Crys's canonical information definition is currently constructed in two phases.
  Evidence: `NewDefaultRegistry` creates five root topics, then `server/internal/content/crys_skills_information.go::crysInformationWithInstructorSkills` replaces the `skills` root text and appends five child topics. The installed result is one information dialogue with ten topics, not either partial value.

- Observation: moving an exported Go identifier between files in the same package is invisible to importing packages.
  Evidence: consumers refer to names such as `content.NPCIDRookGuardCrys` and `content.DialogueIDRookGuardGatewayOffer`; Go exports at package scope rather than file scope. Preserving the names, types, values, and package avoids a consumer migration.

- Observation: aggregate validation already has the correct authority for references that cross content sources.
  Evidence: `server/internal/content/registry.go::validateCrossReferences` rejects missing quest givers, missing talk/return targets, wrong interaction content, missing dialogue sets/quests, invalid dialogue actions, and group/giver mismatches only after all subregistries have been constructed.

- Observation: top-level registries normalize definition order, while authored order inside a definition remains meaningful.
  Evidence: `QuestRegistry`, `NPCRegistry`, `DialogueRegistry`, and `InformationDialogueRegistry` sort their ID lists. `QuestDefinition.Requirements`, `DialogueDefinition.Pages`, `QuestDialogueGroupDefinition.LessonSetIDs`, and `InformationDialogueDefinition.Topics` preserve authored slice order. Source merge order therefore must not change the final top-level catalog, but each source must preserve its own nested order exactly.

- Observation: the public aggregate constructors are used well beyond the content package.
  Evidence: the game server and transport defaults call `NewDefaultRegistry`; world, interaction, questflow, combat, protocol, persistence, and transport tests use the exported content IDs and registry accessors. `world/state_npcs_test.go` also calls `NewRegistry(nil, nil, nil, nil, nil, nil)`. The refactor must not change either exported constructor signature.

- Observation: current tests already provide strong behavioral and immutability coverage.
  Evidence: `server/internal/content/registry_test.go` asserts nine quests, six NPCs, thirty-five dialogues, nine dialogue sets, five dialogue groups, the exact ten-topic Crys hierarchy, dialogue behavior, deterministic ordering, deep defensive copies, duplicate rejection, and aggregate cross-reference rejection. New tests should focus on source composition rather than rewriting this coverage.

- Observation: current product and architecture documents describe content ownership but do not promise the present file layout.
  Evidence: searches under `docs` find no reference to `instructor_content.go`, `crys_skills_information.go`, `NewDefaultRegistry`, or the current location of Crystal/Crys literals. No product-document change is needed for a behavior-preserving package reorganization.

- Observation: the workspace sandbox does not permit the loopback listener used by Go's `httptest` transport tests.
  Evidence: the first focused consumer run passed content, interaction, questflow, world, protocol, combat, and persistence but failed in `httptest.newLocalListener` with `listen tcp6 [::1]:0: bind: operation not permitted`. Repeating the same command with local-listener permission passed all eight packages.

- Observation: the default Go build cache location can also be read-restricted in the workspace sandbox even after earlier test runs have populated it.
  Evidence: a Milestone 3 content test attempt failed opening an artifact under `/Users/fabiorezende/Library/Caches/go-build` with `operation not permitted`. Setting `GOCACHE=/tmp/nahuin-go-cache` made `go test`, `go vet`, and the race suite repeatably pass without changing repository files.

## Decision Log

- Decision: organize authored content into `gateway_crystal_content.go`, `information_content.go`, and the existing `instructor_content.go`, all in package `content`.
  Rationale: these are the content families selected by the user. Keeping one package preserves current unexported helpers, exported identifier paths, and aggregate validation without creating package cycles or a new public API.
  Date/Author: 2026-07-24 / Codex.

- Decision: Gateway Crystal content owns Quest 1 even though its first requirement targets Crys.
  Rationale: the Gateway Crystal gives, resolves dialogue for, accepts, and rewards Quest 1. Crys is an independently owned target. The final aggregate validates the cross-source reference after both sources are merged.
  Date/Author: 2026-07-24 / Codex.

- Decision: information content owns both the Crys NPC definition and Crys's complete information dialogue.
  Rationale: an information NPC's identity, interaction type, information-content ID, introduction, and topics form one cohesive authored unit. Keeping Crys out of Gateway Crystal content also establishes the intended home for future information-only NPCs.
  Date/Author: 2026-07-24 / Codex.

- Decision: introduce an unexported `contentDefinitions` bundle with all six definition collections accepted by `NewRegistry`.
  Rationale: one common value replaces the instructor function's five parallel returns, can represent information sources, and lets `NewDefaultRegistry` treat every source uniformly. It is assembly infrastructure, not another runtime registry.
  Date/Author: 2026-07-24 / Codex.

- Decision: compose a fixed, explicit list of source functions in `NewDefaultRegistry`; do not use `init`, reflection, filesystem discovery, mutable package-global registration, or side-effect imports.
  Rationale: explicit composition makes startup content reviewable, deterministic, and testable. A new source is intentionally activated by adding one function call to the composition root. “Dynamic loading” in this plan means uniform assembly of returned definitions, not runtime plugin discovery.
  Date/Author: 2026-07-24 / Codex.

- Decision: keep `NewRegistry` and `NewDefaultRegistry` signatures unchanged and leave validation in the existing registries.
  Rationale: consumers require no migration, alternate registries remain possible, and duplicate/cross-reference failures retain one authoritative construction boundary. `mergeContentDefinitions` only concatenates source collections; it does not silently deduplicate or validate.
  Date/Author: 2026-07-24 / Codex.

- Decision: preserve every existing exported content identifier and introduce `InformationDialogueIDRookGuardCrys` for the repeated literal `rookguard_crys_information`.
  Rationale: relocation should not break consumers or durable IDs. The new named information ID removes a remaining literal reference and belongs beside the information definition. Adding the name is backward compatible; it does not change the wire or registry value.
  Date/Author: 2026-07-24 / Codex.

- Decision: flatten the final ten-topic Crys value directly into `informationContent` and delete `crys_skills_information.go`.
  Rationale: a canonical content source should return the complete definition. A patch function makes content ownership and topic order harder to audit and is unnecessary now that instructors and Crys are activated together in the default catalog.
  Date/Author: 2026-07-24 / Codex.

- Decision: retain existing aggregate behavior tests in `registry_test.go` and add source-composition tests in `content_sources_test.go`.
  Rationale: the existing tests describe public registry behavior well. Separate source tests can prove bundle membership, order independence, duplicate failure, and missing cross-source failure without turning registry behavior tests into file-layout tests.
  Date/Author: 2026-07-24 / Codex.

- Decision: do not change client code, protocols, persistence, runtime placement, maps, gameplay rules, database schema, or product documentation.
  Rationale: package layout has no player-facing semantic effect. Expanding into those areas would obscure whether this refactor preserved the exact installed catalog.
  Date/Author: 2026-07-24 / Codex.

## Outcomes & Retrospective

Implementation is complete with no deviation from the prescribed bundle interface and no gameplay or prose changes. `gateway_crystal_content.go` owns Quest 1, the Gateway Crystal NPC, four dialogues, one set, and one group; `information_content.go` owns Crys and the complete ten-topic information definition; `instructor_content.go` owns the existing eight lessons and four instructors. `NewDefaultRegistry` is now only the explicit three-source composition root plus `NewRegistry` construction, and the former Crys patch file is gone.

The result meets the original purpose: developers have one explicit authored home for each content family while players retain the exact catalog of 9 quests, 6 NPCs, 35 dialogues, 9 dialogue sets, 5 dialogue groups, and one ten-topic information dialogue. Source tests prove exact membership, fresh nested construction, top-level order independence, and missing/duplicate failure boundaries. The generic-file audit finds no authored RookGuard identity or prose beyond the expected `gatewayCrystalContent()` call in `registry.go`; each moved exported identity has exactly one declaration. `go vet ./...`, `go test ./...`, and the focused race suite pass, and the real server returned HTTP 200 with `{"status":"ok"}` from `/healthz` on `127.0.0.1:18080`. No gaps remain.

## Context and Orientation

Nahuin's Go server is rooted at `server`. The package `server/internal/content` owns immutable game definitions. “Immutable” here means the installed registries copy caller-owned slices and return defensive copies so callers cannot mutate canonical content. Live player/NPC positions and quest progress belong to `server/internal/world` and `server/internal/character`; this plan does not move them.

There are four definition registries inside the aggregate `content.Registry`:

`QuestRegistry` in `server/internal/content/quest.go` stores `QuestDefinition` values. `NPCRegistry` in `server/internal/content/npc.go` stores `NPCDefinition` values. `DialogueRegistry` in `server/internal/content/dialogue.go` stores dialogue pages plus quest-state sets and quest-giver groups. `InformationDialogueRegistry` in `server/internal/content/information_dialogue.go` stores information panels made of an introduction and ordered topics.

`server/internal/content/registry.go::NewRegistry` receives six slices—quests, NPCs, dialogues, dialogue sets, dialogue groups, and information dialogues—constructs the four registries, and calls `validateCrossReferences`. `NewDefaultRegistry` currently does much more: it authors Quest 1, the Gateway Crystal, Crys, four Crystal dialogue variants, the Crystal dialogue set/group, five base information topics, appends the instructor slices, patches Crys with instructor information, and finally calls `NewRegistry`.

A “content source” in this plan is a zero-argument, unexported function that returns freshly assembled definitions for one authored content family. It is not a registry and does not validate in isolation, because valid content may reference another source. A “composition root” is the one function that explicitly names all production sources, merges them, and hands the complete collections to `NewRegistry`; here that function remains `NewDefaultRegistry`.

The installed default catalog is normative:

- Quest 1, `rookguard_first_steps_beyond_stone`, plus eight instructor lesson quests produce nine quests.
- The Gateway Crystal, Crys, and four instructors produce six NPC definitions.
- The Crystal contributes four dialogues, one set, and one one-lesson group. Instructors contribute thirty-one dialogues, eight sets, and four groups. The totals are thirty-five dialogues, nine sets, and five groups.
- Crys contributes one information dialogue, `rookguard_crys_information`, with ten topics.

The ten Crys topic IDs and order must remain:

    rookguard_gateway_crystal
    people_and_services
    hunting_areas
    skills
    shops_and_equipment
    learning_skills                 parent: skills
    melee_weapons_instructor        parent: skills
    ranged_weapons_instructor       parent: skills
    support_skills_instructor       parent: skills
    effective_combat_instructor     parent: skills

The final `skills` root text is the replacement currently returned by `crysInformationWithInstructorSkills`, not the older base text currently written in `NewDefaultRegistry`. Copy that final text and all five child texts verbatim. Preserve topic order, capitalization, the intentional player-facing spelling “Essencial Skills Instructor,” the statement that Unarmed Combat's first qualifying hit grants 5 skill experience, the “Once learned” Shield wording, and the absence of Magic from the final Skills hierarchy.

The relevant identity ownership after the refactor is:

- `gateway_crystal_content.go` owns `QuestIDRookGuardFirstStepsBeyondStone`, `NPCIDRookGuardGatewayCrystal`, `QuestTargetIDRookGuardCrys`, both Quest 1 requirement IDs, `DialogueSetIDRookGuardGatewayCrystal`, and the four `DialogueIDRookGuardGateway...` constants.
- `information_content.go` owns `NPCIDRookGuardCrys` and the new `InformationDialogueIDRookGuardCrys`.
- `instructor_content.go` continues to own all instructor, instructor-quest, and instructor-dialogue-group IDs.
- Generic requirement types, dialogue variants, dialogue action types, model types, registry implementations, validation, copying, and placeholder resolution remain in their current generic files.

Moving a declaration between Go files does not change its package API. Do not rename an existing exported constant, alter a string value, or make it unexported. `server/internal/world/state_npcs.go` and many tests outside `content` must continue compiling without edits because they import the same names from package `content`.

The working tree may acquire unrelated user changes during implementation. Inspect `git status --short` before each milestone, preserve unrelated edits, and never use destructive Git recovery. Historical ExecPlans under `.agent/00-...` through `.agent/04-...` record the architecture that existed at their completion; do not rewrite them.

## Target Content-Source Contract

Define this unexported assembly value in `server/internal/content/registry.go`, near `Registry`:

    type contentDefinitions struct {
        quests              []QuestDefinition
        npcs                 []NPCDefinition
        dialogues            []DialogueDefinition
        dialogueSets         []DialogueSetDefinition
        dialogueGroups       []QuestDialogueGroupDefinition
        informationDialogues []InformationDialogueDefinition
    }

Define a pure merge helper:

    func mergeContentDefinitions(sources ...contentDefinitions) contentDefinitions

The helper returns a new top-level set of slices by appending each field from every source in argument order. It must not mutate the source slice headers, remove duplicates, sort, validate, or retain mutable global state. A shallow concatenation is sufficient: each content function returns fresh temporary definitions, and `NewRegistry` plus its subregistries retain responsibility for the established nested defensive copies.

At the end of the refactor, these source functions must exist:

    func gatewayCrystalContent() contentDefinitions
    func informationContent() contentDefinitions
    func instructorContent() contentDefinitions

Their exact catalog membership is:

    gatewayCrystalContent: quests=1, npcs=1, dialogues=4,
                           dialogueSets=1, dialogueGroups=1,
                           informationDialogues=0

    informationContent:    quests=0, npcs=1, dialogues=0,
                           dialogueSets=0, dialogueGroups=0,
                           informationDialogues=1

    instructorContent:     quests=8, npcs=4, dialogues=31,
                           dialogueSets=8, dialogueGroups=4,
                           informationDialogues=0

`NewDefaultRegistry` becomes the explicit composition root:

    func NewDefaultRegistry() (*Registry, error) {
        definitions := mergeContentDefinitions(
            gatewayCrystalContent(),
            informationContent(),
            instructorContent(),
        )
        return NewRegistry(
            definitions.quests,
            definitions.npcs,
            definitions.dialogues,
            definitions.dialogueSets,
            definitions.dialogueGroups,
            definitions.informationDialogues,
        )
    }

Keep the exported `NewRegistry` signature exactly as it is today. Do not add a public bundle or content-source registration API. Future content becomes active by returning a new bundle and explicitly adding that function to `NewDefaultRegistry`.

## Plan of Work

### Milestone 1: Establish uniform content assembly

Add `contentDefinitions` and `mergeContentDefinitions` to `server/internal/content/registry.go`. At this milestone, leave the existing Quest 1, Crystal, Crys, and information literals in `NewDefaultRegistry`, but wrap those local values in one `contentDefinitions` value. Change `server/internal/content/instructor_content.go::instructorContent` to return `contentDefinitions` instead of five parallel slices. Its authored groups and builder helpers remain unchanged; only place the accumulated quests, NPCs, dialogues, sets, and groups into the corresponding bundle fields.

Change the bottom of `NewDefaultRegistry` to merge its temporary base bundle with `instructorContent`, then call `NewRegistry` from the merged fields. Retain the existing Crys patch call in this milestone so the installed definition remains exactly the same while the assembly mechanism changes.

Add focused coverage for `mergeContentDefinitions` in a new `server/internal/content/content_sources_test.go`. Construct small sentinel bundles that populate all six fields, merge them, and assert that no field was omitted and source order was preserved in the raw merged slices. Also assert the source slice lengths/first elements remain unchanged after merging. Do not demand a deep copy from this temporary assembly helper; registry-level nested defensive copies remain covered by `TestRegistriesReturnDeterministicDeepDefensiveCopies`.

Run formatting and `go test ./internal/content`. Then run the focused consumer set. At the end of this milestone the code compiles, every existing default count/prose assertion passes, and no authored definition has moved yet. This is a safe stopping point because it separates composition risk from file-relocation risk.

### Milestone 2: Extract complete Gateway Crystal and information content

Create `server/internal/content/gateway_crystal_content.go`. Move, without renaming or changing values, the Crystal dialogue-set/four variant constants from `dialogue.go` and the Quest 1/Crystal/Quest 1 requirement constants from `quest.go`. `NPCIDRookGuardCrys` moves elsewhere, but keep `QuestTargetIDRookGuardCrys = NPCIDRookGuardCrys` with Quest 1 because it is a quest-specific alias.

Move the complete Quest 1 definition, Gateway Crystal `NPCDefinition`, four Crystal `DialogueDefinition` values, one `DialogueSetDefinition`, and one `QuestDialogueGroupDefinition` out of `NewDefaultRegistry` into `gatewayCrystalContent`. Preserve every literal and pointer/choice shape exactly. This source deliberately refers to `NPCIDRookGuardCrys` supplied by another source; do not duplicate the Crys NPC here and do not weaken cross-reference validation to make the source valid alone.

Create `server/internal/content/information_content.go`. Move `NPCIDRookGuardCrys` from `quest.go` into this file and add:

    InformationDialogueIDRookGuardCrys = "rookguard_crys_information"

Return the Crys `NPCDefinition` and one complete `InformationDialogueDefinition` from `informationContent`. Use the named information ID in both. Build the final ten-topic definition directly: copy the five root topics from the current base, use the final Skills root text from `crysInformationWithInstructorSkills`, and append the existing five child topics in their current order. Delete `server/internal/content/crys_skills_information.go`; there must be no patch or mutation step left in `NewDefaultRegistry`.

Replace the remaining authored body of `NewDefaultRegistry` with the three-source composition shown in `Target Content-Source Contract`. Remove now-unused Crystal constants from `dialogue.go`, remove Quest 1/Crystal/Crys constants from `quest.go`, and leave `npc.go` and `information_dialogue.go` generic. Do not move generic maximum sizes merely because the content sources use them; validation constants such as `maxDialogueTextBytes` remain implementation details of the generic registries.

Update direct uses of the literal `"rookguard_crys_information"` in `server/internal/content/registry_test.go` to `InformationDialogueIDRookGuardCrys`. Do not change external durable strings or protocol payloads; the constant has the exact current value.

Add source-membership assertions to `content_sources_test.go`. Assert the six exact field counts for each source, the expected primary IDs, that Gateway content contains no Crys NPC/information definition, and that information content contains no quest dialogue or instructor content. Then build the merged definitions with the production order and call `NewRegistry`; assert the canonical totals and the exact Crys topic order. These checks supplement rather than replace `TestDefaultRegistryContainsCanonicalRookGuardContent`, `TestDefaultRegistryContainsCanonicalInstructorLessonsAndGroups`, and `TestProductionCrysSkillsHierarchyIsExact`.

Call each source twice, mutate representative nested data in the first result, and prove the second call still returns canonical data. Cover a quest requirement, a dialogue action or navigation pointer, a dialogue group's `LessonSetIDs`, and an information topic. This source-freshness check is distinct from the installed registries' defensive-copy contract: source functions create fresh assembly values, while registry lookups continue to provide the externally relevant defensive copies.

Run formatting, the content tests, and the focused consumer packages. At the end of the milestone, `registry.go` contains construction and validation only; the generic model files contain no authored RookGuard IDs/prose; Crys is authored once; and all existing runtime behavior tests still pass.

### Milestone 3: Prove order independence, failure behavior, and runtime compatibility

Extend `content_sources_test.go` with composition-boundary regressions. Build one registry from the production source order and another from the reverse source order. Compare the results returned by every public `All`, `Sets`, and `Groups` accessor and require them to be deeply equal. This proves top-level registry normalization makes source order irrelevant without changing authored nested order.

Add table-driven negative cases using fresh source results:

- Merge Gateway content without the Crys NPC and require `NewRegistry` to reject Quest 1's missing talk target.
- Include the Crys NPC but omit its information definition and require construction to reject the NPC's missing information dialogue.
- Merge the same Gateway source twice and require duplicate construction to fail rather than silently deduplicate.

Check meaningful error substrings, not the entire error text, so the tests prove the failed boundary without freezing wrapper wording. Retain and run the existing broken-cross-reference and deep-defensive-copy tests; do not duplicate their full matrices. Existing tests already cover duplicate quest, NPC, dialogue, and dialogue-set IDs. Add the two missing constructor regressions for a duplicate information-dialogue ID and a duplicate dialogue-group ID, using valid source definitions so each test reaches the intended registry.

Audit generic source boundaries with `rg`. `dialogue.go`, `quest.go`, `npc.go`, `information_dialogue.go`, and `registry.go` may mention generic quests, NPCs, dialogue, information, and the names of source functions, but must contain no authored RookGuard string ID, Crystal/Crys prose, or feature-specific exported ID. Confirm that `crys_skills_information.go` no longer exists and that each moved exported name still has exactly one declaration.

Run `go vet`, the full Go suite, and the focused race suite. Start the server on an unused loopback port and request `/healthz`; because `main` builds `NewDefaultRegistry` before it listens, an HTTP 200 proves the refactored default catalog passed startup construction. Inspect the final diff for accidental prose, ID, protocol, map, client, persistence, or documentation changes.

At the end of the milestone, all automated gates pass, server startup succeeds, and the final diff is limited to the new/existing content source and framework files, content tests, deletion of `crys_skills_information.go`, and this living ExecPlan.

## Concrete Steps

Run all commands from the repository root unless a command first changes directory. Before editing:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git status --short
    rg -n "QuestIDRookGuardFirstStepsBeyondStone|NPCIDRookGuardGatewayCrystal|NPCIDRookGuardCrys|DialogueSetIDRookGuardGatewayCrystal|DialogueIDRookGuardGateway|crysInformationWithInstructorSkills" server

The first command may show unrelated user work by implementation time; preserve it. The search establishes every declaration and consumer before moving anything.

After Milestone 1:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/content/registry.go internal/content/instructor_content.go internal/content/content_sources_test.go
    go test ./internal/content
    go test ./internal/content ./internal/interaction ./internal/questflow ./internal/world ./internal/protocol ./internal/transport ./internal/combat ./internal/persistence

Expected result: every package reports `ok`; `TestDefaultRegistryContainsCanonicalRookGuardContent` still observes the unchanged default catalog.

After Milestone 2:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/content/dialogue.go internal/content/quest.go internal/content/registry.go internal/content/instructor_content.go internal/content/gateway_crystal_content.go internal/content/information_content.go internal/content/registry_test.go internal/content/content_sources_test.go
    go test ./internal/content
    go test ./internal/content ./internal/interaction ./internal/questflow ./internal/world ./internal/protocol ./internal/transport ./internal/combat ./internal/persistence

Expected result: every package reports `ok`; the default registry still has 9 quests, 6 NPCs, 35 dialogues, 9 dialogue sets, 5 dialogue groups, and one ten-topic Crys information definition.

Perform the source audit from `server`:

    rg -n "RookGuard|Crys|First Steps Beyond Stone|rookguard_" internal/content/dialogue.go internal/content/quest.go internal/content/npc.go internal/content/information_dialogue.go internal/content/registry.go
    test ! -e internal/content/crys_skills_information.go
    rg -n "QuestIDRookGuardFirstStepsBeyondStone|NPCIDRookGuardGatewayCrystal|NPCIDRookGuardCrys|DialogueSetIDRookGuardGatewayCrystal|DialogueIDRookGuardGateway|InformationDialogueIDRookGuardCrys" internal/content

The first search should print no authored match. The file-existence check should exit zero. The final search should show the moved declarations in the two new content files plus legitimate consumers/tests, with each exported name declared once.

Run the final automated gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go vet ./...
    go test ./...
    go test -race ./internal/content ./internal/interaction ./internal/questflow ./internal/world ./internal/protocol ./internal/transport

Expected result: `go vet` exits silently with status zero and every test package reports `ok`.

In a restricted workspace where the user-level Go cache cannot be read, prefix these commands with `GOCACHE=/tmp/nahuin-go-cache`. The implementation run required that writable cache path; it does not create a repository artifact.

For the startup smoke, use two terminals. In the first:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    ADDR=127.0.0.1:18080 go run ./cmd/game-server

The log may state that Supabase loading/saving is disabled when environment variables are absent. It must reach:

    server listening on 127.0.0.1:18080

If that port is occupied, choose another unused loopback port for both commands and record the substitution in this plan. In the second terminal:

    curl -s -i http://127.0.0.1:18080/healthz

Expect HTTP 200 and:

    {"status":"ok"}

Stop the server with Ctrl-C. Finish from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git diff --check
    git status --short
    git diff --stat
    git diff -- server/internal/content .agent/05-content-source-composition-refactor.md

`git diff --check` must print nothing. Review the complete content diff and confirm that every moved literal is byte-for-byte equivalent to its prior installed value.

## Validation and Acceptance

Acceptance is behavior preservation plus a demonstrably cleaner source boundary.

`server/internal/content/content_sources_test.go` must prove that all six bundle fields merge, the three production sources have the exact prescribed membership and return fresh nested data, reversed source order produces the same public registries, duplicate sources are rejected, Quest 1 cannot construct without Crys, and Crys cannot construct without its information definition. Together with the retained constructor tests, duplicate quest, NPC, dialogue, dialogue-set, dialogue-group, and information-dialogue IDs must all be rejected.

The existing `server/internal/content/registry_test.go` must continue proving:

- exactly 9 quests, including canonical Quest 1 and all 8 instructor lessons;
- exactly 6 NPC definitions with unchanged names, body radii, interaction distances, visuals, interaction types, and content IDs;
- exactly 35 dialogue definitions, 9 dialogue sets, and 5 dialogue groups;
- unchanged Crystal offer, active, ready-to-turn-in, and completed content/actions;
- unchanged instructor group membership, lesson order, grants, rewards, and navigation;
- exactly 10 Crys topics in the established root/child order and with canonical Skills rules;
- deterministic, deep defensive copies from every registry;
- existing malformed definitions, duplicates, and cross-reference failures remain rejected.

The focused interaction, questflow, world, protocol, and transport suites must pass without production changes outside `server/internal/content`. This demonstrates that package-level exported identifiers, dialogue resolution, quest action facts, NPC snapshots/placements, and WebSocket behavior remain compatible.

The generic-file source audit must find no authored RookGuard IDs or prose in `dialogue.go`, `quest.go`, `npc.go`, `information_dialogue.go`, or `registry.go`. Calls such as `gatewayCrystalContent()`, `informationContent()`, and `instructorContent()` are expected in `registry.go`; authored values are not.

Starting `cmd/game-server` and receiving HTTP 200 from `/healthz` proves that production content composition and all construction-time cross-reference validation complete before the server accepts requests. No client walkthrough is required because the protocol, world placement, and player-visible content are unchanged and are already covered by the focused server suites.

The final diff must contain no client, map, protocol, persistence, database, item, monster, skill, or product-document change. Do not change prose, IDs, counts, rewards, interactions, or runtime placement under the guise of cleanup.

## Idempotence and Recovery

All changes are ordinary Go source moves and can be repeated safely. Work one milestone at a time and run the focused content tests after each. Do not delete an old declaration until its replacement is present in the same package; if compilation reports a duplicate, use `rg` to locate both declarations and remove only the obsolete one. If compilation reports an undefined name, restore the existing exported spelling/value in its prescribed content file rather than updating consumers.

Build the complete information definition before deleting `crys_skills_information.go`. If the Crys hierarchy test fails, compare the final ten-topic list against the order in `Context and Orientation` and the old patch function from the pre-edit diff. Do not reintroduce a mutation step as a shortcut.

If aggregate construction fails after extraction, call each content source in a focused test, inspect its six lengths/IDs, and then inspect the wrapped error from `NewRegistry`. Do not make a source independently self-contained by duplicating Crys into Gateway content or weakening `validateCrossReferences`; cross-source validation is the intended design.

The merge helper must not deduplicate. If a duplicate-source test unexpectedly succeeds, fix composition or registry construction rather than adding “last one wins” behavior.

No migration or generated artifact is involved. Stop the smoke server with Ctrl-C. Preserve unrelated working-tree changes and never use `git reset --hard`, broad checkout, or wholesale file replacement to recover. Revert a faulty step by editing only the content files changed in that milestone, then rerun its focused commands.

## Artifacts and Notes

The research baseline on 2026-07-24 was:

    $ cd server
    $ go test ./internal/content ./internal/interaction ./internal/questflow ./internal/world ./internal/protocol ./internal/transport
    ok  nahuin/server/internal/content
    ok  nahuin/server/internal/interaction
    ok  nahuin/server/internal/questflow
    ok  nahuin/server/internal/world

The completion evidence on 2026-07-24 was:

    $ GOCACHE=/tmp/nahuin-go-cache go vet ./...
    # no output; exit status 0

    $ GOCACHE=/tmp/nahuin-go-cache go test ./...
    ?   nahuin/server/cmd/game-server [no test files]
    ok  nahuin/server/internal/character
    ok  nahuin/server/internal/combat
    ok  nahuin/server/internal/content
    ok  nahuin/server/internal/interaction
    ok  nahuin/server/internal/magic
    ok  nahuin/server/internal/persistence
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/questflow
    ok  nahuin/server/internal/transport
    ok  nahuin/server/internal/world

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/content ./internal/interaction ./internal/questflow ./internal/world ./internal/protocol ./internal/transport
    ok  nahuin/server/internal/content
    ok  nahuin/server/internal/interaction
    ok  nahuin/server/internal/questflow
    ok  nahuin/server/internal/world
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/transport

    $ ADDR=127.0.0.1:18080 GOCACHE=/tmp/nahuin-go-cache go run ./cmd/game-server
    server listening on 127.0.0.1:18080

    $ curl -s -i http://127.0.0.1:18080/healthz
    HTTP/1.1 200 OK
    Content-Type: application/json

    {"status":"ok"}
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/transport

    $ go test ./...
    ?   nahuin/server/cmd/game-server [no test files]
    ok  nahuin/server/internal/character
    ok  nahuin/server/internal/combat
    ok  nahuin/server/internal/content
    ok  nahuin/server/internal/interaction
    ok  nahuin/server/internal/magic
    ok  nahuin/server/internal/persistence
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/questflow
    ok  nahuin/server/internal/transport
    ok  nahuin/server/internal/world

The desired dependency direction is:

    gatewayCrystalContent ─┐
    informationContent ────┼─> mergeContentDefinitions ─> NewRegistry ─> validated Registry
    instructorContent ─────┘

Gateway content may name `NPCIDRookGuardCrys`; information content supplies that NPC. Neither source constructs a registry by itself. Only the complete merged catalog is production content.

## Interfaces and Dependencies

Use only the Go standard library and existing package `nahuin/server/internal/content`. Add no external dependency, code generator, embedded data format, reflection, or registration framework.

The following exported interfaces remain stable:

    func NewRegistry(
        questDefinitions []QuestDefinition,
        npcDefinitions []NPCDefinition,
        dialogueDefinitions []DialogueDefinition,
        dialogueSetDefinitions []DialogueSetDefinition,
        dialogueGroupDefinitions []QuestDialogueGroupDefinition,
        informationDialogueDefinitions []InformationDialogueDefinition,
    ) (*Registry, error)

    func NewDefaultRegistry() (*Registry, error)

    func (registry *Registry) Quests() *QuestRegistry
    func (registry *Registry) NPCs() *NPCRegistry
    func (registry *Registry) Dialogues() *DialogueRegistry
    func (registry *Registry) InformationDialogues() *InformationDialogueRegistry

All existing exported IDs retain the same names and values. `InformationDialogueIDRookGuardCrys` is the only new exported content ID and equals the existing durable string `rookguard_crys_information`.

The new assembly interfaces are unexported:

    type contentDefinitions struct {
        quests              []QuestDefinition
        npcs                 []NPCDefinition
        dialogues            []DialogueDefinition
        dialogueSets         []DialogueSetDefinition
        dialogueGroups       []QuestDialogueGroupDefinition
        informationDialogues []InformationDialogueDefinition
    }

    func mergeContentDefinitions(...contentDefinitions) contentDefinitions
    func gatewayCrystalContent() contentDefinitions
    func informationContent() contentDefinitions
    func instructorContent() contentDefinitions

Do not add methods to `Registry` for source registration. Do not expose `contentDefinitions`. The aggregate remains immutable after successful construction and continues to be owned by `transport.Server`, which lends it read-only to gameplay.

Plan revision note (2026-07-24 03:10Z): Created the initial research-only ExecPlan for extracting Gateway Crystal, Crys/information, and instructor definitions into uniform explicit sources backed by one internal content bundle. The plan preserves all existing gameplay and exported identities, retains aggregate validation, rejects hidden dynamic registration, and requires exact catalog/source-boundary regressions. No application code, tests, product documentation, maps, protocols, or database files were changed.

Plan revision note (2026-07-24 03:32Z): Completed Milestone 1. Added the six-field `contentDefinitions` bundle and ordered merge helper, adapted instructor assembly to return the bundle, retained all authored content in place, and added merge/source-preservation coverage. The focused suite passed after rerunning transport tests with the loopback permission required by `httptest`.

Plan revision note (2026-07-24 03:35Z): Completed Milestone 2. Moved the unchanged Gateway Crystal identities and authored catalog into `gateway_crystal_content.go`, moved Crys and the complete canonical information hierarchy into `information_content.go`, removed `crys_skills_information.go`, named the durable Crys information ID, and reduced the default registry to three explicit sources. Exact source counts, catalog totals, topic order, and fresh nested construction now have focused coverage; all prescribed consumer packages pass.

Plan revision note (2026-07-24 03:38Z): Completed Milestone 3 and the full ExecPlan. Added source-order equivalence and missing/duplicate construction regressions, including the previously uncovered duplicate information-dialogue and dialogue-group cases. The generic-file and single-declaration audits, `go vet`, full suite, focused race suite, diff checks, and real-server `/healthz` smoke all passed. The implementation required a writable temporary Go cache and loopback permission in the restricted workspace; neither affected repository content or product behavior.
