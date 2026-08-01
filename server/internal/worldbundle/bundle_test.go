package worldbundle

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"nahuin/server/internal/world"
)

func TestLoadInstalledWorldBundle(t *testing.T) {
	path := installedBundlePath(t)
	artifactJSON, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if bundle.SchemaVersion != 2 ||
		bundle.Revision != "world-bb8e724a8ed1" ||
		bundle.Checksum != "sha256:bb8e724a8ed1ad302a44d48c7d3eea5c8fc544bed79dc72ba97138adfbdc854f" ||
		bundle.MapCount() != 3 {
		t.Fatalf(
			"unexpected installed bundle identity: schema=%d revision=%q checksum=%q maps=%d",
			bundle.SchemaVersion,
			bundle.Revision,
			bundle.Checksum,
			bundle.MapCount(),
		)
	}
	if len(bundle.sourceArtifactJSON) != len(artifactJSON) ||
		!bytes.Equal(bundle.sourceArtifactJSON, artifactJSON) {
		t.Fatal("loaded source artifact bytes changed")
	}
	if len(bundle.source.Registry.NPCs) != 10 ||
		len(bundle.source.Registry.Items) != 15 ||
		len(bundle.source.Registry.Monsters) != 5 ||
		len(bundle.source.NPCPlacements.Placements) != 10 ||
		len(bundle.source.MonsterLairs.Lairs) != 7 {
		t.Fatal("complete dormant content was not retained")
	}
	registry := bundle.ContentRegistry()
	if registry == nil ||
		len(registry.Items().All()) != 15 ||
		len(registry.Monsters().All()) != 5 ||
		len(registry.MonsterLoot().All()) != 5 ||
		len(registry.Quests().All()) != 11 ||
		len(registry.NPCs().All()) != 10 ||
		len(registry.Dialogues().All()) != 44 ||
		len(registry.Dialogues().Sets()) != 11 ||
		len(registry.Dialogues().Groups()) != 7 ||
		len(registry.InformationDialogues().All()) != 1 ||
		len(registry.ActionDialogues().All()) != 1 ||
		len(registry.Merchants().All()) != 1 {
		t.Fatal("installed registry was not fully constructed")
	}
	slime, ok := registry.Monsters().Get("slime")
	if !ok ||
		slime.Stats.MaxHP != 70 ||
		slime.Stats.AttackPower != 15 ||
		slime.Stats.Defense != 10 ||
		slime.Stats.AttackInterval != 3.1 ||
		slime.Stats.AggroRange != 5 ||
		slime.Stats.ChaseRange != 7 {
		t.Fatalf("unexpected authored slime: %+v", slime)
	}
	wolf, ok := registry.Monsters().Get("wolf")
	if !ok ||
		wolf.Stats.MaxHP != 100 ||
		wolf.Stats.AttackPower != 20 ||
		wolf.Stats.Defense != 12 ||
		wolf.Stats.AttackInterval != 2.5 ||
		wolf.Stats.AggroRange != 6 ||
		wolf.Stats.ChaseRange != 7 {
		t.Fatalf("unexpected authored wolf: %+v", wolf)
	}
	for _, monsterID := range []string{"orc", "rat", "troll"} {
		if _, ok := registry.Monsters().Get(monsterID); !ok {
			t.Fatalf("installed registry is missing dormant monster %q", monsterID)
		}
	}
	for _, itemID := range []string{
		"dripping_vines",
		"support_training_sword",
	} {
		if _, ok := registry.Items().Get(itemID); !ok {
			t.Fatalf("installed registry is missing authored item %q", itemID)
		}
	}
	lairs := bundle.MonsterLairDefinitions()
	locationCount := 0
	populationCount := 0
	spawnCount := 0
	monsterCounts := map[string]int{}
	for _, lair := range lairs {
		locationCount += len(lair.Locations)
		for _, location := range lair.Locations {
			populationCount += len(location.Populations)
			for _, population := range location.Populations {
				spawnCount += len(population.SpawnPoints)
				monsterCounts[population.MonsterID] += len(population.SpawnPoints)
			}
		}
	}
	if len(lairs) != 7 || locationCount != 30 || populationCount != 52 || spawnCount != 151 {
		t.Fatalf(
			"unexpected installed lair totals: lairs=%d locations=%d populations=%d spawns=%d",
			len(lairs), locationCount, populationCount, spawnCount,
		)
	}
	wantMonsterCounts := map[string]int{"slime": 36, "wolf": 59, "rat": 21, "orc": 10, "troll": 25}
	if !reflect.DeepEqual(monsterCounts, wantMonsterCounts) {
		t.Fatalf("installed monster totals=%v want=%v", monsterCounts, wantMonsterCounts)
	}
	if lairs[0].LairID != "orc_cave" ||
		lairs[0].Locations[0].LocationID != "location_1" ||
		lairs[0].Locations[0].Populations[0].PopulationID != "population_1" ||
		lairs[0].Locations[0].Populations[0].SpawnPoints[0].SpawnPointID != "spawn_1" {
		t.Fatalf("authored lair child order changed: %+v", lairs[0])
	}
	foundPreservedID := false
	for _, lair := range lairs {
		if lair.LairID == "wolfslimes_noth_village" {
			foundPreservedID = true
		}
	}
	if !foundPreservedID {
		t.Fatal("installed lairs do not preserve wolfslimes_noth_village")
	}
	lairs[0].Locations[0].Populations[0].SpawnPoints[0].SpawnPointID = "mutated"
	if bundle.MonsterLairDefinitions()[0].Locations[0].Populations[0].SpawnPoints[0].SpawnPointID == "mutated" {
		t.Fatal("MonsterLairDefinitions exposed nested mutable state")
	}
	quest, ok := registry.Quests().Get("rookguard_first_steps_beyond_stone")
	if !ok ||
		len(quest.Requirements) != 2 ||
		quest.Requirements[0].RequirementID != "speak_with_crys" ||
		quest.Requirements[1].RequirementID != "return_to_gateway_crystal" {
		t.Fatalf("authored quest child order changed: %+v", quest)
	}
	quest.Requirements[0].RequirementID = "mutated"
	again, _ := registry.Quests().Get(quest.QuestID)
	if again.Requirements[0].RequirementID == "mutated" {
		t.Fatal("ContentRegistry lookup leaked nested mutable state")
	}
	if bundle.ProjectionChecksum() !=
		"sha256:c548a1062383c562f8f4111b517c8fbc729b811b09e0b19305b4635de60c01a9" {
		t.Fatalf("projection checksum = %q", bundle.ProjectionChecksum())
	}
	if len(bundle.PublicProjectionJSON()) != 1_125_226 {
		t.Fatalf(
			"projection bytes = %d, want 1125226",
			len(bundle.PublicProjectionJSON()),
		)
	}

	maps := bundle.GameplayMaps()
	stageTwo := maps[world.ZoneRookGuard2]
	if stageTwo == nil ||
		stageTwo.Width != 180 ||
		stageTwo.Height != 120 ||
		len(stageTwo.Tiles) != 21_600 {
		t.Fatalf("unexpected installed Stage 2 map: %+v", stageTwo)
	}
	if !stageTwo.IsWalkablePosition(
		world.RookGuardStageTwoStartPosition,
		0.35,
	) {
		t.Fatal("installed Stage 2 start is not walkable")
	}

	delete(maps, world.ZoneRookGuard2)
	if bundle.MapCount() != 3 {
		t.Fatal("returned gameplay map registry aliases bundle membership")
	}
	projection := bundle.PublicProjectionJSON()
	projection[0] = 'x'
	if bundle.PublicProjectionJSON()[0] == 'x' {
		t.Fatal("returned projection bytes alias caller data")
	}
}

