package worldbundle

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"

	"nahuin/server/internal/content"
)

func buildContentRegistry(
	source contentRegistryDTO,
) (*content.Registry, error) {
	definitions := content.RegistryDefinitions{
		Items:                make([]content.ItemDefinition, len(source.Items)),
		Monsters:             make([]content.MonsterDefinition, len(source.Monsters)),
		MonsterLootTables:    make([]content.MonsterLootTableDefinition, len(source.MonsterLootTables)),
		Quests:               make([]content.QuestDefinition, len(source.Quests)),
		NPCs:                 make([]content.NPCDefinition, len(source.NPCs)),
		Dialogues:            make([]content.DialogueDefinition, len(source.Dialogues)),
		DialogueSets:         make([]content.DialogueSetDefinition, len(source.DialogueSets)),
		DialogueGroups:       make([]content.QuestDialogueGroupDefinition, len(source.QuestDialogueGroups)),
		InformationDialogues: make([]content.InformationDialogueDefinition, len(source.InformationDialogues)),
		ActionDialogues:      make([]content.ActionDialogueDefinition, len(source.ActionDialogues)),
		Merchants:            make([]content.MerchantDefinition, len(source.Merchants)),
	}

	var err error
	for index, value := range source.Items {
		definitions.Items[index], err = value.domain()
		if err != nil {
			return nil, fmt.Errorf("registry item %d: %w", index, err)
		}
	}
	for index, value := range source.Monsters {
		definitions.Monsters[index], err = value.domain()
		if err != nil {
			return nil, fmt.Errorf("registry monster %d: %w", index, err)
		}
	}
	for index, value := range source.MonsterLootTables {
		definitions.MonsterLootTables[index], err = value.domain()
		if err != nil {
			return nil, fmt.Errorf(
				"registry monster loot table %d: %w",
				index,
				err,
			)
		}
	}
	for index, value := range source.Quests {
		definitions.Quests[index], err = value.domain()
		if err != nil {
			return nil, fmt.Errorf("registry quest %d: %w", index, err)
		}
	}
	for index, value := range source.NPCs {
		definitions.NPCs[index], err = value.domain()
		if err != nil {
			return nil, fmt.Errorf("registry NPC %d: %w", index, err)
		}
	}
	for index, value := range source.Dialogues {
		definitions.Dialogues[index], err = value.domain()
		if err != nil {
			return nil, fmt.Errorf("registry dialogue %d: %w", index, err)
		}
	}
	for index, value := range source.DialogueSets {
		definitions.DialogueSets[index] = content.DialogueSetDefinition{
			ID:                  value.ID,
			QuestID:             value.QuestID,
			OfferDialogueID:     value.OfferDialogueID,
			ActiveDialogueID:    value.ActiveDialogueID,
			ReadyDialogueID:     value.ReadyDialogueID,
			CompletedDialogueID: value.CompletedDialogueID,
		}
	}
	for index, value := range source.QuestDialogueGroups {
		definitions.DialogueGroups[index] =
			content.QuestDialogueGroupDefinition{
				ID:                     value.ID,
				QuestGiverID:           value.QuestGiverID,
				LessonSetIDs:           append([]string(nil), value.LessonSetIDs...),
				OfferDialogueID:        value.OfferDialogueID,
				AllCompletedDialogueID: value.AllCompletedDialogueID,
				UnavailableDialogueID:  value.UnavailableDialogueID,
			}
	}
	for index, value := range source.InformationDialogues {
		definitions.InformationDialogues[index] = value.domain()
	}
	for index, value := range source.ActionDialogues {
		definitions.ActionDialogues[index], err = value.domain()
		if err != nil {
			return nil, fmt.Errorf(
				"registry action dialogue %d: %w",
				index,
				err,
			)
		}
	}
	for index, value := range source.Merchants {
		definitions.Merchants[index], err = value.domain()
		if err != nil {
			return nil, fmt.Errorf("registry merchant %d: %w", index, err)
		}
	}

	registry, err := content.NewRegistry(definitions)
	if err != nil {
		return nil, fmt.Errorf("construct content registry: %w", err)
	}
	return registry, nil
}

