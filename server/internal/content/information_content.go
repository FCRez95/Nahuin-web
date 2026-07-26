package content

const (
	NPCIDRookGuardCrys                 = "rookguard_crys"
	InformationDialogueIDRookGuardCrys = "rookguard_crys_information"
)

func informationContent() contentDefinitions {
	crys := NPCDefinition{
		NPCID:                NPCIDRookGuardCrys,
		Name:                 "Crys",
		BodyRadius:           0.35,
		InteractionDistance:  1,
		VisualID:             NPCIDRookGuardCrys,
		InteractionType:      NPCInteractionTypeInformationDialogue,
		InteractionContentID: InformationDialogueIDRookGuardCrys,
	}
	information := InformationDialogueDefinition{
		ID:           InformationDialogueIDRookGuardCrys,
		Title:        "Crys, the Zone Guide",
		Introduction: "I am Crys, a humanoid construct shaped by the RookGuard Gateway Crystal to represent the people you will meet beyond this trial. Ask me about this simulated world and the systems an adventurer must understand.",
		Topics: []InformationDialogueTopicDefinition{
			{TopicID: "rookguard_gateway_crystal", Label: "The Gateway Crystal", Text: "The RookGuard Gateway Crystal creates this trial, gives you its main quests, records your readiness, and judges when you may advance. Return to the central Crystal whenever a quest asks you to report your progress."},
			{TopicID: "people_and_services", Label: "People and services", Text: "The village's instructors teach physical skills through quests, the Healer restores the health of living adventurers, and the Shop Keeper buys and sells equipment and potions for coins. Speak with each one to learn what service or lesson they provide. As the trial expands, the Crystal may simulate scouts and other people who represent roles found in the outside world."},
			{TopicID: "hunting_areas", Label: "Hunting areas", Text: "This chamber is only the beginning. The Crystal will reveal controlled hunting grounds as your trials advance. Those areas will let you practice targeting, combat, survival, and collecting loot without entering the outside world."},
			{TopicID: "skills", Label: "Skills", Text: "Skills must be learned before practice can improve them. Instructors teach physical skills through quests. Once learned, related actions grant skill experience. Quest progress is saved when you use save-and-leave."},
			{TopicID: "shops_and_equipment", Label: "Shops and items", Text: "The Shop Keeper in the north-east village hut buys and sells equipment and potions. Sell loot to earn coins, then spend those coins on any item in the current catalog. Open the Menu's Items tab to inspect your inventory and coin balance."},
			{
				TopicID: "learning_skills", ParentTopicID: "skills", Label: "Learning skills",
				Text: "Some skills are innate and do not need an instructor. Unarmed Combat is learned the first time an unarmed attack deals damage, and that hit also grants its first 5 skill experience. The skills taught by the current instructors remain unlearned until you complete the matching lesson.",
			},
			{
				TopicID: "melee_weapons_instructor", ParentTopicID: "skills", Label: "Melee Weapons Instructor",
				Text: "Teaches Axe Fighting, Sword Fighting, and Club Fighting, one lesson at a time, and provides the matching basic weapon when a lesson is accepted.",
			},
			{
				TopicID: "ranged_weapons_instructor", ParentTopicID: "skills", Label: "Ranged Weapons Instructor",
				Text: "Teaches Distance Fighting and provides a basic distance weapon when its lesson is accepted.",
			},
			{
				TopicID: "support_skills_instructor", ParentTopicID: "skills", Label: "Essencial Skills Instructor",
				Text: "Teaches Running and Shield. Running improves through distance after learning. Once learned, Shield is passively active at all times to reduce connected-hit damage.",
			},
			{
				TopicID: "effective_combat_instructor", ParentTopicID: "skills", Label: "Effective Combat Instructor",
				Text: "Teaches Blocking and Dodging. Blocking stops an attack; Dodging avoids it. Both differ from Shield, which reduces damage after connection.",
			},
		},
	}
	return contentDefinitions{
		npcs:                 []NPCDefinition{crys},
		informationDialogues: []InformationDialogueDefinition{information},
	}
}