func TestParseRejectsSemanticRegistryErrorsAfterIdentityVerification(
	t *testing.T,
) {
	tests := []struct {
		name   string
		mutate func(*bundleDTO)
		want   string
	}{
		{
			name: "conditional item payload",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.Items[0].Consumable =
					&consumableDefinitionDTO{
						HealthRestoreAmount: "1",
					}
			},
			want: "requires only an equipment definition",
		},
		{
			name: "unsupported NPC visual identifier",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.NPCs[0].VisualID = "BadVisual"
			},
			want: "invalid identifier format",
		},
		{
			name: "monster chase range",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.Monsters[3].ChaseRange = "1"
			},
			want: "chase range is smaller than aggro range",
		},
		{
			name: "missing monster loot table",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.MonsterLootTables =
					bundle.Registry.MonsterLootTables[1:]
			},
			want: "has no loot table",
		},
		{
			name: "loot quantity storage overflow",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.MonsterLootTables[3].
					Entries[0].MaxQuantity = "2147483648"
			},
			want: "invalid maximum quantity",
		},
		{
			name: "missing quest giver",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.Quests[0].QuestGiverID = "missing_npc"
			},
			want: "references missing giver",
		},
		{
			name: "attack interval duration overflow",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.Monsters[3].AttackInterval =
					"10000000000000000"
			},
			want: "attack interval overflows milliseconds",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := installedBundleDTO(t)
			test.mutate(&candidate)
			if _, err := Parse(validArtifact(t, candidate)); err == nil ||
				!strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestParseRejectsSemanticMonsterLairErrorsAfterIdentityVerification(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*bundleDTO)
		want   string
	}{
		{
			name: "missing map",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].ZoneID = "missing_zone"
			},
			want: "references missing zone map",
		},
		{
			name: "malformed lair ID",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].LairID = "bad/id"
			},
			want: "malformed identifier",
		},
		{
			name: "empty locations",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations = []monsterRespawnLocationDTO{}
			},
			want: "at least one respawn location",
		},
		{
			name: "duplicate location ID",
			mutate: func(bundle *bundleDTO) {
				duplicate := bundle.MonsterLairs.Lairs[0].Locations[0]
				bundle.MonsterLairs.Lairs[0].Locations = append(bundle.MonsterLairs.Lairs[0].Locations, duplicate)
			},
			want: "duplicate location ID",
		},
		{
			name: "malformed location ID",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].LocationID = "bad/location"
			},
			want: "invalid identifier",
		},
		{
			name: "empty populations",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations = []monsterPopulationDTO{}
			},
			want: "at least one population",
		},
		{
			name: "duplicate population ID",
			mutate: func(bundle *bundleDTO) {
				duplicate := bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0]
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations = append(
					bundle.MonsterLairs.Lairs[0].Locations[0].Populations,
					duplicate,
				)
			},
			want: "duplicate population ID",
		},
		{
			name: "malformed population ID",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].PopulationID = "bad/population"
			},
			want: "invalid identifier",
		},
		{
			name: "duplicate monster in location",
			mutate: func(bundle *bundleDTO) {
				populations := bundle.MonsterLairs.Lairs[0].Locations[0].Populations
				populations[1].MonsterID = populations[0].MonsterID
			},
			want: "repeats monster",
		},
		{
			name: "missing monster",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].MonsterID = "missing_monster"
			},
			want: "references missing monster",
		},
		{
			name: "empty spawn points",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].SpawnPoints = []monsterSpawnPointDTO{}
			},
			want: "at least one spawn point",
		},
		{
			name: "duplicate spawn point ID",
			mutate: func(bundle *bundleDTO) {
				spawns := bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].SpawnPoints
				spawns[1].SpawnPointID = spawns[0].SpawnPointID
			},
			want: "duplicate spawn point ID",
		},
		{
			name: "malformed spawn point ID",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].SpawnPoints[0].SpawnPointID = "bad/spawn"
			},
			want: "invalid identifier",
		},
		{
			name: "unsafe coordinate",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Position.X = json.Number("9007199254740992")
			},
			want: "safe integer",
		},
		{
			name: "out of bounds spawn",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].SpawnPoints[0].Position.X = json.Number("999")
			},
			want: "outside zone map",
		},
		{
			name: "blocked spawn",
			mutate: func(bundle *bundleDTO) {
				spawn := &bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].SpawnPoints[0]
				spawn.Position = positionDTO{X: json.Number("0"), Y: json.Number("0")}
			},
			want: "is not walkable",
		},
		{
			name: "nonpositive delay",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].RespawnDelayMS = json.Number("0")
			},
			want: "must be positive",
		},
		{
			name: "duration overflow",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].RespawnDelayMS = json.Number("9007199254740991")
			},
			want: "overflows time.Duration",
		},
		{
			name: "spawn overlap",
			mutate: func(bundle *bundleDTO) {
				spawns := bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].SpawnPoints
				spawns[1].Position = spawns[0].Position
			},
			want: "overlaps monster spawn",
		},
		{
			name: "authored NPC overlap",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs[0].Locations[0].Populations[0].SpawnPoints[0].Position =
					bundle.NPCPlacements.Placements[0].Position
			},
			want: "overlaps authored NPC placement",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := installedBundleDTO(t)
			test.mutate(&candidate)
			if _, err := Parse(validArtifact(t, candidate)); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestParseAcceptsAnEmptyGlobalMonsterLairCollection(t *testing.T) {
	candidate := installedBundleDTO(t)
	candidate.MonsterLairs.Lairs = []monsterLairDTO{}
	bundle, err := Parse(validArtifact(t, candidate))
	if err != nil {
		t.Fatal(err)
	}
	if definitions := bundle.MonsterLairDefinitions(); len(definitions) != 0 {
		t.Fatalf("empty lair collection produced definitions: %+v", definitions)
	}
}