func (value npcDefinitionDTO) domain() (content.NPCDefinition, error) {
	bodyRadius, err := safeFloat(value.BodyRadius, "bodyRadius")
	if err != nil {
		return content.NPCDefinition{}, err
	}
	interactionDistance, err := safeFloat(
		value.InteractionDistance,
		"interactionDistance",
	)
	if err != nil {
		return content.NPCDefinition{}, err
	}
	return content.NPCDefinition{
		NPCID:                value.NPCID,
		Name:                 value.Name,
		BodyRadius:           bodyRadius,
		InteractionDistance:  interactionDistance,
		VisualID:             value.VisualID,
		InteractionType:      content.NPCInteractionType(value.InteractionType),
		InteractionContentID: value.InteractionContentID,
	}, nil
}

func (value itemDefinitionDTO) domain() (content.ItemDefinition, error) {
	result := content.ItemDefinition{
		ItemID:      value.ItemID,
		Name:        value.Name,
		Description: value.Description,
		ItemKind:    content.ItemKind(value.ItemKind),
	}
	if value.Equipment != nil {
		equipment, err := value.Equipment.domain()
		if err != nil {
			return content.ItemDefinition{}, err
		}
		result.Equipment = &equipment
	}
	if value.Consumable != nil {
		amount, err := safeInt(
			value.Consumable.HealthRestoreAmount,
			"healthRestoreAmount",
		)
		if err != nil {
			return content.ItemDefinition{}, err
		}
		result.Consumable = &content.ConsumableDefinition{
			HealthRestoreAmount: amount,
		}
	}
	return result, nil
}

func (value equipmentDefinitionDTO) domain() (
	content.EquipmentDefinition,
	error,
) {
	requiredLevel, err := safeInt(value.RequiredLevel, "requiredLevel")
	if err != nil {
		return content.EquipmentDefinition{}, err
	}
	attackPower, err := safeInt(
		value.AttackPowerBonus,
		"attackPowerBonus",
	)
	if err != nil {
		return content.EquipmentDefinition{}, err
	}
	defense, err := safeInt(value.DefenseBonus, "defenseBonus")
	if err != nil {
		return content.EquipmentDefinition{}, err
	}
	attackInterval, err := safeFloat(value.AttackInterval, "attackInterval")
	if err != nil {
		return content.EquipmentDefinition{}, err
	}
	attackRange, err := safeFloat(value.AttackRange, "attackRange")
	if err != nil {
		return content.EquipmentDefinition{}, err
	}
	skillBonuses, err := value.SkillBonuses.domain()
	if err != nil {
		return content.EquipmentDefinition{}, err
	}
	slots := make([]content.EquipmentSlot, len(value.AllowedSlots))
	for index, slot := range value.AllowedSlots {
		slots[index] = content.EquipmentSlot(slot)
	}
	return content.EquipmentDefinition{
		EquipmentType:    content.EquipmentType(value.EquipmentType),
		RequiredLevel:    requiredLevel,
		AllowedSlots:     slots,
		AttackPowerBonus: attackPower,
		DefenseBonus:     defense,
		AttackInterval:   attackInterval,
		AttackRange:      attackRange,
		WeaponSkillType:  content.WeaponSkillType(value.WeaponSkillType),
		SkillBonuses:     skillBonuses,
	}, nil
}

