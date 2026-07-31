package content

// These identifiers are engine contracts used by transitional gameplay
// systems and persisted character state. Their definitions live exclusively
// in the installed World Bundle.
const (
	ItemIDDualCoin = "dual_coin"

	NPCIDRookGuardGatewayCrystal                = "rookguard_gateway_crystal"
	NPCIDRookGuardCrys                          = "rookguard_crys"
	NPCIDRookGuardMeleeWeaponsInstructor        = "rookguard_melee_weapons_instructor"
	NPCIDRookGuardRangedWeaponsInstructor       = "rookguard_ranged_weapons_instructor"
	NPCIDRookGuardSupportSkillsInstructor       = "rookguard_support_skills_instructor"
	NPCIDRookGuardEffectiveCombatInstructor     = "rookguard_effective_combat_instructor"
	NPCIDRookGuardDualWieldingInstructor        = "rookguard_dual_wielding_instructor"
	NPCIDRookGuardDualWieldingInstructorBrother = "rookguard_dual_wielding_instructor_brother"
	NPCIDRookGuardHealer                        = "rookguard_healer"
	NPCIDRookGuardShopKeeper                    = "rookguard_shop_keeper"

	QuestIDRookGuardFirstStepsBeyondStone      = "rookguard_first_steps_beyond_stone"
	QuestIDRookGuardAxeFightingInitiation      = "rookguard_axe_fighting_initiation"
	QuestIDRookGuardSwordFightingInitiation    = "rookguard_sword_fighting_initiation"
	QuestIDRookGuardClubFightingInitiation     = "rookguard_club_fighting_initiation"
	QuestIDRookGuardDistanceFightingInitiation = "rookguard_distance_fighting_initiation"
	QuestIDRookGuardRunningInitiation          = "rookguard_running_initiation"
	QuestIDRookGuardShieldInitiation           = "rookguard_shield_initiation"
	QuestIDRookGuardBlockingInitiation         = "rookguard_blocking_initiation"
	QuestIDRookGuardDodgingInitiation          = "rookguard_dodging_initiation"
	QuestIDRookGuardBrothersErrand             = "rookguard_brothers_errand"
	QuestIDRookGuardDualWieldingInitiation     = "rookguard_dual_wielding_initiation"

	QuestTargetIDRookGuardCrys                          = NPCIDRookGuardCrys
	QuestRequirementIDSpeakWithCrys                     = "speak_with_crys"
	QuestRequirementIDReturnToGatewayCrystal            = "return_to_gateway_crystal"
	QuestRequirementIDSpeakWithCrysForInstructorBrother = "speak_with_crys_for_instructor_brother"
	QuestRequirementIDReturnToInstructorBrother         = "return_to_dual_wielding_instructor_brother"
	QuestRequirementIDSpeakWithMeleeForDualWielding     = "speak_with_melee_weapons_instructor_for_dual_wielding"
	QuestRequirementIDReturnToDualWieldingInstructor    = "return_to_dual_wielding_instructor"

	DialogueSetIDRookGuardGatewayCrystal = "rookguard_gateway_crystal_dialogues"
	DialogueIDRookGuardGatewayOffer      = "rookguard_gateway_crystal_offer"
	DialogueIDRookGuardGatewayActive     = "rookguard_gateway_crystal_active"
	DialogueIDRookGuardGatewayReady      = "rookguard_gateway_crystal_ready_to_turn_in"
	DialogueIDRookGuardGatewayCompleted  = "rookguard_gateway_crystal_completed"

	InformationDialogueIDRookGuardCrys = "rookguard_crys_information"
	ActionDialogueIDRookGuardHealer    = "rookguard_healer_dialogue"
	MerchantIDRookGuardShopKeeper      = "rookguard_shop_keeper_merchant"

	DialogueGroupIDRookGuardMeleeWeaponsInstructor    = "rookguard_melee_weapons_instructor_dialogues"
	DialogueGroupIDRookGuardRangedWeaponsInstructor   = "rookguard_ranged_weapons_instructor_dialogues"
	DialogueGroupIDRookGuardSupportSkillsInstructor   = "rookguard_support_skills_instructor_dialogues"
	DialogueGroupIDRookGuardEffectiveCombatInstructor = "rookguard_effective_combat_instructor_dialogues"

	DialogueSetIDRookGuardDualWieldingInstructorBrother   = "rookguard_dual_wielding_instructor_brother_dialogues"
	DialogueSetIDRookGuardDualWieldingInstructor          = "rookguard_dual_wielding_instructor_dialogues"
	DialogueGroupIDRookGuardDualWieldingInstructorBrother = DialogueSetIDRookGuardDualWieldingInstructorBrother
	DialogueGroupIDRookGuardDualWieldingInstructor        = DialogueSetIDRookGuardDualWieldingInstructor

	DialogueIDRookGuardInstructorBrotherOffer     = "rookguard_brothers_errand_offer"
	DialogueIDRookGuardInstructorBrotherActive    = "rookguard_brothers_errand_active"
	DialogueIDRookGuardInstructorBrotherReady     = "rookguard_brothers_errand_ready_to_turn_in"
	DialogueIDRookGuardInstructorBrotherCompleted = "rookguard_brothers_errand_completed"

	DialogueIDRookGuardDualWieldingUnavailable = "rookguard_dual_wielding_instructor_unavailable"
	DialogueIDRookGuardDualWieldingOffer       = "rookguard_dual_wielding_initiation_offer"
	DialogueIDRookGuardDualWieldingActive      = "rookguard_dual_wielding_initiation_active"
	DialogueIDRookGuardDualWieldingReady       = "rookguard_dual_wielding_initiation_ready_to_turn_in"
	DialogueIDRookGuardDualWieldingCompleted   = "rookguard_dual_wielding_initiation_completed"
)