func TestInstalledProjectionContainsOnlyPublicMapFields(t *testing.T) {
	bundle, err := LoadFile(installedBundlePath(t))
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(bundle.PublicProjectionJSON(), &root); err != nil {
		t.Fatal(err)
	}
	if len(root) != 4 {
		t.Fatalf("projection root fields = %v", keys(root))
	}
	for _, field := range []string{
		"schemaVersion",
		"worldRevision",
		"checksum",
		"maps",
	} {
		if _, ok := root[field]; !ok {
			t.Fatalf("projection missing %q: %v", field, keys(root))
		}
	}
	for _, private := range []string{
		"revision",
		"registry",
		"npcPlacements",
		"monsterLairs",
	} {
		if _, ok := root[private]; ok {
			t.Fatalf("projection exposes private field %q", private)
		}
	}
}

func TestParseAcceptsCanonicalV2AndExplicitNullables(t *testing.T) {
	fixture := fixtureBundle()
	fixture.Registry.Dialogues = []dialogueDefinitionDTO{{
		ID:          "dialogue",
		SpeakerName: "Speaker",
		Pages: []dialoguePageDTO{{
			Text:       "Hello",
			AllowBack:  nil,
			TaskStatus: nil,
			Choices:    []dialogueChoiceDTO{},
		}},
	}}
	fixture.Registry.Items = []itemDefinitionDTO{{
		ItemID:      "ingredient",
		Name:        "Ingredient",
		Description: "No optional subtype.",
		ItemKind:    "ingredient",
	}}

	bundle, err := Parse(validArtifact(t, fixture))
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Revision == "" || bundle.ProjectionChecksum() == "" {
		t.Fatalf("valid bundle lacks identities: %+v", bundle)
	}
}

