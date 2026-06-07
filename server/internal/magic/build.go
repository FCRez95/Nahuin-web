package magic

type SpellBuildRequest struct {
	PlayerID    string
	Path        SpellPath
	ManaCharged int
	MagicLevel  int
}

type SpellBuildResult struct {
	PreparedSpell PreparedSpell
}
