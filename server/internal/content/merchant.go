package content

import (
	"fmt"
	"sort"
)

type MerchantItemDefinition struct {
	ItemID          string
	PlayerBuyPrice  *int
	PlayerSellPrice *int
}

type MerchantDefinition struct {
	ID       string
	Greeting string
	Items    []MerchantItemDefinition
}

type MerchantRegistry struct {
	definitions map[string]MerchantDefinition
	merchantIDs []string
}

func NewMerchantRegistry(definitions []MerchantDefinition) (*MerchantRegistry, error) {
	registry := &MerchantRegistry{
		definitions: make(map[string]MerchantDefinition, len(definitions)),
		merchantIDs: make([]string, 0, len(definitions)),
	}
	for _, definition := range definitions {
		if err := validateMerchantDefinition(definition); err != nil {
			return nil, err
		}
		if _, exists := registry.definitions[definition.ID]; exists {
			return nil, fmt.Errorf("duplicate merchant ID %q", definition.ID)
		}
		copied := copyMerchantDefinition(definition)
		registry.definitions[copied.ID] = copied
		registry.merchantIDs = append(registry.merchantIDs, copied.ID)
	}
	sort.Strings(registry.merchantIDs)
	return registry, nil
}

func (registry *MerchantRegistry) Get(id string) (MerchantDefinition, bool) {
	if registry == nil {
		return MerchantDefinition{}, false
	}
	definition, ok := registry.definitions[id]
	if !ok {
		return MerchantDefinition{}, false
	}
	return copyMerchantDefinition(definition), true
}

func (registry *MerchantRegistry) All() []MerchantDefinition {
	if registry == nil {
		return []MerchantDefinition{}
	}
	definitions := make([]MerchantDefinition, 0, len(registry.merchantIDs))
	for _, id := range registry.merchantIDs {
		definition, _ := registry.Get(id)
		definitions = append(definitions, definition)
	}
	return definitions
}

func validateMerchantDefinition(definition MerchantDefinition) error {
	if err := validateIdentifier("merchant ID", definition.ID); err != nil {
		return err
	}
	if err := validateRequiredText("merchant greeting", definition.Greeting, maxDialogueTextBytes); err != nil {
		return fmt.Errorf("merchant %q: %w", definition.ID, err)
	}
	if len(definition.Items) == 0 {
		return fmt.Errorf("merchant %q must contain at least one item", definition.ID)
	}
	itemIDs := make(map[string]struct{}, len(definition.Items))
	for _, item := range definition.Items {
		if err := validateIdentifier("merchant item ID", item.ItemID); err != nil {
			return fmt.Errorf("merchant %q: %w", definition.ID, err)
		}
		if _, ok := GetItemDefinition(item.ItemID); !ok {
			return fmt.Errorf("merchant %q references unknown item %q", definition.ID, item.ItemID)
		}
		if _, exists := itemIDs[item.ItemID]; exists {
			return fmt.Errorf("merchant %q contains duplicate item %q", definition.ID, item.ItemID)
		}
		itemIDs[item.ItemID] = struct{}{}
		if item.PlayerBuyPrice == nil && item.PlayerSellPrice == nil {
			return fmt.Errorf("merchant %q item %q must define a buy or sell price", definition.ID, item.ItemID)
		}
		if item.PlayerBuyPrice != nil && *item.PlayerBuyPrice <= 0 {
			return fmt.Errorf("merchant %q item %q has invalid player buy price", definition.ID, item.ItemID)
		}
		if item.PlayerSellPrice != nil && *item.PlayerSellPrice <= 0 {
			return fmt.Errorf("merchant %q item %q has invalid player sell price", definition.ID, item.ItemID)
		}
	}
	return nil
}

func copyMerchantDefinition(definition MerchantDefinition) MerchantDefinition {
	copied := definition
	copied.Items = make([]MerchantItemDefinition, len(definition.Items))
	for index, item := range definition.Items {
		copied.Items[index] = item
		if item.PlayerBuyPrice != nil {
			value := *item.PlayerBuyPrice
			copied.Items[index].PlayerBuyPrice = &value
		}
		if item.PlayerSellPrice != nil {
			value := *item.PlayerSellPrice
			copied.Items[index].PlayerSellPrice = &value
		}
	}
	return copied
}
