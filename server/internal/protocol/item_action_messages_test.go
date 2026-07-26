package protocol

import (
	"strings"
	"testing"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

func TestPerformItemActionPayloadRequiresExactConditionalFields(t *testing.T) {
	valid := []PerformItemActionPayload{
		{
			RequestID: "equip", Action: world.ItemActionEquip,
			InventoryItemID: "stack", EquipmentSlot: content.EquipmentSlotMainHand,
		},
		{
			RequestID: "unequip", Action: world.ItemActionUnequip,
			EquipmentSlot: content.EquipmentSlotMainHand,
		},
		{
			RequestID: "use", Action: world.ItemActionUse,
			InventoryItemID: "stack",
		},
	}
	for _, payload := range valid {
		if err := ValidatePerformItemActionPayload(payload); err != nil {
			t.Fatalf("valid payload %+v failed: %v", payload, err)
		}
	}

	invalid := []PerformItemActionPayload{
		{RequestID: "", Action: world.ItemActionUse, InventoryItemID: "stack"},
		{RequestID: strings.Repeat("r", 129), Action: world.ItemActionUse, InventoryItemID: "stack"},
		{RequestID: "use", Action: world.ItemActionUse},
		{RequestID: "use", Action: world.ItemActionUse, InventoryItemID: "stack", EquipmentSlot: content.EquipmentSlotHead},
		{RequestID: "equip", Action: world.ItemActionEquip, InventoryItemID: "stack"},
		{RequestID: "equip", Action: world.ItemActionEquip, InventoryItemID: "stack", EquipmentSlot: "unknown"},
		{RequestID: "unequip", Action: world.ItemActionUnequip, InventoryItemID: "stack", EquipmentSlot: content.EquipmentSlotHead},
		{RequestID: "unknown", Action: "unknown", InventoryItemID: "stack"},
	}
	for _, payload := range invalid {
		if err := ValidatePerformItemActionPayload(payload); err == nil {
			t.Fatalf("invalid payload passed: %+v", payload)
		}
	}
}

func TestItemActionSuccessBuildersValidateAllVariantsAndIdentity(t *testing.T) {
	base := ItemActionSucceededPayload{
		RequestID: "request",
		ItemID:    "training_axe",
		Player:    PlayerSnapshot{PlayerID: "player"},
		Summary:   CharacterSummaryResponse{PlayerID: "player", Inventory: []InventoryItemSummary{}},
	}
	equip := base
	equip.Action = world.ItemActionEquip
	equip.EquipmentSlot = content.EquipmentSlotMainHand
	if message, err := BuildItemActionSucceededMessage(equip); err != nil || message.Type != "item_action_succeeded" {
		t.Fatalf("valid equip success failed: %+v err=%v", message, err)
	}
	unequip := equip
	unequip.Action = world.ItemActionUnequip
	if _, err := BuildItemActionSucceededMessage(unequip); err != nil {
		t.Fatalf("valid unequip success failed: %v", err)
	}
	use := base
	use.Action = world.ItemActionUse
	use.ItemID = "weak_health_potion"
	use.HealthRestored = 25
	if _, err := BuildItemActionSucceededMessage(use); err != nil {
		t.Fatalf("valid use success failed: %v", err)
	}

	invalid := []ItemActionSucceededPayload{
		func() ItemActionSucceededPayload { value := use; value.RequestID = ""; return value }(),
		func() ItemActionSucceededPayload { value := use; value.ItemID = ""; return value }(),
		func() ItemActionSucceededPayload { value := use; value.HealthRestored = 0; return value }(),
		func() ItemActionSucceededPayload {
			value := use
			value.EquipmentSlot = content.EquipmentSlotHead
			return value
		}(),
		func() ItemActionSucceededPayload { value := equip; value.HealthRestored = 1; return value }(),
		func() ItemActionSucceededPayload { value := equip; value.EquipmentSlot = ""; return value }(),
		func() ItemActionSucceededPayload { value := use; value.Player.PlayerID = "other"; return value }(),
		func() ItemActionSucceededPayload { value := use; value.Action = "unknown"; return value }(),
	}
	for _, payload := range invalid {
		if _, err := BuildItemActionSucceededMessage(payload); err == nil {
			t.Fatalf("invalid success payload passed: %+v", payload)
		}
	}
}

func TestItemActionFailureBuilderUsesClosedReasons(t *testing.T) {
	reasons := []string{
		"invalid_payload",
		"player_not_in_world",
		"player_dead",
		"item_unavailable",
		"action_unavailable",
		"invalid_slot",
		"level_requirement",
		"inventory_limit",
		"health_full",
	}
	for _, reason := range reasons {
		requestID := "request"
		action := world.ItemActionUse
		if reason == "invalid_payload" {
			requestID = ""
			action = ""
		}
		message, err := BuildItemActionFailedMessage(requestID, action, reason)
		if err != nil || message.Type != "item_action_failed" || message.Payload.Reason != reason {
			t.Fatalf("reason %q failed: %+v err=%v", reason, message, err)
		}
	}
	if _, err := BuildItemActionFailedMessage("request", world.ItemActionUse, "unknown"); err == nil {
		t.Fatal("unknown failure reason passed")
	}
	if _, err := BuildItemActionFailedMessage("", world.ItemActionUse, "health_full"); err == nil {
		t.Fatal("uncorrelated domain failure passed")
	}
	sanitized, err := BuildItemActionFailedMessage(
		strings.Repeat("r", 129),
		"unknown",
		"invalid_payload",
	)
	if err != nil || sanitized.Payload.RequestID != "" || sanitized.Payload.Action != "" {
		t.Fatalf("invalid correlation was not sanitized: %+v err=%v", sanitized, err)
	}
}

func TestPlayerItemEffectBuilderRejectsPrivateOrImpossibleState(t *testing.T) {
	valid := PlayerItemEffectAppliedPayload{
		PlayerID: "player", ItemID: "weak_health_potion",
		HealthRestored: 25, CurrentHP: 75, MaxHP: 100,
	}
	if message, err := BuildPlayerItemEffectAppliedMessage(valid); err != nil ||
		message.Type != "player_item_effect_applied" {
		t.Fatalf("valid public effect failed: %+v err=%v", message, err)
	}
	tests := []PlayerItemEffectAppliedPayload{
		func() PlayerItemEffectAppliedPayload { value := valid; value.PlayerID = ""; return value }(),
		func() PlayerItemEffectAppliedPayload { value := valid; value.ItemID = ""; return value }(),
		func() PlayerItemEffectAppliedPayload { value := valid; value.HealthRestored = 0; return value }(),
		func() PlayerItemEffectAppliedPayload { value := valid; value.CurrentHP = 101; return value }(),
		func() PlayerItemEffectAppliedPayload { value := valid; value.MaxHP = 0; return value }(),
	}
	for _, payload := range tests {
		if _, err := BuildPlayerItemEffectAppliedMessage(payload); err == nil {
			t.Fatalf("invalid public effect passed: %+v", payload)
		}
	}
}
