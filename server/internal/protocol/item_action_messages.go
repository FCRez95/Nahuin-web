package protocol

import (
	"fmt"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

type PerformItemActionPayload struct {
	RequestID       string                `json:"requestId"`
	Action          world.ItemAction      `json:"action"`
	InventoryItemID string                `json:"inventoryItemId,omitempty"`
	EquipmentSlot   content.EquipmentSlot `json:"equipmentSlot,omitempty"`
}

type ItemActionSucceededPayload struct {
	RequestID      string                   `json:"requestId"`
	Action         world.ItemAction         `json:"action"`
	ItemID         string                   `json:"itemId"`
	EquipmentSlot  content.EquipmentSlot    `json:"equipmentSlot,omitempty"`
	HealthRestored int                      `json:"healthRestored,omitempty"`
	Player         PlayerSnapshot           `json:"player"`
	Summary        CharacterSummaryResponse `json:"summary"`
}

type ItemActionSucceededMessage struct {
	Type    string                     `json:"type"`
	Payload ItemActionSucceededPayload `json:"payload"`
}

type ItemActionFailedPayload struct {
	RequestID string           `json:"requestId"`
	Action    world.ItemAction `json:"action,omitempty"`
	Reason    string           `json:"reason"`
}

type ItemActionFailedMessage struct {
	Type    string                  `json:"type"`
	Payload ItemActionFailedPayload `json:"payload"`
}

type PlayerItemEffectAppliedPayload struct {
	PlayerID       string `json:"playerId"`
	ItemID         string `json:"itemId"`
	HealthRestored int    `json:"healthRestored"`
	CurrentHP      int    `json:"currentHp"`
	MaxHP          int    `json:"maxHp"`
}

type PlayerItemEffectAppliedMessage struct {
	Type    string                         `json:"type"`
	Payload PlayerItemEffectAppliedPayload `json:"payload"`
}

func ValidatePerformItemActionPayload(payload PerformItemActionPayload) error {
	if !validProtocolID(payload.RequestID) {
		return fmt.Errorf("item action request ID is invalid")
	}
	switch payload.Action {
	case world.ItemActionEquip:
		if !validProtocolID(payload.InventoryItemID) || !validItemActionSlot(payload.EquipmentSlot) {
			return fmt.Errorf("equip item action fields are invalid")
		}
	case world.ItemActionUnequip:
		if payload.InventoryItemID != "" || !validItemActionSlot(payload.EquipmentSlot) {
			return fmt.Errorf("unequip item action fields are invalid")
		}
	case world.ItemActionUse:
		if !validProtocolID(payload.InventoryItemID) || payload.EquipmentSlot != "" {
			return fmt.Errorf("use item action fields are invalid")
		}
	default:
		return fmt.Errorf("item action is invalid")
	}
	return nil
}

func BuildItemActionSucceededMessage(
	payload ItemActionSucceededPayload,
) (ItemActionSucceededMessage, error) {
	if !validProtocolID(payload.RequestID) || !validProtocolID(payload.ItemID) {
		return ItemActionSucceededMessage{}, fmt.Errorf("item action success IDs are invalid")
	}
	if !validProtocolID(payload.Player.PlayerID) ||
		!validProtocolID(payload.Summary.PlayerID) ||
		payload.Player.PlayerID != payload.Summary.PlayerID {
		return ItemActionSucceededMessage{}, fmt.Errorf("item action success player identity is invalid")
	}
	if err := validateInventorySummary(payload.Summary.Inventory); err != nil {
		return ItemActionSucceededMessage{}, err
	}
	switch payload.Action {
	case world.ItemActionUse:
		if payload.EquipmentSlot != "" || payload.HealthRestored <= 0 {
			return ItemActionSucceededMessage{}, fmt.Errorf("use item action result is invalid")
		}
	case world.ItemActionEquip, world.ItemActionUnequip:
		if !validItemActionSlot(payload.EquipmentSlot) || payload.HealthRestored != 0 {
			return ItemActionSucceededMessage{}, fmt.Errorf("equipment item action result is invalid")
		}
	default:
		return ItemActionSucceededMessage{}, fmt.Errorf("item action result is invalid")
	}
	return ItemActionSucceededMessage{Type: "item_action_succeeded", Payload: payload}, nil
}

func BuildItemActionFailedMessage(
	requestID string,
	action world.ItemAction,
	reason string,
) (ItemActionFailedMessage, error) {
	if reason == "invalid_payload" {
		if requestID != "" && !validProtocolID(requestID) {
			requestID = ""
		}
		if action != "" && !validItemAction(action) {
			action = ""
		}
	} else if !validProtocolID(requestID) || !validItemAction(action) {
		return ItemActionFailedMessage{}, fmt.Errorf("item action failure correlation is invalid")
	}
	if !validItemActionFailureReason(reason) {
		return ItemActionFailedMessage{}, fmt.Errorf("item action failure reason is invalid")
	}
	return ItemActionFailedMessage{
		Type: "item_action_failed",
		Payload: ItemActionFailedPayload{
			RequestID: requestID,
			Action:    action,
			Reason:    reason,
		},
	}, nil
}

func BuildPlayerItemEffectAppliedMessage(
	payload PlayerItemEffectAppliedPayload,
) (PlayerItemEffectAppliedMessage, error) {
	if !validProtocolID(payload.PlayerID) || !validProtocolID(payload.ItemID) ||
		payload.HealthRestored <= 0 || payload.CurrentHP <= 0 || payload.MaxHP <= 0 ||
		payload.CurrentHP > payload.MaxHP || payload.HealthRestored > payload.CurrentHP {
		return PlayerItemEffectAppliedMessage{}, fmt.Errorf("player item effect payload is invalid")
	}
	return PlayerItemEffectAppliedMessage{
		Type:    "player_item_effect_applied",
		Payload: payload,
	}, nil
}

func validItemAction(action world.ItemAction) bool {
	switch action {
	case world.ItemActionEquip, world.ItemActionUnequip, world.ItemActionUse:
		return true
	default:
		return false
	}
}

func validItemActionSlot(slot content.EquipmentSlot) bool {
	switch slot {
	case content.EquipmentSlotHead,
		content.EquipmentSlotChest,
		content.EquipmentSlotLegs,
		content.EquipmentSlotFeet,
		content.EquipmentSlotMainHand,
		content.EquipmentSlotOffHand:
		return true
	default:
		return false
	}
}

func validItemActionFailureReason(reason string) bool {
	switch reason {
	case "invalid_payload",
		"player_not_in_world",
		"player_dead",
		"item_unavailable",
		"action_unavailable",
		"invalid_slot",
		"level_requirement",
		"inventory_limit",
		"health_full":
		return true
	default:
		return false
	}
}
