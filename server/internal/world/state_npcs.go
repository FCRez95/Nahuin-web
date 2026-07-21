package world

import (
	"fmt"
	"sort"

	"nahuin/server/internal/content"
)

var RookGuardGatewayCrystalPosition = Position{X: 9, Y: 6}

type RuntimeNPC struct {
	NPCID      string   `json:"npcId"`
	ZoneID     string   `json:"zoneId"`
	Position   Position `json:"position"`
	BodyRadius float64  `json:"bodyRadius"`
}

func (s *State) InitializeNPCs(registry *content.Registry) error {
	if registry == nil || registry.NPCs() == nil {
		return fmt.Errorf("content registry is required to initialize NPCs")
	}
	definition, ok := registry.NPCs().Get(content.NPCIDRookGuardGatewayCrystal)
	if !ok {
		return fmt.Errorf("required NPC definition %q is missing", content.NPCIDRookGuardGatewayCrystal)
	}
	if definition.BodyRadius <= 0 {
		return fmt.Errorf("required NPC definition %q has invalid body radius", definition.NPCID)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.NPCs = map[string]*RuntimeNPC{
		definition.NPCID: {
			NPCID:      definition.NPCID,
			ZoneID:     ZoneRookGuard2,
			Position:   RookGuardGatewayCrystalPosition,
			BodyRadius: definition.BodyRadius,
		},
	}
	return nil
}

func (s *State) NPCCopy(npcID string) (RuntimeNPC, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	npc, ok := s.NPCs[npcID]
	if !ok || npc == nil {
		return RuntimeNPC{}, false
	}
	return *npc, true
}

func (s *State) NPCCopies() []RuntimeNPC {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return copyNPCsSorted(s.NPCs, "")
}

func (s *State) NPCCopiesInZone(zoneID string) []RuntimeNPC {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return copyNPCsSorted(s.NPCs, zoneID)
}

func (s *State) PlayerNPCContext(playerID, npcID string) (RuntimePlayer, RuntimeNPC, bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player, playerFound := s.Players[playerID]
	npc, npcFound := s.NPCs[npcID]
	var playerCopy RuntimePlayer
	if playerFound && player != nil {
		playerCopy = copyRuntimePlayer(player)
	} else {
		playerFound = false
	}
	var npcCopy RuntimeNPC
	if npcFound && npc != nil {
		npcCopy = *npc
	} else {
		npcFound = false
	}
	return playerCopy, npcCopy, playerFound, npcFound
}

func copyNPCsSorted(npcs map[string]*RuntimeNPC, zoneID string) []RuntimeNPC {
	npcIDs := make([]string, 0, len(npcs))
	for npcID, npc := range npcs {
		if npc == nil || (zoneID != "" && npc.ZoneID != zoneID) {
			continue
		}
		npcIDs = append(npcIDs, npcID)
	}
	sort.Strings(npcIDs)
	result := make([]RuntimeNPC, 0, len(npcIDs))
	for _, npcID := range npcIDs {
		result = append(result, *npcs[npcID])
	}
	return result
}

func isMovementBlockedByNPC(
	zoneID string,
	currentPosition Position,
	nextPosition Position,
	movingBodyRadius float64,
	npcs map[string]*RuntimeNPC,
) bool {
	for _, npc := range npcs {
		if npc == nil || npc.ZoneID != zoneID {
			continue
		}
		minimumDistance := movingBodyRadius + npc.BodyRadius
		nextDistance := DistanceBetween(nextPosition, npc.Position)
		if nextDistance >= minimumDistance {
			continue
		}
		currentDistance := DistanceBetween(currentPosition, npc.Position)
		if currentDistance < minimumDistance && nextDistance+playerCollisionSeparationEpsilon >= currentDistance {
			continue
		}
		return true
	}
	return false
}

func isPositionOverlappingNPC(
	zoneID string,
	position Position,
	movingBodyRadius float64,
	npcs map[string]*RuntimeNPC,
) bool {
	for _, npc := range npcs {
		if npc == nil || npc.ZoneID != zoneID {
			continue
		}
		if DistanceBetween(position, npc.Position) < movingBodyRadius+npc.BodyRadius {
			return true
		}
	}
	return false
}
