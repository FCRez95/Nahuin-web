package transport

import (
	"encoding/json"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/combat"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestPlayerAttackDeliveryKeepsBothHandsAndAllSkillLevelChanges(t *testing.T) {
	state := world.NewState()
	actor := normalizedTestPlayer("actor", "zone_1", world.Position{X: 1, Y: 1})
	observer := normalizedTestPlayer("observer", "zone_1", world.Position{X: 2, Y: 1})
	state.AddOrUpdatePlayer(actor)
	state.AddOrUpdatePlayer(observer)
	server := newTestServerWithState(t, state)
	actorClient := activeM3RouteClient(t, server, actor.PlayerID, actor.ZoneID)
	observerClient := activeM3RouteClient(t, server, observer.PlayerID, observer.ZoneID)

	outcomes := []combat.PlayerAttackOutcome{
		{
			ZoneID: actor.ZoneID,
			AttackResult: protocol.AttackResultPayload{
				AttackerID: actor.PlayerID,
				TargetID:   "monster",
				Outcome:    protocol.CombatResultHit,
				Damage:     3,
				AttackHand: content.EquipmentSlotMainHand,
			},
			SkillLevelChanges: []character.SkillLevelChange{
				{SkillID: content.SkillIDSwordFighting, Level: 2},
				{SkillID: content.SkillIDDualWielding, Level: 2},
			},
		},
		{
			ZoneID: actor.ZoneID,
			AttackResult: protocol.AttackResultPayload{
				AttackerID: actor.PlayerID,
				TargetID:   "monster",
				Outcome:    protocol.CombatResultHit,
				Damage:     4,
				AttackHand: content.EquipmentSlotOffHand,
			},
		},
	}

	server.routePublicationMu.RLock()
	server.publishPlayerAttackOutcomesAlreadyHeld(outcomes)
	server.routePublicationMu.RUnlock()

	actorPayloads := queuedPayloads(t, actorClient)
	observerPayloads := queuedPayloads(t, observerClient)
	actorHands, actorSkills := playerAttackDeliveryFacts(t, actorPayloads)
	observerHands, observerSkills := playerAttackDeliveryFacts(t, observerPayloads)

	if len(actorPayloads) != 4 ||
		len(actorHands) != 2 ||
		actorHands[0] != content.EquipmentSlotMainHand ||
		actorHands[1] != content.EquipmentSlotOffHand ||
		len(actorSkills) != 2 ||
		actorSkills[0] != content.SkillIDSwordFighting ||
		actorSkills[1] != content.SkillIDDualWielding {
		t.Fatalf(
			"actor delivery lost ordering: hands=%v skills=%v payloads=%d",
			actorHands,
			actorSkills,
			len(actorPayloads),
		)
	}
	if len(observerPayloads) != 2 ||
		len(observerHands) != 2 ||
		observerHands[0] != content.EquipmentSlotMainHand ||
		observerHands[1] != content.EquipmentSlotOffHand ||
		len(observerSkills) != 0 {
		t.Fatalf(
			"observer delivery was not presentation-only: hands=%v skills=%v payloads=%d",
			observerHands,
			observerSkills,
			len(observerPayloads),
		)
	}
}

func playerAttackDeliveryFacts(
	t *testing.T,
	payloads [][]byte,
) ([]content.EquipmentSlot, []content.SkillID) {
	t.Helper()
	hands := make([]content.EquipmentSlot, 0, 2)
	skills := make([]content.SkillID, 0, 2)
	for _, payload := range payloads {
		var envelope struct {
			Type    string          `json:"type"`
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(payload, &envelope); err != nil {
			t.Fatal(err)
		}
		switch envelope.Type {
		case "attack_result":
			var result protocol.AttackResultPayload
			if err := json.Unmarshal(envelope.Payload, &result); err != nil {
				t.Fatal(err)
			}
			hands = append(hands, result.AttackHand)
		case "skill_level_up":
			var result protocol.SkillLevelUpPayload
			if err := json.Unmarshal(envelope.Payload, &result); err != nil {
				t.Fatal(err)
			}
			skills = append(skills, result.SkillID)
		default:
			t.Fatalf("unexpected delivery type %q", envelope.Type)
		}
	}
	return hands, skills
}
