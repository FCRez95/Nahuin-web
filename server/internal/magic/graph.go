package magic

type CompatibilityGraph struct {
	ElementToSpecializations map[MarkID][]MarkID
	ElementToAims            map[MarkID][]MarkID
	SpecializationToAims     map[MarkID][]MarkID
	ElementToExtraEffects    map[MarkID][]MarkID
	SpecializationToEffects  map[MarkID][]MarkID
	AimToExtraEffects        map[MarkID][]MarkID
	PathOverrides            []PathOverride
}

type PathOverrideRule string

const (
	PathOverrideAllow PathOverrideRule = "allow"
	PathOverrideDeny  PathOverrideRule = "deny"
)

type PathOverride struct {
	Path SpellPath
	Rule PathOverrideRule
}

var DefaultCompatibilityGraph = CompatibilityGraph{
	ElementToSpecializations: map[MarkID][]MarkID{
		MarkFire:  {MarkAttack, MarkBuff, MarkMobility, MarkUtility},
		MarkAir:   {MarkAttack, MarkBuff, MarkMobility, MarkUtility},
		MarkEarth: {MarkAttack, MarkBuff, MarkMobility, MarkUtility},
		MarkWater: {MarkAttack, MarkBuff, MarkHeal, MarkUtility},
	},
	ElementToAims: map[MarkID][]MarkID{
		MarkFire:  {MarkSelectedTarget, MarkProjectile, MarkLine, MarkCone, MarkArea, MarkGroundPoint, MarkSelf, MarkStripe},
		MarkAir:   {MarkSelectedTarget, MarkProjectile, MarkLine, MarkCone, MarkArea, MarkGroundPoint, MarkSelf, MarkStripe},
		MarkEarth: {MarkSelectedTarget, MarkProjectile, MarkLine, MarkCone, MarkArea, MarkGroundPoint, MarkSelf, MarkStripe},
		MarkWater: {MarkSelectedTarget, MarkProjectile, MarkLine, MarkCone, MarkArea, MarkGroundPoint, MarkSelf, MarkStripe},
	},
	SpecializationToAims: map[MarkID][]MarkID{
		MarkAttack:   {MarkSelectedTarget, MarkProjectile, MarkLine, MarkCone, MarkArea, MarkGroundPoint, MarkSelf, MarkStripe},
		MarkBuff:     {MarkArea, MarkGroundPoint, MarkSelf},
		MarkMobility: {MarkLine, MarkGroundPoint},
		MarkHeal:     {MarkSelf, MarkArea, MarkGroundPoint},
	},
	ElementToExtraEffects: map[MarkID][]MarkID{
		MarkFire:  {MarkBurn, MarkPush, MarkLingering, MarkChain, MarkDuration, MarkEnhance},
		MarkAir:   {MarkPull, MarkPush, MarkPierce, MarkChain, MarkDuration, MarkEnhance},
		MarkEarth: {MarkRoot, MarkPush, MarkLingering, MarkSlow, MarkDuration, MarkEnhance},
		MarkWater: {MarkPull, MarkPush, MarkPierce, MarkChain, MarkSlow, MarkLingering, MarkRegenerate, MarkDuration, MarkEnhance},
	},
	SpecializationToEffects: map[MarkID][]MarkID{
		MarkAttack:   {MarkBurn, MarkPush, MarkPull, MarkRoot, MarkSlow, MarkPierce, MarkLingering, MarkChain},
		MarkBuff:     {MarkRegenerate, MarkDuration, MarkEnhance},
		MarkMobility: {MarkPush, MarkEnhance},
		MarkHeal:     {MarkEnhance, MarkRegenerate, MarkChain},
	},
	AimToExtraEffects: map[MarkID][]MarkID{
		MarkSelectedTarget: {MarkBurn, MarkPush, MarkPull, MarkRoot, MarkSlow, MarkPierce, MarkChain},
		MarkSelf:           {MarkDuration, MarkEnhance, MarkRegenerate},
		MarkProjectile:     {MarkBurn, MarkPush, MarkPull, MarkRoot, MarkSlow, MarkPierce, MarkChain},
		MarkLine:           {MarkPush, MarkPull, MarkRoot, MarkSlow, MarkLingering},
		MarkCone:           {MarkBurn, MarkPush, MarkPull, MarkRoot, MarkSlow, MarkLingering},
		MarkArea:           {MarkPush, MarkPull, MarkRoot, MarkSlow, MarkLingering, MarkRegenerate},
		MarkStripe:         {MarkRoot, MarkSlow, MarkLingering},
		MarkGroundPoint:    {MarkBurn, MarkRoot, MarkSlow, MarkLingering, MarkEnhance, MarkDuration, MarkChain, MarkRegenerate},
	},
	PathOverrides: []PathOverride{},
}

func (graph CompatibilityGraph) AllowsElementSpecialization(element MarkID, specialization MarkID) bool {
	return markExistsInList(specialization, graph.ElementToSpecializations[element])
}

func (graph CompatibilityGraph) AllowsAim(element MarkID, specialization MarkID, aim MarkID) bool {
	return markExistsInList(aim, graph.ElementToAims[element]) &&
		markExistsInList(aim, graph.SpecializationToAims[specialization])
}

func (graph CompatibilityGraph) AllowsExtraEffect(
	element MarkID,
	specialization MarkID,
	aim MarkID,
	extraEffect MarkID,
) bool {
	return markExistsInList(extraEffect, graph.ElementToExtraEffects[element]) &&
		markExistsInList(extraEffect, graph.SpecializationToEffects[specialization]) &&
		markExistsInList(extraEffect, graph.AimToExtraEffects[aim])
}

func (graph CompatibilityGraph) OverrideFor(path SpellPath) (PathOverrideRule, bool) {
	for _, override := range graph.PathOverrides {
		if override.Path == path {
			return override.Rule, true
		}
	}
	return "", false
}

func markExistsInList(markID MarkID, marks []MarkID) bool {
	for _, mark := range marks {
		if mark == markID {
			return true
		}
	}
	return false
}
