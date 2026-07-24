package content

func crysInformationWithInstructorSkills(definition InformationDialogueDefinition) InformationDialogueDefinition {
	definition = copyInformationDialogueDefinition(definition)
	for index := range definition.Topics {
		if definition.Topics[index].TopicID == "skills" {
			definition.Topics[index].Text = "Skills must be learned before practice can improve them. Instructors teach physical skills through quests. Once learned, related actions grant skill experience. Quest progress is saved when you use save-and-leave."
		}
	}
	definition.Topics = append(definition.Topics,
		InformationDialogueTopicDefinition{
			TopicID: "learning_skills", ParentTopicID: "skills", Label: "Learning skills",
			Text: "Some skills are innate and do not need an instructor. Unarmed Combat is learned the first time an unarmed attack deals damage, and that hit also grants its first 5 skill experience. The skills taught by the current instructors remain unlearned until you complete the matching lesson.",
		},
		InformationDialogueTopicDefinition{
			TopicID: "melee_weapons_instructor", ParentTopicID: "skills", Label: "Melee Weapons Instructor",
			Text: "Teaches Axe Fighting, Sword Fighting, and Club Fighting, one lesson at a time, and provides the matching basic weapon when a lesson is accepted.",
		},
		InformationDialogueTopicDefinition{
			TopicID: "ranged_weapons_instructor", ParentTopicID: "skills", Label: "Ranged Weapons Instructor",
			Text: "Teaches Distance Fighting and provides a basic distance weapon when its lesson is accepted.",
		},
		InformationDialogueTopicDefinition{
			TopicID: "support_skills_instructor", ParentTopicID: "skills", Label: "Essencial Skills Instructor",
			Text: "Teaches Running and Shield. Running improves through distance after learning. Once learned, Shield is passively active at all times to reduce connected-hit damage.",
		},
		InformationDialogueTopicDefinition{
			TopicID: "effective_combat_instructor", ParentTopicID: "skills", Label: "Effective Combat Instructor",
			Text: "Teaches Blocking and Dodging. Blocking stops an attack; Dodging avoids it. Both differ from Shield, which reduces damage after connection.",
		},
	)
	return definition
}
