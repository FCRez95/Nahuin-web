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
		PlayerID: "player", ZoneID: "zone", PlacementID: "rookguard_healer_1",
		ActionID: content.NPCActionIDHeal,
		Healing:  &world.NPCActionHealingResult{Amount: 25},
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
		{PlayerID: "player", PlacementID: "npc", ActionID: content.NPCActionIDHeal},
		{PlayerID: "", PlacementID: "npc", ActionID: content.NPCActionIDHeal, Healing: result.Healing},
		{PlayerID: "player", PlacementID: "npc", ActionID: "unknown", Healing: result.Healing},
		{PlayerID: "player", PlacementID: "npc", ActionID: content.NPCActionIDHeal, Healing: &world.NPCActionHealingResult{Amount: -1}},
	} {
		if _, err := BuildNPCActionSucceededMessage("request", invalid); err == nil {
			t.Fatalf("invalid action result succeeded: %+v", invalid)
		}
	}
}

func TestBuildNPCActionFailedMessagePreservesCorrelation(t *testing.T) {
	message := BuildNPCActionFailedMessage(
		"request", "rookguard_healer_1", content.NPCActionIDHeal, "player_dead",
	)
	if message.Type != "npc_action_failed" || message.Payload.RequestID != "request" ||
		message.Payload.PlacementID != "rookguard_healer_1" ||
		message.Payload.ActionID != content.NPCActionIDHeal || message.Payload.Reason != "player_dead" {
		t.Fatalf("unexpected failure message: %+v", message)
	}
}