func (value skillBonusesDTO) domain() (content.SkillBonuses, error) {
	inputs := []struct {
		number json.Number
		label  string
		target *int
	}{}
	result := content.SkillBonuses{}
	inputs = append(inputs,
		struct {
			number json.Number
			label  string
			target *int
		}{value.Running, "running", &result.Running},
		struct {
			number json.Number
			label  string
			target *int
		}{value.Dodging, "dodging", &result.Dodging},
		struct {
			number json.Number
			label  string
			target *int
		}{value.Blocking, "blocking", &result.Blocking},
		struct {
			number json.Number
			label  string
			target *int
		}{value.UnarmedCombat, "unarmedCombat", &result.UnarmedCombat},
		struct {
			number json.Number
			label  string
			target *int
		}{value.AxeFighting, "axeFighting", &result.AxeFighting},
		struct {
			number json.Number
			label  string
			target *int
		}{value.SwordFighting, "swordFighting", &result.SwordFighting},
		struct {
			number json.Number
			label  string
			target *int
		}{value.ClubFighting, "clubFighting", &result.ClubFighting},
		struct {
			number json.Number
			label  string
			target *int
		}{value.DistanceFighting, "distanceFighting", &result.DistanceFighting},
		struct {
			number json.Number
			label  string
			target *int
		}{value.Shield, "shield", &result.Shield},
		struct {
			number json.Number
			label  string
			target *int
		}{value.Magic, "magic", &result.Magic},
	)
	for _, input := range inputs {
		converted, err := safeInt(input.number, input.label)
		if err != nil {
			return content.SkillBonuses{}, err
		}
		*input.target = converted
	}
	return result, nil
}

func (value monsterDefinitionDTO) domain() (
	content.MonsterDefinition,
	error,
) {
	maxHP, err := safeInt(value.MaxHP, "maxHp")
	if err != nil {
		return content.MonsterDefinition{}, err
	}
	experience, err := safeInt(value.ExperienceReward, "experienceReward")
	if err != nil {
		return content.MonsterDefinition{}, err
	}
	attackPower, err := safeInt(value.AttackPower, "attackPower")
	if err != nil {
		return content.MonsterDefinition{}, err
	}
	defense, err := safeInt(value.Defense, "defense")
	if err != nil {
		return content.MonsterDefinition{}, err
	}
	floatInputs := []struct {
		number json.Number
		label  string
		target *float64
	}{}
	stats := content.MonsterStats{
		MaxHP:                maxHP,
		ExperienceReward:     experience,
		AttackPower:          attackPower,
		Defense:              defense,
		ElementalResistances: append([]string(nil), value.ElementalResistances...),
		ElementalWeaknesses:  append([]string(nil), value.ElementalWeaknesses...),
	}
	floatInputs = append(floatInputs,
		floatTarget(value.AttackInterval, "attackInterval", &stats.AttackInterval),
		floatTarget(value.AttackRange, "attackRange", &stats.AttackRange),
		floatTarget(value.MovementSpeed, "movementSpeed", &stats.MovementSpeed),
		floatTarget(value.AggroRange, "aggroRange", &stats.AggroRange),
		floatTarget(value.ChaseRange, "chaseRange", &stats.ChaseRange),
		floatTarget(value.DodgeChance, "dodgeChance", &stats.DodgeChance),
		floatTarget(value.BlockChance, "blockChance", &stats.BlockChance),
		floatTarget(value.HPRegen, "hpRegen", &stats.HPRegen),
		floatTarget(value.ManaRegen, "manaRegen", &stats.ManaRegen),
	)
	for _, input := range floatInputs {
		converted, err := safeFloat(input.number, input.label)
		if err != nil {
			return content.MonsterDefinition{}, err
		}
		*input.target = converted
	}
	return content.MonsterDefinition{
		MonsterID: value.MonsterID,
		Stats:     stats,
	}, nil
}

func (value monsterLootTableDTO) domain() (
	content.MonsterLootTableDefinition,
	error,
) {
	result := content.MonsterLootTableDefinition{
		MonsterID: value.MonsterID,
		Entries:   make([]content.LootTableEntry, len(value.Entries)),
	}
	for index, entry := range value.Entries {
		dropChance, err := safeFloat(entry.DropChance, "dropChance")
		if err != nil {
			return content.MonsterLootTableDefinition{}, err
		}
		minQuantity, err := safeInt(entry.MinQuantity, "minQuantity")
		if err != nil {
			return content.MonsterLootTableDefinition{}, err
		}
		maxQuantity, err := safeInt(entry.MaxQuantity, "maxQuantity")
		if err != nil {
			return content.MonsterLootTableDefinition{}, err
		}
		result.Entries[index] = content.LootTableEntry{
			ItemID:      entry.ItemID,
			DropChance:  dropChance,
			MinQuantity: minQuantity,
			MaxQuantity: maxQuantity,
		}
	}
	return result, nil
}

