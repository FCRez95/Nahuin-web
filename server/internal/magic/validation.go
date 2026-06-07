package magic

import "fmt"

func ValidateSpellPath(path SpellPath, characterMagic CharacterMagicState, graph CompatibilityGraph) error {
	if path.Element == "" {
		return fmt.Errorf("spell path is missing elemental crystal mark")
	}
	if path.Specialization == "" {
		return fmt.Errorf("spell path is missing specialization mark")
	}
	if path.ExtraEffect != "" && path.Aim == "" {
		return fmt.Errorf("extra effect marks require an aim mark")
	}

	if !IsElementalCrystalMark(path.Element) {
		return fmt.Errorf("unknown elemental crystal mark: %s", path.Element)
	}
	if !IsSpecializationMark(path.Specialization) {
		return fmt.Errorf("unknown specialization mark: %s", path.Specialization)
	}
	if path.Aim != "" && !IsAimMark(path.Aim) {
		return fmt.Errorf("unknown aim mark: %s", path.Aim)
	}
	if path.ExtraEffect != "" && !IsExtraEffectMark(path.ExtraEffect) {
		return fmt.Errorf("unknown extra effect mark: %s", path.ExtraEffect)
	}

	if !characterMagic.OwnsElement(path.Element) {
		return fmt.Errorf("character does not own elemental crystal mark: %s", path.Element)
	}

	magicPath, ok := characterMagic.PathFor(path.Element, path.Specialization)
	if !ok {
		return fmt.Errorf("specialization %s is not bound to elemental crystal mark %s", path.Specialization, path.Element)
	}

	if magicPath.Depth < path.RequiredTier() {
		return fmt.Errorf("path %s > %s has depth %d, needs depth %d", path.Element, path.Specialization, magicPath.Depth, path.RequiredTier())
	}

	if !graph.AllowsElementSpecialization(path.Element, path.Specialization) {
		return fmt.Errorf("elemental crystal mark %s is not compatible with specialization %s", path.Element, path.Specialization)
	}

	if path.Aim != "" {
		if !graph.AllowsAim(path.Element, path.Specialization, path.Aim) {
			return fmt.Errorf("aim mark %s is not compatible with %s > %s", path.Aim, path.Element, path.Specialization)
		}
		if !characterMagic.KnowsMark(MarkCategoryAim, path.Aim) {
			return fmt.Errorf("character has not learned aim mark %s", path.Aim)
		}
	}

	if path.ExtraEffect != "" {
		if !graph.AllowsExtraEffect(path.Element, path.Specialization, path.Aim, path.ExtraEffect) {
			return fmt.Errorf("extra effect mark %s is not compatible with %s > %s > %s", path.ExtraEffect, path.Element, path.Specialization, path.Aim)
		}
		if !characterMagic.KnowsMark(MarkCategoryExtraEffect, path.ExtraEffect) {
			return fmt.Errorf("character has not learned extra effect mark %s", path.ExtraEffect)
		}
	}

	if override, ok := graph.OverrideFor(path); ok && override == PathOverrideDeny {
		return fmt.Errorf("spell path is denied by path override")
	}

	return nil
}
