package transport

import (
	"context"
	"time"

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

			effectResult := combat.ProcessMonsterStatusEffects(s.State)
			for _, spellResult := range effectResult.SpellResults {
				s.BroadcastJSON(ctx, protocol.BuildSpellResultMessage(spellResult))
			}

			changed := s.State.UpdateMonsterMovement(deltaSeconds)
			if effectResult.StateChanged || changed {
				message := protocol.BuildMonsterStateMessage(s.State.MonsterCopies())
				s.BroadcastJSON(ctx, message)
			}

			for _, outcome := range effectResult.Outcomes {
				if outcome.CreatedLootContainer != nil {
					s.BroadcastJSON(ctx, protocol.BuildLootContainerSpawnedMessage(outcome.CreatedLootContainer))
				}

				s.sendLevelUpNotifications(
					ctx,
					outcome.PlayerID,
					outcome.CharacterLeveledUp,
					outcome.SkillLeveledUp,
				)
			}

			attackOutcomes := combat.ProcessMonsterAttacks(s.State)
			for _, outcome := range attackOutcomes {
				s.BroadcastJSON(ctx, protocol.MonsterAttackResultMessage{
					Type:    "monster_attack_result",
					Payload: outcome.AttackResult,
				})

				s.sendLevelUpNotifications(
					ctx,
					outcome.AttackResult.PlayerID,
					false,
					outcome.SkillLeveledUp,
				)
			}

			playerAttackOutcomes := combat.ProcessPlayerAutoAttacks(s.State)
			for _, outcome := range playerAttackOutcomes {
				s.BroadcastJSON(ctx, protocol.AttackResultMessage{
					Type:    "attack_result",
					Payload: outcome.AttackResult,
				})

				if outcome.CreatedLootContainer != nil {
					s.BroadcastJSON(ctx, protocol.BuildLootContainerSpawnedMessage(outcome.CreatedLootContainer))
				}

				s.sendLevelUpNotifications(
					ctx,
					outcome.AttackResult.PlayerID,
					outcome.CharacterLeveledUp,
					outcome.SkillLeveledUp,
				)
			}
		}
	}
}

func (s *Server) sendLevelUpNotifications(
	ctx context.Context,
	playerID string,
	characterLeveledUp bool,
	skillLeveledUp bool,
) {
	if characterLeveledUp {
		if player, ok := s.State.PlayerCopy(playerID); ok {
			s.WriteJSONToPlayer(ctx, playerID, protocol.CharacterLevelUpMessage{
				Type:    "character_level_up",
				Payload: protocol.PlayerToSnapshot(player),
			})
		}
	}

	if skillLeveledUp {
		s.WriteJSONToPlayer(ctx, playerID, protocol.Message{
			Type: "skill_level_up",
		})
	}
}