func (value questDefinitionDTO) domain() (content.QuestDefinition, error) {
	rewardExperience, err := safeInt(
		value.RewardExperience,
		"rewardExperience",
	)
	if err != nil {
		return content.QuestDefinition{}, err
	}
	result := content.QuestDefinition{
		QuestID:                value.QuestID,
		Title:                  value.Title,
		Description:            value.Description,
		QuestGiverID:           value.QuestGiverID,
		Requirements:           make([]content.QuestRequirementDefinition, len(value.Requirements)),
		RevealItemRequirements: make([]content.QuestRevealItemRequirementDefinition, len(value.RevealItemRequirements)),
		AcceptanceItemIDs:      append([]string(nil), value.AcceptanceItemIDs...),
		RewardExperience:       rewardExperience,
		RewardItems:            make([]content.QuestItemRewardDefinition, len(value.RewardItems)),
		RewardLearnedSkill:     content.SkillID(value.RewardLearnedSkill),
	}
	for index, requirement := range value.Requirements {
		requiredCount, err := safeInt(
			requirement.RequiredCount,
			"requiredCount",
		)
		if err != nil {
			return content.QuestDefinition{}, err
		}
		result.Requirements[index] = content.QuestRequirementDefinition{
			RequirementID:   requirement.RequirementID,
			Type:            content.QuestRequirementType(requirement.Type),
			TargetID:        requirement.TargetID,
			RequiredSkillID: content.SkillID(requirement.RequiredSkillID),
			RequiredCount:   requiredCount,
			Text:            requirement.Text,
		}
	}
	for index, requirement := range value.RevealItemRequirements {
		quantity, err := safeInt(
			requirement.RequiredQuantity,
			"requiredQuantity",
		)
		if err != nil {
			return content.QuestDefinition{}, err
		}
		result.RevealItemRequirements[index] =
			content.QuestRevealItemRequirementDefinition{
				ItemID:              requirement.ItemID,
				RequiredQuantity:    quantity,
				ConsumeOnAcceptance: requirement.ConsumeOnAcceptance,
			}
	}
	for index, reward := range value.RewardItems {
		quantity, err := safeInt(reward.Quantity, "quantity")
		if err != nil {
			return content.QuestDefinition{}, err
		}
		result.RewardItems[index] = content.QuestItemRewardDefinition{
			ItemID:   reward.ItemID,
			Quantity: quantity,
		}
	}
	return result, nil
}

func (value dialogueDefinitionDTO) domain() (
	content.DialogueDefinition,
	error,
) {
	result := content.DialogueDefinition{
		ID:          value.ID,
		SpeakerName: value.SpeakerName,
		Pages:       make([]content.DialoguePageDefinition, len(value.Pages)),
	}
	for pageIndex, page := range value.Pages {
		domainPage := content.DialoguePageDefinition{
			Text:      page.Text,
			AllowBack: copyBool(page.AllowBack),
			Choices:   make([]content.DialogueChoiceDefinition, len(page.Choices)),
		}
		if page.TaskStatus != nil {
			domainPage.TaskStatus = &content.DialogueTaskStatusDefinition{
				Title:       page.TaskStatus.Title,
				Description: page.TaskStatus.Description,
			}
		}
		for choiceIndex, choice := range page.Choices {
			domainChoice := content.DialogueChoiceDefinition{
				ChoiceID: choice.ChoiceID,
				Label:    choice.Label,
			}
			if choice.Action != nil {
				success, err := optionalInt(
					choice.Action.SuccessPageIndex,
					"successPageIndex",
				)
				if err != nil {
					return content.DialogueDefinition{}, err
				}
				domainChoice.Action = &content.DialogueActionDefinition{
					Type:             choice.Action.Type,
					QuestID:          choice.Action.QuestID,
					SuccessPageIndex: success,
				}
			}
			if choice.Navigation != nil {
				next, err := safeInt(
					choice.Navigation.NextPageIndex,
					"nextPageIndex",
				)
				if err != nil {
					return content.DialogueDefinition{}, err
				}
				domainChoice.Navigation =
					&content.DialogueNavigationDefinition{
						QuestID:       choice.Navigation.QuestID,
						NextPageIndex: next,
					}
			}
			domainPage.Choices[choiceIndex] = domainChoice
		}
		result.Pages[pageIndex] = domainPage
	}
	return result, nil
}

