package world

import (
	"errors"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

type ItemAction string

const (
	ItemActionEquip   ItemAction = "equip"
	ItemActionUnequip ItemAction = "unequip"
	ItemActionUse     ItemAction = "use"
)

var (
	ErrItemActionStateUnavailable = errors.New("item action state is unavailable")
	ErrItemActionPlayerNotFound   = errors.New("item action player not found")
	ErrItemActionPlayerDead       = errors.New("dead player cannot perform item actions")
	ErrItemActionItemUnavailable  = errors.New("item is unavailable")
	ErrItemActionUnavailable      = errors.New("item action is unavailable")
	ErrItemActionInvalidSlot      = errors.New("equipment slot is invalid")
	ErrItemActionLevelRequirement = errors.New("item level requirement is not met")
	ErrItemActionSkillRequirement = errors.New("item skill requirement is not met")
	ErrItemActionInventoryLimit   = errors.New("item action exceeds the inventory quantity limit")
	ErrItemActionHealthFull       = errors.New("player life is already full")
)

type ItemActionRequest struct {
	PlayerID        string
	Action          ItemAction
	InventoryItemID string
	EquipmentSlot   content.EquipmentSlot
}

type ItemActionResult struct {
	MutationTimeUnix int64
	Action           ItemAction
	Player           RuntimePlayer
	RealtimeFacts    PlayerRealtimeFacts
	PublishSelf      bool
	PublishPublic    bool
	ItemID           string
	EquipmentSlot    content.EquipmentSlot
	HealthRestored   int
}

func (s *State) PerformItemAction(
	request ItemActionRequest,
	items *content.ItemRegistry,
	now time.Time,
) (ItemActionResult, error) {
	if s == nil || items == nil {
		return ItemActionResult{}, ErrItemActionStateUnavailable
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	player := s.Players[request.PlayerID]
	if player == nil {
		return ItemActionResult{}, ErrItemActionPlayerNotFound
	}
	if player.CurrentHP <= 0 {
		return ItemActionResult{}, ErrItemActionPlayerDead
	}

	mutationTimeUnix := now.UnixMilli()
	beforePlayer := copyRuntimePlayer(player)
	beforeFacts := PlayerRealtimeFactsAt(beforePlayer, items, mutationTimeUnix)
	candidatePlayer := copyRuntimePlayer(player)
	candidateInventory := append([]character.InventoryItem(nil), candidatePlayer.Inventory...)
	if err := character.AddInventoryQuantities(&candidateInventory, nil); err != nil {
		return ItemActionResult{}, ErrItemActionStateUnavailable
	}

	var result ItemActionResult
	var err error
	switch request.Action {
	case ItemActionEquip:
		result, err = performEquipItemAction(&candidatePlayer, request, items, candidateInventory)
	case ItemActionUnequip:
		result, err = performUnequipItemAction(&candidatePlayer, request, items, candidateInventory)
	case ItemActionUse:
		result, err = performUseItemAction(&candidatePlayer, request, items, candidateInventory, now)
	default:
		return ItemActionResult{}, ErrItemActionUnavailable
	}
	if err != nil {
		return ItemActionResult{}, err
	}
	s.EnsurePlayerPersistenceRevisionAvailableLocked(&candidatePlayer)
	s.AdvancePlayerPersistenceRevisionLocked(&candidatePlayer)
	candidateFacts := PlayerRealtimeFactsAt(candidatePlayer, items, mutationTimeUnix)
	publishSelf := PlayerSelfProjectionChanged(beforeFacts, candidateFacts)
	publishPublic := PlayerPublicProjectionChanged(beforePlayer, candidatePlayer)
	if publishSelf || publishPublic {
		s.EnsureEntityRevisionAvailableLocked()
		s.CommitEntityMutationLocked(now, EntityMutationSet{
			Players: []*RuntimePlayer{&candidatePlayer},
		})
	}
	*player = candidatePlayer
	result.Player = copyRuntimePlayer(player)
	result.MutationTimeUnix = mutationTimeUnix
	projectedAtUnix := mutationTimeUnix
	if result.Player.ReplicationVersion.Valid() {
		projectedAtUnix = result.Player.ReplicationVersion.ChangedAtUnix
	}
	result.RealtimeFacts = PlayerRealtimeFactsAt(result.Player, items, projectedAtUnix)
	result.PublishSelf = publishSelf
	result.PublishPublic = publishPublic
	return result, nil
}

func performEquipItemAction(
	player *RuntimePlayer,
	request ItemActionRequest,
	items *content.ItemRegistry,
	candidateInventory []character.InventoryItem,
) (ItemActionResult, error) {
	if request.InventoryItemID == "" {
		return ItemActionResult{}, ErrItemActionItemUnavailable
	}
	if !validItemActionEquipmentSlot(request.EquipmentSlot) {
		return ItemActionResult{}, ErrItemActionInvalidSlot
	}

	stack, ok := inventoryItemByInstanceID(candidateInventory, request.InventoryItemID)
	if !ok {
		return ItemActionResult{}, ErrItemActionItemUnavailable
	}
	definition, ok := items.Get(stack.ItemID)
	if !ok {
		return ItemActionResult{}, ErrItemActionStateUnavailable
	}
	if definition.ItemKind != content.ItemKindEquipment || definition.Equipment == nil {
		return ItemActionResult{}, ErrItemActionUnavailable
	}
	if !definition.CanEquipIn(request.EquipmentSlot) {
		return ItemActionResult{}, ErrItemActionInvalidSlot
	}
	if !character.CanEquipItemInSlot(definition, request.EquipmentSlot, &player.Stats.Skills) {
		return ItemActionResult{}, ErrItemActionSkillRequirement
	}
	if player.CharacterLevel.Level < definition.Equipment.RequiredLevel {
		return ItemActionResult{}, ErrItemActionLevelRequirement
	}
	if _, ok := character.TakeInventoryItem(&candidateInventory, request.InventoryItemID); !ok {
		return ItemActionResult{}, ErrItemActionItemUnavailable
	}

	candidateEquipment := player.Equipment
	displacedItemID := candidateEquipment.ItemIDForSlot(request.EquipmentSlot)
	if displacedItemID != "" {
		displacedDefinition, ok := items.Get(displacedItemID)
		if !ok {
			return ItemActionResult{}, ErrItemActionStateUnavailable
		}
		if err := character.AddItemDefinitionToInventory(&candidateInventory, displacedDefinition, 1); err != nil {
			if errors.Is(err, character.ErrInventoryQuantityLimit) {
				return ItemActionResult{}, ErrItemActionInventoryLimit
			}
			return ItemActionResult{}, ErrItemActionStateUnavailable
		}
	}
	if !candidateEquipment.SetItemIDForSlot(request.EquipmentSlot, definition.ItemID) {
		return ItemActionResult{}, ErrItemActionInvalidSlot
	}

	player.Inventory = candidateInventory
	player.Equipment = candidateEquipment
	return ItemActionResult{
		Action:        request.Action,
		Player:        copyRuntimePlayer(player),
		ItemID:        definition.ItemID,
		EquipmentSlot: request.EquipmentSlot,
	}, nil
}

func performUnequipItemAction(
	player *RuntimePlayer,
	request ItemActionRequest,
	items *content.ItemRegistry,
	candidateInventory []character.InventoryItem,
) (ItemActionResult, error) {
	if request.InventoryItemID != "" {
		return ItemActionResult{}, ErrItemActionUnavailable
	}
	if !validItemActionEquipmentSlot(request.EquipmentSlot) {
		return ItemActionResult{}, ErrItemActionInvalidSlot
	}

	candidateEquipment := player.Equipment
	itemID := candidateEquipment.ItemIDForSlot(request.EquipmentSlot)
	if itemID == "" {
		return ItemActionResult{}, ErrItemActionItemUnavailable
	}
	definition, ok := items.Get(itemID)
	if !ok {
		return ItemActionResult{}, ErrItemActionStateUnavailable
	}
	if definition.ItemKind != content.ItemKindEquipment || definition.Equipment == nil {
		return ItemActionResult{}, ErrItemActionStateUnavailable
	}
	if err := character.AddItemDefinitionToInventory(&candidateInventory, definition, 1); err != nil {
		if errors.Is(err, character.ErrInventoryQuantityLimit) {
			return ItemActionResult{}, ErrItemActionInventoryLimit
		}
		return ItemActionResult{}, ErrItemActionStateUnavailable
	}
	if !candidateEquipment.SetItemIDForSlot(request.EquipmentSlot, "") {
		return ItemActionResult{}, ErrItemActionInvalidSlot
	}

	player.Inventory = candidateInventory
	player.Equipment = candidateEquipment
	return ItemActionResult{
		Action:        request.Action,
		Player:        copyRuntimePlayer(player),
		ItemID:        definition.ItemID,
		EquipmentSlot: request.EquipmentSlot,
	}, nil
}

func performUseItemAction(
	player *RuntimePlayer,
	request ItemActionRequest,
	items *content.ItemRegistry,
	candidateInventory []character.InventoryItem,
	now time.Time,
) (ItemActionResult, error) {
	if request.InventoryItemID == "" {
		return ItemActionResult{}, ErrItemActionItemUnavailable
	}
	if request.EquipmentSlot != "" {
		return ItemActionResult{}, ErrItemActionUnavailable
	}

	stack, ok := inventoryItemByInstanceID(candidateInventory, request.InventoryItemID)
	if !ok {
		return ItemActionResult{}, ErrItemActionItemUnavailable
	}
	definition, ok := items.Get(stack.ItemID)
	if !ok {
		return ItemActionResult{}, ErrItemActionStateUnavailable
	}
	if definition.ItemKind != content.ItemKindConsumable || definition.Consumable == nil {
		return ItemActionResult{}, ErrItemActionUnavailable
	}

	maxHP := PlayerFinalBattleStats(player, items, now.UnixMilli()).MaxHP
	if player.CurrentHP >= maxHP {
		return ItemActionResult{}, ErrItemActionHealthFull
	}
	restored := min(definition.Consumable.HealthRestoreAmount, maxHP-player.CurrentHP)
	if restored <= 0 {
		return ItemActionResult{}, ErrItemActionHealthFull
	}
	if _, ok := character.TakeInventoryItem(&candidateInventory, request.InventoryItemID); !ok {
		return ItemActionResult{}, ErrItemActionItemUnavailable
	}

	player.Inventory = candidateInventory
	player.CurrentHP += restored
	return ItemActionResult{
		Action:         request.Action,
		Player:         copyRuntimePlayer(player),
		ItemID:         definition.ItemID,
		HealthRestored: restored,
	}, nil
}

func inventoryItemByInstanceID(
	inventory []character.InventoryItem,
	instanceID string,
) (character.InventoryItem, bool) {
	for _, item := range inventory {
		if item.InstanceID == instanceID {
			return item, true
		}
	}
	return character.InventoryItem{}, false
}

func validItemActionEquipmentSlot(slot content.EquipmentSlot) bool {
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
