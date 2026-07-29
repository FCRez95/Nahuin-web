package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

func TestBuildNPCActionSucceededMessageRequiresActionSpecificResult(t *testing.T) {
	result := world.NPCActionResult{
		PlayerID: "player", ZoneID: "zone", NPCID: content.NPCIDRookGuardHealer,
		ActionID: content.NPCActionIDHeal,
		Healing:  &world.NPCActionHealingResult{Amount: 25, CurrentHP: 100, MaxHP: 100},
	}
	message, err := BuildNPCActionSucceededMessage("request", result)
	if err != nil {
		t.Fatal(err)
	}
	if message.Type != "npc_action_succeeded" || message.Payload.RequestID != "request" ||
		message.Payload.PlayerID != "player" || message.Payload.ActionID != content.NPCActionIDHeal ||
		message.Payload.Healing == nil || message.Payload.Healing.Amount != 25 {
		t.Fatalf("unexpected success message: %+v", message)
	}
	encoded, _ := json.Marshal(message)
	if !strings.Contains(string(encoded), `"actionId":"heal"`) ||
		!strings.Contains(string(encoded), `"healing":{"amount":25}`) ||
		strings.Contains(string(encoded), `"currentHp"`) ||
		strings.Contains(string(encoded), `"maxHp"`) {
		t.Fatalf("unexpected success JSON: %s", encoded)
	}

	for _, invalid := range []world.NPCActionResult{
		{PlayerID: "player", NPCID: "npc", ActionID: content.NPCActionIDHeal},
		{PlayerID: "", NPCID: "npc", ActionID: content.NPCActionIDHeal, Healing: result.Healing},
		{PlayerID: "player", NPCID: "npc", ActionID: "unknown", Healing: result.Healing},
		{PlayerID: "player", NPCID: "npc", ActionID: content.NPCActionIDHeal, Healing: &world.NPCActionHealingResult{Amount: -1, MaxHP: 100}},
	} {
		if _, err := BuildNPCActionSucceededMessage("request", invalid); err == nil {
			t.Fatalf("invalid action result succeeded: %+v", invalid)
		}
	}
}

func TestBuildNPCActionFailedMessagePreservesCorrelation(t *testing.T) {
	message := BuildNPCActionFailedMessage(
		"request", content.NPCIDRookGuardHealer, content.NPCActionIDHeal, "player_dead",
	)
	if message.Type != "npc_action_failed" || message.Payload.RequestID != "request" ||
		message.Payload.NPCID != content.NPCIDRookGuardHealer ||
		message.Payload.ActionID != content.NPCActionIDHeal || message.Payload.Reason != "player_dead" {
		t.Fatalf("unexpected failure message: %+v", message)
	}
}
