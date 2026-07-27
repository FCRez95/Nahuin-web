package transport

import (
	"context"
	"log"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/combat"
	"nahuin/server/internal/protocol"
)

const monsterMovementTick = 100 * time.Millisecond

func (s *Server) StartGameLoop(ctx context.Context) {
	ticker := time.NewTicker(monsterMovementTick)
	defer ticker.Stop()

	lastTick := time.Now()

	for {
		select {
		case <-ctx.Done():
			return

		case now := <-ticker.C:
			deltaSeconds := now.Sub(lastTick).Seconds()
			lastTick = now

			effectResult := combat.ProcessMonsterStatusEffects(s.State, s.Content.Items())
			for _, spellResult := range effectResult.SpellResults {
				s.broadcastJSONToPlayerZone(spellResult.PlayerID, protocol.BuildSpellResultMessage(spellResult))
			}

			lairChanged := s.State.UpdateMonsterLairs(now)
			movementChanged := s.State.UpdateMonsterMovement(deltaSeconds)
			if effectResult.StateChanged || lairChanged || movementChanged {
				for _, zoneID := range s.State.MonsterZoneIDs() {
					message := protocol.BuildMonsterStateMessage(s.State.MonsterCopiesInZone(zoneID))
					s.BroadcastJSONToZone(zoneID, message)
				}
			}

			for _, outcome := range effectResult.Outcomes {
				if outcome.CreatedLootContainer != nil {
					s.BroadcastJSONToZone(outcome.CreatedLootContainer.ZoneID,
						protocol.BuildLootContainerSpawnedMessage(outcome.CreatedLootContainer),
					)
				}

				s.sendLevelUpNotifications(outcome.PlayerID,
					outcome.CharacterLeveledUp,
					outcome.SkillLevelChange,
				)
			}

			attackOutcomes := combat.ProcessMonsterAttacks(s.State, s.Content)
			for _, outcome := range attackOutcomes {
				if outcome.QuestProgressionError != nil {
					log.Printf("monster attack quest progression failed: %v", outcome.QuestProgressionError)
				}
				s.broadcastJSONToPlayerZone(outcome.AttackResult.PlayerID, protocol.MonsterAttackResultMessage{
					Type:    "monster_attack_result",
					Payload: outcome.AttackResult,
				})

				s.sendLevelUpNotifications(outcome.AttackResult.PlayerID,
					false,
					outcome.SkillLevelChange,
				)
			}

			playerAttackOutcomes := combat.ProcessPlayerAutoAttacks(s.State, s.Content)
			for _, outcome := range playerAttackOutcomes {
				if outcome.QuestProgressionError != nil {
					log.Printf("player attack quest progression failed: %v", outcome.QuestProgressionError)
				}
				s.broadcastJSONToPlayerZone(outcome.AttackResult.PlayerID, protocol.AttackResultMessage{
					Type:    "attack_result",
					Payload: outcome.AttackResult,
				})

				if outcome.CreatedLootContainer != nil {
					s.BroadcastJSONToZone(outcome.CreatedLootContainer.ZoneID,
						protocol.BuildLootContainerSpawnedMessage(outcome.CreatedLootContainer),
					)
				}

				s.sendLevelUpNotifications(outcome.AttackResult.PlayerID,
					outcome.CharacterLeveledUp,
					outcome.SkillLevelChange,
				)
			}
		}
	}
}

func (s *Server) broadcastJSONToPlayerZone(playerID string, message any) {
	if player, ok := s.State.PlayerCopy(playerID); ok {
		s.BroadcastJSONToZone(player.ZoneID, message)
		return
	}

	s.BroadcastJSON(message)
}

func (s *Server) sendLevelUpNotifications(playerID string,
	characterLeveledUp bool,
	skillLevelChange *character.SkillLevelChange,
) {
	if characterLeveledUp {
		if player, ok := s.State.PlayerCopy(playerID); ok {
			s.EnqueueJSONToPlayer(playerID, protocol.CharacterLevelUpMessage{
				Type:    "character_level_up",
				Payload: protocol.PlayerToSnapshot(s.Content.Items(), player),
			})
		}
	}

	if skillLevelChange != nil {
		s.EnqueueJSONToPlayer(playerID, protocol.SkillLevelUpMessage{
			Type: "skill_level_up",
			Payload: protocol.SkillLevelUpPayload{
				SkillID: skillLevelChange.SkillID,
				Level:   skillLevelChange.Level,
			},
		})
	}
}