func TestParseRejectsMalformedV2WireData(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(bundleDTO) []byte
		want   string
	}{
		{
			name: "malformed JSON",
			mutate: func(bundleDTO) []byte {
				return []byte("{")
			},
			want: "decode schema",
		},
		{
			name: "trailing JSON",
			mutate: func(bundle bundleDTO) []byte {
				return append(validArtifact(t, bundle), []byte("{}")...)
			},
			want: "more than one JSON value",
		},
		{
			name: "legacy v1 artifact",
			mutate: func(bundle bundleDTO) []byte {
				return []byte(`{"schemaVersion":1,"revision":"world-000000000000","checksum":"sha256:0000000000000000000000000000000000000000000000000000000000000000","maps":[]}`)
			},
			want: "missing required field",
		},
		{
			name: "unknown root field",
			mutate: func(bundle bundleDTO) []byte {
				return replaceOnce(
					validArtifact(t, bundle),
					`"schemaVersion":2`,
					`"schemaVersion":2,"createdAt":"never"`,
				)
			},
			want: `unknown field "createdAt"`,
		},
		{
			name: "missing dormant root field",
			mutate: func(bundle bundleDTO) []byte {
				return replaceOnce(
					validArtifact(t, bundle),
					`,"npcPlacements":{"schemaVersion":1,"placements":[]}`,
					"",
				)
			},
			want: `missing required field "npcPlacements"`,
		},
		{
			name: "wrong schema primitive",
			mutate: func(bundle bundleDTO) []byte {
				return replaceOnce(
					validArtifact(t, bundle),
					`"schemaVersion":2`,
					`"schemaVersion":"2"`,
				)
			},
			want: "cannot unmarshal string",
		},
		{
			name: "null registry",
			mutate: func(bundle bundleDTO) []byte {
				artifact := validArtifact(t, bundle)
				registryJSON, err := json.Marshal(bundle.Registry)
				if err != nil {
					t.Fatal(err)
				}
				return replaceOnce(
					artifact,
					`"registry":`+string(registryJSON),
					`"registry":null`,
				)
			},
			want: `field "registry" must not be null`,
		},
		{
			name: "null required collection",
			mutate: func(bundle bundleDTO) []byte {
				return replaceOnce(
					validArtifact(t, bundle),
					`"npcs":[]`,
					`"npcs":null`,
				)
			},
			want: `field "npcs" must not be null`,
		},
		{
			name: "unknown dormant nested field",
			mutate: func(bundle bundleDTO) []byte {
				return replaceOnce(
					validArtifact(t, bundle),
					`"placements":[]`,
					`"placements":[],"draft":true`,
				)
			},
			want: `unknown field "draft"`,
		},
		{
			name: "unsupported bundle schema",
			mutate: func(bundle bundleDTO) []byte {
				bundle.SchemaVersion = 3
				return rawArtifact(t, bundle)
			},
			want: "unsupported schemaVersion",
		},
		{
			name: "unsupported registry schema",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Registry.SchemaVersion = 2
				return validArtifact(t, bundle)
			},
			want: "unsupported registry schemaVersion",
		},
		{
			name: "malformed revision",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Revision = "latest"
				return rawArtifact(t, bundle)
			},
			want: "malformed revision",
		},
		{
			name: "malformed checksum",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Checksum = "sha256:nope"
				return rawArtifact(t, bundle)
			},
			want: "malformed checksum",
		},
		{
			name: "unsafe dormant integer",
			mutate: func(bundle bundleDTO) []byte {
				bundle.NPCPlacements.Placements = []npcPlacementDTO{{
					PlacementID: "placement",
					NPCID:       "npc",
					ZoneID:      "zone_1",
					Position: positionDTO{
						X: "9007199254740992",
						Y: "0",
					},
				}}
				return validArtifact(t, bundle)
			},
			want: "must be a safe integer",
		},
		{
			name: "null optional subtype when present",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Registry.Items = []itemDefinitionDTO{{
					ItemID:      "item",
					Name:        "Item",
					Description: "Description",
					ItemKind:    "ingredient",
				}}
				artifact := validArtifact(t, bundle)
				return replaceOnce(
					artifact,
					`"itemKind":"ingredient"`,
					`"itemKind":"ingredient","equipment":null`,
				)
			},
			want: `field "equipment" must not be null`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(test.mutate(fixtureBundle()))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Parse() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestParseRejectsNoncanonicalTopLevelCollections(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*bundleDTO)
		want   string
	}{
		{
			name: "registry",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.NPCs = []npcDefinitionDTO{
					fixtureNPC("z_npc"),
					fixtureNPC("a_npc"),
				}
			},
			want: `registry "npcs" are not in canonical`,
		},
		{
			name: "placements",
			mutate: func(bundle *bundleDTO) {
				bundle.NPCPlacements.Placements = []npcPlacementDTO{
					fixturePlacement("z_placement"),
					fixturePlacement("a_placement"),
				}
			},
			want: "NPC placements are not in canonical",
		},
		{
			name: "lairs",
			mutate: func(bundle *bundleDTO) {
				bundle.MonsterLairs.Lairs = []monsterLairDTO{
					fixtureLair("z_lair"),
					fixtureLair("a_lair"),
				}
			},
			want: "monster lairs are not in canonical",
		},
		{
			name: "duplicate identifiers",
			mutate: func(bundle *bundleDTO) {
				bundle.Registry.NPCs = []npcDefinitionDTO{
					fixtureNPC("npc"),
					fixtureNPC("npc"),
				}
			},
			want: `registry "npcs" are not in canonical`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := fixtureBundle()
			test.mutate(&fixture)
			_, err := Parse(validArtifact(t, fixture))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Parse() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestParseRejectsMalformedMaps(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*bundleDTO)
		want   string
	}{
		{
			name: "missing map",
			mutate: func(bundle *bundleDTO) {
				bundle.Maps = bundle.Maps[:2]
			},
			want: "exactly 3 maps",
		},
		{
			name: "noncanonical map order",
			mutate: func(bundle *bundleDTO) {
				bundle.Maps[0], bundle.Maps[1] =
					bundle.Maps[1], bundle.Maps[0]
			},
			want: "must be canonical zone",
		},
		{
			name: "noncanonical tile order",
			mutate: func(bundle *bundleDTO) {
				bundle.Maps[0].Tiles = []mapTileDTO{
					{X: "1", Y: "0", TileID: "grass", Walkable: true},
					{X: "0", Y: "0", TileID: "grass", Walkable: true},
				}
			},
			want: "not in canonical y/x order",
		},
		{
			name: "duplicate tile",
			mutate: func(bundle *bundleDTO) {
				bundle.Maps[0].Tiles = append(
					bundle.Maps[0].Tiles,
					bundle.Maps[0].Tiles[0],
				)
			},
			want: "duplicate tile coordinate",
		},
		{
			name: "out of bounds tile",
			mutate: func(bundle *bundleDTO) {
				bundle.Maps[0].Tiles[0].X = bundle.Maps[0].Width
			},
			want: "is outside",
		},
		{
			name: "unsafe dimension",
			mutate: func(bundle *bundleDTO) {
				bundle.Maps[0].Width = "140737488355328"
			},
			want: "invalid width",
		},
		{
			name: "nonzero origin",
			mutate: func(bundle *bundleDTO) {
				bundle.Maps[0].OriginY = "1"
			},
			want: "unsupported origin",
		},
		{
			name: "unsupported terrain",
			mutate: func(bundle *bundleDTO) {
				bundle.Maps[0].Tiles[0].TileID = "lava"
			},
			want: "unsupported terrain",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := fixtureBundle()
			test.mutate(&fixture)
			_, err := Parse(validArtifact(t, fixture))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Parse() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestParseRejectsChecksumAndRevisionMismatch(t *testing.T) {
	checksumMismatch := fixtureBundle()
	checksumMismatch.Registry.NPCs = []npcDefinitionDTO{
		fixtureNPC("changed"),
	}
	if _, err := Parse(rawArtifact(t, checksumMismatch)); err == nil ||
		!strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("checksum mismatch error = %v", err)
	}

	revisionMismatch := fixtureBundle()
	revisionMismatch.Revision = "world-000000000000"
	if _, err := Parse(rawArtifact(t, revisionMismatch)); err == nil ||
		!strings.Contains(err.Error(), "revision mismatch") {
		t.Fatalf("revision mismatch error = %v", err)
	}
}

func TestFullIdentityIncludesEveryDormantSection(t *testing.T) {
	baseline := fixtureBundle()
	baselineArtifact := validArtifact(t, baseline)
	var baselineDecoded bundleDTO
	if err := json.Unmarshal(baselineArtifact, &baselineDecoded); err != nil {
		t.Fatal(err)
	}

	mutations := []func(*bundleDTO){
		func(bundle *bundleDTO) {
			bundle.Registry.NPCs = []npcDefinitionDTO{fixtureNPC("npc")}
		},
		func(bundle *bundleDTO) {
			bundle.NPCPlacements.Placements =
				[]npcPlacementDTO{fixturePlacement("placement")}
		},
		func(bundle *bundleDTO) {
			bundle.MonsterLairs.Lairs =
				[]monsterLairDTO{fixtureLair("lair")}
		},
	}
	for index, mutate := range mutations {
		candidate := fixtureBundle()
		mutate(&candidate)
		artifact := validArtifact(t, candidate)
		var decoded bundleDTO
		if err := json.Unmarshal(artifact, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.Revision == baselineDecoded.Revision ||
			decoded.Checksum == baselineDecoded.Checksum {
			t.Fatalf("dormant mutation %d did not change full identity", index)
		}
	}
}

func TestConfiguredPathUsesTrimmedOverride(t *testing.T) {
	t.Setenv(PathEnvName, "")
	if got := ConfiguredPath(); got != DefaultPath {
		t.Fatalf("default path = %q", got)
	}
	t.Setenv(PathEnvName, "  /tmp/world.json  ")
	if got := ConfiguredPath(); got != "/tmp/world.json" {
		t.Fatalf("override path = %q", got)
	}
}

func installedBundlePath(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate bundle test")
	}
	return filepath.Join(
		filepath.Dir(filename),
		"..",
		"..",
		"data",
		"world",
		"nahuin-world.json",
	)
}

func installedBundleDTO(t *testing.T) bundleDTO {
	t.Helper()
	artifact, err := os.ReadFile(installedBundlePath(t))
	if err != nil {
		t.Fatal(err)
	}
	var bundle bundleDTO
	if err := json.Unmarshal(artifact, &bundle); err != nil {
		t.Fatal(err)
	}
	return bundle
}

func fixtureBundle() bundleDTO {
	bundle := bundleDTO{
		SchemaVersion: SchemaVersion,
		Maps: []gameplayMapDTO{
			fixtureMap(world.ZoneRookGuard1),
			fixtureMap(world.ZoneRookGuard2),
			fixtureMap("zone_1"),
		},
		Registry: contentRegistryDTO{
			SchemaVersion:        1,
			NPCs:                 []npcDefinitionDTO{},
			Items:                []itemDefinitionDTO{},
			Monsters:             []monsterDefinitionDTO{},
			MonsterLootTables:    []monsterLootTableDTO{},
			Quests:               []questDefinitionDTO{},
			Dialogues:            []dialogueDefinitionDTO{},
			DialogueSets:         []dialogueSetDTO{},
			QuestDialogueGroups:  []questDialogueGroupDTO{},
			InformationDialogues: []informationDialogueDTO{},
			ActionDialogues:      []actionDialogueDTO{},
			Merchants:            []merchantDTO{},
		},
		NPCPlacements: npcPlacementSnapshotDTO{
			SchemaVersion: 1,
			Placements:    []npcPlacementDTO{},
		},
		MonsterLairs: monsterLairSnapshotDTO{
			SchemaVersion: 1,
			Lairs:         []monsterLairDTO{},
		},
	}
	return withIdentity(tNoop{}, bundle)
}

func fixtureMap(zoneID string) gameplayMapDTO {
	return gameplayMapDTO{
		ZoneID:  zoneID,
		Width:   "2",
		Height:  "2",
		OriginX: "0",
		OriginY: "0",
		Tiles: []mapTileDTO{{
			X:        "0",
			Y:        "0",
			TileID:   "grass",
			Walkable: true,
		}},
	}
}

func fixtureNPC(id string) npcDefinitionDTO {
	return npcDefinitionDTO{
		NPCID:                id,
		Name:                 "NPC",
		BodyRadius:           "0.35",
		InteractionDistance:  "1",
		VisualID:             "visual",
		InteractionType:      "information_dialogue",
		InteractionContentID: "dialogue",
	}
}

func fixturePlacement(id string) npcPlacementDTO {
	return npcPlacementDTO{
		PlacementID: id,
		NPCID:       "npc",
		ZoneID:      "zone_1",
		Position:    positionDTO{X: "0", Y: "0"},
	}
}

func fixtureLair(id string) monsterLairDTO {
	return monsterLairDTO{
		LairID:    id,
		ZoneID:    "zone_1",
		Position:  positionDTO{X: "0", Y: "0"},
		Locations: []monsterRespawnLocationDTO{},
	}
}

func validArtifact(t *testing.T, bundle bundleDTO) []byte {
	t.Helper()
	bundle = withIdentity(t, bundle)
	return rawArtifact(t, bundle)
}

type fataler interface {
	Fatal(...any)
}

type tNoop struct{}

func (tNoop) Fatal(values ...any) {
	panic(values)
}

func withIdentity(t fataler, bundle bundleDTO) bundleDTO {
	payload, err := json.Marshal(checksumPayloadDTO{
		SchemaVersion: bundle.SchemaVersion,
		Maps:          bundle.Maps,
		Registry:      bundle.Registry,
		NPCPlacements: bundle.NPCPlacements,
		MonsterLairs:  bundle.MonsterLairs,
	})
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256Hex(payload)
	bundle.Checksum = "sha256:" + digest
	bundle.Revision = "world-" + digest[:12]
	return bundle
}

func rawArtifact(t *testing.T, bundle bundleDTO) []byte {
	t.Helper()
	result, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func replaceOnce(value []byte, oldValue, newValue string) []byte {
	return []byte(strings.Replace(string(value), oldValue, newValue, 1))
}

func keys(input map[string]json.RawMessage) []string {
	result := make([]string, 0, len(input))
	for key := range input {
		result = append(result, key)
	}
	return result
}
