package worldbundle

import (
	"encoding/json"
	"fmt"
	"time"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

const monsterLairBodyRadius = 0.35

type validatedMonsterSpawn struct {
	ref      string
	zoneID   string
	position world.Position
}

type validatedNPCPlacement struct {
	placementID string
	zoneID      string
	position    world.Position
	bodyRadius  float64
}

func buildMonsterLairDefinitions(
	snapshot monsterLairSnapshotDTO,
	placements npcPlacementSnapshotDTO,
	gameplayMaps map[string]*world.GameplayMap,
	registry *content.Registry,
) ([]world.MonsterLairDefinition, error) {
	if registry == nil || registry.Monsters() == nil || registry.NPCs() == nil {
		return nil, fmt.Errorf("content registry is required to construct monster lairs")
	}
	npcs, err := validateLairNPCPlacements(placements, gameplayMaps, registry.NPCs())
	if err != nil {
		return nil, err
	}

	definitions := make([]world.MonsterLairDefinition, len(snapshot.Lairs))
	spawns := make([]validatedMonsterSpawn, 0)
	generatedIDs := make(map[string]struct{})
	for lairIndex, sourceLair := range snapshot.Lairs {
		lairPath := fmt.Sprintf("monster lair %q", sourceLair.LairID)
		if err := validateLairIdentifier("lair ID", sourceLair.LairID); err != nil {
			return nil, fmt.Errorf("%s: %w", lairPath, err)
		}
		if err := validateLairIdentifier("zone ID", sourceLair.ZoneID); err != nil {
			return nil, fmt.Errorf("%s: %w", lairPath, err)
		}
		gameplayMap := gameplayMaps[sourceLair.ZoneID]
		if gameplayMap == nil {
			return nil, fmt.Errorf("%s references missing zone map %q", lairPath, sourceLair.ZoneID)
		}
		position, err := lairPosition(
			sourceLair.Position,
			lairPath+" anchor",
			gameplayMap,
		)
		if err != nil {
			return nil, err
		}
		if len(sourceLair.Locations) == 0 {
			return nil, fmt.Errorf("%s must contain at least one respawn location", lairPath)
		}

		definition := world.MonsterLairDefinition{
			LairID:    sourceLair.LairID,
			ZoneID:    sourceLair.ZoneID,
			Position:  position,
			Locations: make([]world.MonsterRespawnLocationDefinition, len(sourceLair.Locations)),
		}
		locationIDs := make(map[string]struct{}, len(sourceLair.Locations))
		for locationIndex, sourceLocation := range sourceLair.Locations {
			locationPath := fmt.Sprintf("%s location %q", lairPath, sourceLocation.LocationID)
			if err := validateLairIdentifier("location ID", sourceLocation.LocationID); err != nil {
				return nil, fmt.Errorf("%s: %w", locationPath, err)
			}
			if _, duplicate := locationIDs[sourceLocation.LocationID]; duplicate {
				return nil, fmt.Errorf("%s contains a duplicate location ID", locationPath)
			}
			locationIDs[sourceLocation.LocationID] = struct{}{}
			locationPosition, err := lairPosition(
				sourceLocation.Position,
				locationPath+" anchor",
				gameplayMap,
			)
			if err != nil {
				return nil, err
			}
			if len(sourceLocation.Populations) == 0 {
				return nil, fmt.Errorf("%s must contain at least one population", locationPath)
			}

			location := world.MonsterRespawnLocationDefinition{
				LocationID:  sourceLocation.LocationID,
				Position:    locationPosition,
				Populations: make([]world.MonsterPopulationDefinition, len(sourceLocation.Populations)),
			}
			populationIDs := make(map[string]struct{}, len(sourceLocation.Populations))
			monsterIDs := make(map[string]struct{}, len(sourceLocation.Populations))
			for populationIndex, sourcePopulation := range sourceLocation.Populations {
				populationPath := fmt.Sprintf("%s population %q", locationPath, sourcePopulation.PopulationID)
				if err := validateLairIdentifier("population ID", sourcePopulation.PopulationID); err != nil {
					return nil, fmt.Errorf("%s: %w", populationPath, err)
				}
				if _, duplicate := populationIDs[sourcePopulation.PopulationID]; duplicate {
					return nil, fmt.Errorf("%s contains a duplicate population ID", populationPath)
				}
				populationIDs[sourcePopulation.PopulationID] = struct{}{}
				if err := validateLairIdentifier("monster ID", sourcePopulation.MonsterID); err != nil {
					return nil, fmt.Errorf("%s: %w", populationPath, err)
				}
				if _, duplicate := monsterIDs[sourcePopulation.MonsterID]; duplicate {
					return nil, fmt.Errorf(
						"%s repeats monster %q in one location",
						populationPath,
						sourcePopulation.MonsterID,
					)
				}
				monsterIDs[sourcePopulation.MonsterID] = struct{}{}
				if _, ok := registry.Monsters().Get(sourcePopulation.MonsterID); !ok {
					return nil, fmt.Errorf("%s references missing monster %q", populationPath, sourcePopulation.MonsterID)
				}
				respawnDelay, err := lairRespawnDelay(sourcePopulation.RespawnDelayMS, populationPath)
				if err != nil {
					return nil, err
				}
				if len(sourcePopulation.SpawnPoints) == 0 {
					return nil, fmt.Errorf("%s must contain at least one spawn point", populationPath)
				}

				population := world.MonsterPopulationDefinition{
					PopulationID: sourcePopulation.PopulationID,
					MonsterID:    sourcePopulation.MonsterID,
					RespawnDelay: respawnDelay,
					SpawnPoints:  make([]world.MonsterSpawnPointDefinition, len(sourcePopulation.SpawnPoints)),
				}
				spawnPointIDs := make(map[string]struct{}, len(sourcePopulation.SpawnPoints))
				for spawnIndex, sourceSpawn := range sourcePopulation.SpawnPoints {
					spawnPath := fmt.Sprintf("%s spawn point %q", populationPath, sourceSpawn.SpawnPointID)
					if err := validateLairIdentifier("spawn point ID", sourceSpawn.SpawnPointID); err != nil {
						return nil, fmt.Errorf("%s: %w", spawnPath, err)
					}
					if _, duplicate := spawnPointIDs[sourceSpawn.SpawnPointID]; duplicate {
						return nil, fmt.Errorf("%s contains a duplicate spawn point ID", spawnPath)
					}
					spawnPointIDs[sourceSpawn.SpawnPointID] = struct{}{}
					spawnPosition, err := lairPosition(sourceSpawn.Position, spawnPath, gameplayMap)
					if err != nil {
						return nil, err
					}
					if !gameplayMap.IsWalkablePosition(spawnPosition, monsterLairBodyRadius) {
						return nil, fmt.Errorf("%s is not walkable for monster radius %.2f", spawnPath, monsterLairBodyRadius)
					}
					ref := fmt.Sprintf(
						"%s/%s/%s/%s",
						sourceLair.LairID,
						sourceLocation.LocationID,
						sourcePopulation.PopulationID,
						sourceSpawn.SpawnPointID,
					)
					if _, duplicate := generatedIDs[ref]; duplicate {
						return nil, fmt.Errorf("generated monster ID collision %q", ref)
					}
					generatedIDs[ref] = struct{}{}
					for _, existing := range spawns {
						if existing.zoneID == sourceLair.ZoneID &&
							world.DistanceBetween(existing.position, spawnPosition) < 2*monsterLairBodyRadius {
							return nil, fmt.Errorf("monster spawn %q overlaps monster spawn %q", ref, existing.ref)
						}
					}
					for _, npc := range npcs {
						if npc.zoneID == sourceLair.ZoneID &&
							world.DistanceBetween(npc.position, spawnPosition) < npc.bodyRadius+monsterLairBodyRadius {
							return nil, fmt.Errorf("monster spawn %q overlaps authored NPC placement %q", ref, npc.placementID)
						}
					}
					spawns = append(spawns, validatedMonsterSpawn{ref: ref, zoneID: sourceLair.ZoneID, position: spawnPosition})
					population.SpawnPoints[spawnIndex] = world.MonsterSpawnPointDefinition{
						SpawnPointID: sourceSpawn.SpawnPointID,
						Position:     spawnPosition,
					}
				}
				location.Populations[populationIndex] = population
			}
			definition.Locations[locationIndex] = location
		}
		definitions[lairIndex] = definition
	}
	return definitions, nil
}

func validateLairNPCPlacements(
	snapshot npcPlacementSnapshotDTO,
	gameplayMaps map[string]*world.GameplayMap,
	registry *content.NPCRegistry,
) ([]validatedNPCPlacement, error) {
	result := make([]validatedNPCPlacement, len(snapshot.Placements))
	for index, placement := range snapshot.Placements {
		path := fmt.Sprintf("NPC placement %q", placement.PlacementID)
		for label, value := range map[string]string{
			"placement ID": placement.PlacementID,
			"NPC ID":       placement.NPCID,
			"zone ID":      placement.ZoneID,
		} {
			if err := validateLairIdentifier(label, value); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
		}
		gameplayMap := gameplayMaps[placement.ZoneID]
		if gameplayMap == nil {
			return nil, fmt.Errorf("%s references missing zone map %q", path, placement.ZoneID)
		}
		position, err := lairPosition(placement.Position, path, gameplayMap)
		if err != nil {
			return nil, err
		}
		npc, ok := registry.Get(placement.NPCID)
		if !ok {
			return nil, fmt.Errorf("%s references missing NPC %q", path, placement.NPCID)
		}
		result[index] = validatedNPCPlacement{
			placementID: placement.PlacementID,
			zoneID:      placement.ZoneID,
			position:    position,
			bodyRadius:  npc.BodyRadius,
		}
	}
	return result, nil
}

func validateLairIdentifier(label string, value string) error {
	if !identifierPattern.MatchString(value) || len(value) > 128 {
		return fmt.Errorf("%s has invalid identifier %q", label, value)
	}
	return nil
}

func lairPosition(
	source positionDTO,
	label string,
	gameplayMap *world.GameplayMap,
) (world.Position, error) {
	x, err := safeInt(source.X, label+" x")
	if err != nil {
		return world.Position{}, err
	}
	y, err := safeInt(source.Y, label+" y")
	if err != nil {
		return world.Position{}, err
	}
	if x < 0 || y < 0 || gameplayMap == nil || x >= gameplayMap.Width || y >= gameplayMap.Height {
		return world.Position{}, fmt.Errorf("%s (%d, %d) is outside zone map", label, x, y)
	}
	return world.Position{X: float64(x), Y: float64(y)}, nil
}

func lairRespawnDelay(number json.Number, label string) (time.Duration, error) {
	delayMS, err := safeInt(number, label+" respawnDelayMs")
	if err != nil {
		return 0, err
	}
	if delayMS <= 0 {
		return 0, fmt.Errorf("%s respawnDelayMs must be positive", label)
	}
	if int64(delayMS) > int64((time.Duration(1<<63-1))/time.Millisecond) {
		return 0, fmt.Errorf("%s respawnDelayMs overflows time.Duration", label)
	}
	return time.Duration(delayMS) * time.Millisecond, nil
}

func copyMonsterLairDefinitions(
	source []world.MonsterLairDefinition,
) []world.MonsterLairDefinition {
	result := make([]world.MonsterLairDefinition, len(source))
	for lairIndex, lair := range source {
		result[lairIndex] = lair
		result[lairIndex].Locations = make([]world.MonsterRespawnLocationDefinition, len(lair.Locations))
		for locationIndex, location := range lair.Locations {
			result[lairIndex].Locations[locationIndex] = location
			result[lairIndex].Locations[locationIndex].Populations = make([]world.MonsterPopulationDefinition, len(location.Populations))
			for populationIndex, population := range location.Populations {
				result[lairIndex].Locations[locationIndex].Populations[populationIndex] = population
				result[lairIndex].Locations[locationIndex].Populations[populationIndex].SpawnPoints =
					append([]world.MonsterSpawnPointDefinition(nil), population.SpawnPoints...)
			}
		}
	}
	return result
}
