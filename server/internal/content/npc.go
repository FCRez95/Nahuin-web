package content

import (
	"fmt"
	"math"
	"sort"
)

type NPCDefinition struct {
	NPCID                string
	Name                 string
	BodyRadius           float64
	InteractionDistance  float64
	VisualID             string
	InteractionType      NPCInteractionType
	InteractionContentID string
}

type NPCInteractionType string

const (
	NPCInteractionTypeQuestDialogue       NPCInteractionType = "quest_dialogue"
	NPCInteractionTypeActionDialogue      NPCInteractionType = "action_dialogue"
	NPCInteractionTypeInformationDialogue NPCInteractionType = "information_dialogue"
	NPCInteractionTypeMerchant            NPCInteractionType = "merchant"
)

func (interactionType NPCInteractionType) valid() bool {
	return interactionType == NPCInteractionTypeQuestDialogue ||
		interactionType == NPCInteractionTypeActionDialogue ||
		interactionType == NPCInteractionTypeInformationDialogue ||
		interactionType == NPCInteractionTypeMerchant
}

type NPCRegistry struct {
	definitions map[string]NPCDefinition
	npcIDs      []string
}

func NewNPCRegistry(definitions []NPCDefinition) (*NPCRegistry, error) {
	registry := &NPCRegistry{
		definitions: make(map[string]NPCDefinition, len(definitions)),
		npcIDs:      make([]string, 0, len(definitions)),
	}
	for _, definition := range definitions {
		if err := validateNPCDefinition(definition); err != nil {
			return nil, err
		}
		if _, exists := registry.definitions[definition.NPCID]; exists {
			return nil, fmt.Errorf("duplicate NPC ID %q", definition.NPCID)
		}
		registry.definitions[definition.NPCID] = definition
		registry.npcIDs = append(registry.npcIDs, definition.NPCID)
	}
	sort.Strings(registry.npcIDs)
	return registry, nil
}

func (registry *NPCRegistry) Get(npcID string) (NPCDefinition, bool) {
	if registry == nil {
		return NPCDefinition{}, false
	}
	definition, ok := registry.definitions[npcID]
	return definition, ok
}

func (registry *NPCRegistry) All() []NPCDefinition {
	if registry == nil {
		return []NPCDefinition{}
	}
	definitions := make([]NPCDefinition, 0, len(registry.npcIDs))
	for _, npcID := range registry.npcIDs {
		definitions = append(definitions, registry.definitions[npcID])
	}
	return definitions
}

func validateNPCDefinition(definition NPCDefinition) error {
	if err := validateIdentifier("NPC ID", definition.NPCID); err != nil {
		return err
	}
	if err := validateRequiredText("NPC name", definition.Name, maxShortContentBytes); err != nil {
		return fmt.Errorf("NPC %q: %w", definition.NPCID, err)
	}
	if !positiveFinite(definition.BodyRadius) {
		return fmt.Errorf("NPC %q has invalid body radius", definition.NPCID)
	}
	if !positiveFinite(definition.InteractionDistance) {
		return fmt.Errorf("NPC %q has invalid interaction distance", definition.NPCID)
	}
	if err := validateIdentifier("NPC visual ID", definition.VisualID); err != nil {
		return fmt.Errorf("NPC %q: %w", definition.NPCID, err)
	}
	if !definition.InteractionType.valid() {
		return fmt.Errorf("NPC %q has invalid interaction type %q", definition.NPCID, definition.InteractionType)
	}
	if err := validateIdentifier("NPC interaction content ID", definition.InteractionContentID); err != nil {
		return fmt.Errorf("NPC %q: %w", definition.NPCID, err)
	}
	return nil
}

func positiveFinite(value float64) bool {
	return value > 0 && !math.IsInf(value, 0) && !math.IsNaN(value)
}