func (value informationDialogueDTO) domain() (
	result content.InformationDialogueDefinition,
) {
	result.ID = value.ID
	result.Title = value.Title
	result.Introduction = value.Introduction
	result.Topics = make(
		[]content.InformationDialogueTopicDefinition,
		len(value.Topics),
	)
	for index, topic := range value.Topics {
		result.Topics[index] = content.InformationDialogueTopicDefinition{
			TopicID:       topic.TopicID,
			ParentTopicID: topic.ParentTopicID,
			Label:         topic.Label,
			Text:          topic.Text,
		}
	}
	return result
}

func (value actionDialogueDTO) domain() (
	content.ActionDialogueDefinition,
	error,
) {
	result := content.ActionDialogueDefinition{
		ID:          value.ID,
		SpeakerName: value.SpeakerName,
		Pages:       make([]content.ActionDialoguePageDefinition, len(value.Pages)),
	}
	for pageIndex, page := range value.Pages {
		domainPage := content.ActionDialoguePageDefinition{
			Text:      page.Text,
			AllowBack: copyBool(page.AllowBack),
			Choices:   make([]content.ActionDialogueChoiceDefinition, len(page.Choices)),
		}
		for choiceIndex, choice := range page.Choices {
			domainChoice := content.ActionDialogueChoiceDefinition{
				ChoiceID:           choice.ChoiceID,
				Label:              choice.Label,
				ClosesConversation: choice.ClosesConversation,
			}
			if choice.Action != nil {
				success, err := optionalInt(
					choice.Action.SuccessPageIndex,
					"successPageIndex",
				)
				if err != nil {
					return content.ActionDialogueDefinition{}, err
				}
				domainChoice.Action =
					&content.ActionDialogueActionDefinition{
						ActionID:         content.NPCActionID(choice.Action.ActionID),
						SuccessPageIndex: success,
					}
			}
			if choice.Navigation != nil {
				next, err := safeInt(
					choice.Navigation.NextPageIndex,
					"nextPageIndex",
				)
				if err != nil {
					return content.ActionDialogueDefinition{}, err
				}
				domainChoice.Navigation =
					&content.ActionDialogueNavigationDefinition{
						NextPageIndex: next,
					}
			}
			domainPage.Choices[choiceIndex] = domainChoice
		}
		result.Pages[pageIndex] = domainPage
	}
	return result, nil
}

func (value merchantDTO) domain() (content.MerchantDefinition, error) {
	result := content.MerchantDefinition{
		ID:       value.ID,
		Greeting: value.Greeting,
		Items:    make([]content.MerchantItemDefinition, len(value.Items)),
	}
	for index, item := range value.Items {
		buyPrice, err := optionalInt(item.PlayerBuyPrice, "playerBuyPrice")
		if err != nil {
			return content.MerchantDefinition{}, err
		}
		sellPrice, err := optionalInt(
			item.PlayerSellPrice,
			"playerSellPrice",
		)
		if err != nil {
			return content.MerchantDefinition{}, err
		}
		result.Items[index] = content.MerchantItemDefinition{
			ItemID:          item.ItemID,
			PlayerBuyPrice:  buyPrice,
			PlayerSellPrice: sellPrice,
		}
	}
	return result, nil
}

func safeFloat(number json.Number, label string) (float64, error) {
	value, err := strconv.ParseFloat(string(number), 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return 0, fmt.Errorf("%s must be a finite number", label)
	}
	return value, nil
}

func optionalInt(number *json.Number, label string) (*int, error) {
	if number == nil {
		return nil, nil
	}
	value, err := safeInt(*number, label)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func copyBool(value *bool) *bool {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func floatTarget(
	number json.Number,
	label string,
	target *float64,
) struct {
	number json.Number
	label  string
	target *float64
} {
	return struct {
		number json.Number
		label  string
		target *float64
	}{number: number, label: label, target: target}
}
