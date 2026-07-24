package content

import (
	"fmt"
	"sort"
	"strings"
)

const maxInformationDialogueTopics = 16

type InformationDialogueTopicDefinition struct {
	TopicID       string
	ParentTopicID string
	Label         string
	Text          string
}

type InformationDialogueDefinition struct {
	ID           string
	Title        string
	Introduction string
	Topics       []InformationDialogueTopicDefinition
}

type InformationDialogueRegistry struct {
	definitions map[string]InformationDialogueDefinition
	ids         []string
}

func NewInformationDialogueRegistry(definitions []InformationDialogueDefinition) (*InformationDialogueRegistry, error) {
	registry := &InformationDialogueRegistry{
		definitions: make(map[string]InformationDialogueDefinition, len(definitions)),
		ids:         make([]string, 0, len(definitions)),
	}
	for _, definition := range definitions {
		if err := validateInformationDialogueDefinition(definition); err != nil {
			return nil, err
		}
		if _, exists := registry.definitions[definition.ID]; exists {
			return nil, fmt.Errorf("duplicate information dialogue ID %q", definition.ID)
		}
		definition = copyInformationDialogueDefinition(definition)
		registry.definitions[definition.ID] = definition
		registry.ids = append(registry.ids, definition.ID)
	}
	sort.Strings(registry.ids)
	return registry, nil
}

func (registry *InformationDialogueRegistry) Get(id string) (InformationDialogueDefinition, bool) {
	if registry == nil {
		return InformationDialogueDefinition{}, false
	}
	definition, ok := registry.definitions[id]
	if !ok {
		return InformationDialogueDefinition{}, false
	}
	return copyInformationDialogueDefinition(definition), true
}

func (registry *InformationDialogueRegistry) All() []InformationDialogueDefinition {
	if registry == nil {
		return []InformationDialogueDefinition{}
	}
	definitions := make([]InformationDialogueDefinition, 0, len(registry.ids))
	for _, id := range registry.ids {
		definition, _ := registry.Get(id)
		definitions = append(definitions, definition)
	}
	return definitions
}

func validateInformationDialogueDefinition(definition InformationDialogueDefinition) error {
	if err := validateIdentifier("information dialogue ID", definition.ID); err != nil {
		return err
	}
	if err := validateRequiredText("information dialogue title", definition.Title, maxShortContentBytes); err != nil {
		return fmt.Errorf("information dialogue %q: %w", definition.ID, err)
	}
	if err := validateRequiredText("information dialogue introduction", definition.Introduction, maxDialogueTextBytes); err != nil {
		return fmt.Errorf("information dialogue %q: %w", definition.ID, err)
	}
	if hasInformationPlaceholder(definition.Title) || hasInformationPlaceholder(definition.Introduction) {
		return fmt.Errorf("information dialogue %q contains unsupported placeholder syntax", definition.ID)
	}
	if len(definition.Topics) == 0 || len(definition.Topics) > maxInformationDialogueTopics {
		return fmt.Errorf("information dialogue %q must contain between 1 and %d topics", definition.ID, maxInformationDialogueTopics)
	}
	topicIDs := make(map[string]InformationDialogueTopicDefinition, len(definition.Topics))
	for index, topic := range definition.Topics {
		if err := validateIdentifier("information topic ID", topic.TopicID); err != nil {
			return fmt.Errorf("information dialogue %q topic %d: %w", definition.ID, index, err)
		}
		if _, exists := topicIDs[topic.TopicID]; exists {
			return fmt.Errorf("information dialogue %q has duplicate topic ID %q", definition.ID, topic.TopicID)
		}
		if topic.ParentTopicID != "" {
			if err := validateIdentifier("information parent topic ID", topic.ParentTopicID); err != nil {
				return fmt.Errorf("information dialogue %q topic %q: %w", definition.ID, topic.TopicID, err)
			}
			parent, exists := topicIDs[topic.ParentTopicID]
			if !exists {
				return fmt.Errorf("information dialogue %q topic %q parent %q must be an earlier topic", definition.ID, topic.TopicID, topic.ParentTopicID)
			}
			if parent.ParentTopicID != "" {
				return fmt.Errorf("information dialogue %q topic %q exceeds one hierarchy level", definition.ID, topic.TopicID)
			}
		}
		topicIDs[topic.TopicID] = topic
		if err := validateRequiredText("information topic label", topic.Label, maxShortContentBytes); err != nil {
			return fmt.Errorf("information dialogue %q topic %q: %w", definition.ID, topic.TopicID, err)
		}
		if err := validateRequiredText("information topic text", topic.Text, maxDialogueTextBytes); err != nil {
			return fmt.Errorf("information dialogue %q topic %q: %w", definition.ID, topic.TopicID, err)
		}
		if hasInformationPlaceholder(topic.Label) || hasInformationPlaceholder(topic.Text) {
			return fmt.Errorf("information dialogue %q topic %q contains unsupported placeholder syntax", definition.ID, topic.TopicID)
		}
	}
	return nil
}

func copyInformationDialogueDefinition(definition InformationDialogueDefinition) InformationDialogueDefinition {
	definition.Topics = append([]InformationDialogueTopicDefinition(nil), definition.Topics...)
	return definition
}

func hasInformationPlaceholder(value string) bool {
	return strings.Contains(value, "{{") || strings.Contains(value, "}}")
}
