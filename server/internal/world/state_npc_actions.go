package world

import (
	"errors"
	"time"

	"nahuin/server/internal/content"
)

var (
	ErrNPCActionRegistryUnavailable = errors.New("NPC action registry is unavailable")
	ErrNPCActionPlayerNotFound      = errors.New("NPC action player not found")
	ErrNPCActionNPCNotFound         = errors.New("NPC action NPC not found")
	ErrNPCActionUnavailable         = errors.New("NPC action is unavailable")
	ErrNPCActionWrongZone           = errors.New("NPC action NPC is in another zone")
	ErrNPCActionOutOfRange          = errors.New("NPC action NPC is out of range")
	ErrNPCActionPlayerDead          = errors.New("dead player cannot perform NPC action")
)

type NPCActionHealingResult struct {
	Amount int
}

type NPCActionResult struct {
	MutationTimeUnix int64
	PlayerID         string
	ZoneID           string
	PlacementID      string
	ActionID         content.NPCActionID
	RealtimeFacts    PlayerRealtimeFacts
	PublishSelf      bool
	PublishPublic    bool
	Healing          *NPCActionHealingResult
}

func (s *State) PerformNPCAction(
	playerID string,
	placementID string,
	actionID content.NPCActionID,
	registry *content.Registry,
	now time.Time,
) (NPCActionResult, error) {
	if s == nil {
		return NPCActionResult{}, ErrNPCActionRegistryUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if registry == nil || registry.Items() == nil || registry.NPCs() == nil || registry.ActionDialogues() == nil {
		return NPCActionResult{}, ErrNPCActionRegistryUnavailable
	}
	player, ok := s.Players[playerID]
	if !ok || player == nil {
		return NPCActionResult{}, ErrNPCActionPlayerNotFound
	}
	npc, ok := s.NPCs[placementID]
	if !ok || npc == nil {
		return NPCActionResult{}, ErrNPCActionNPCNotFound
	}
	npcDefinition, ok := registry.NPCs().Get(npc.NPCID)
	if !ok || npcDefinition.InteractionType != content.NPCInteractionTypeActionDialogue ||
		!actionID.Valid() || !registry.NPCOffersAction(npc.NPCID, actionID) {
		return NPCActionResult{}, ErrNPCActionUnavailable
	}
	if player.ZoneID == "" || player.ZoneID != npc.ZoneID {
		return NPCActionResult{}, ErrNPCActionWrongZone
	}
	if DistanceBetween(player.Position, npc.Position) > npcDefinition.InteractionDistance {
		return NPCActionResult{}, ErrNPCActionOutOfRange
	}
	if player.CurrentHP <= 0 {
		return NPCActionResult{}, ErrNPCActionPlayerDead
	}

	result := NPCActionResult{
		PlayerID:    player.PlayerID,
		ZoneID:      player.ZoneID,
		PlacementID: npc.PlacementID,
		ActionID:    actionID,
	}
	switch actionID {
	case content.NPCActionIDHeal:
		mutationTimeUnix := now.UnixMilli()
		before := copyRuntimePlayer(player)
		maxHP := PlayerFinalBattleStats(player, registry.Items(), mutationTimeUnix).MaxHP
		amount := maxHP - player.CurrentHP
		if amount < 0 {
			amount = 0
		}
		if amount > 0 {
			s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
			s.EnsureEntityRevisionAvailableLocked()
		}
		player.CurrentHP += amount
		if amount > 0 {
			s.AdvancePlayerPersistenceRevisionLocked(player)
			s.CommitEntityMutationLocked(now, EntityMutationSet{
				Players: []*RuntimePlayer{player},
			})
		}
		result.Healing = &NPCActionHealingResult{Amount: amount}
		result.MutationTimeUnix = mutationTimeUnix
		if amount > 0 {
			result.RealtimeFacts = PlayerRealtimeFactsAt(
				*player,
				registry.Items(),
				player.ReplicationVersion.ChangedAtUnix,
			)
			result.PublishSelf = true
			result.PublishPublic = PlayerPublicProjectionChanged(before, result.RealtimeFacts.Player)
		}
		return result, nil
	default:
		return NPCActionResult{}, ErrNPCActionUnavailable
	}
}
