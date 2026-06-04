package magic

type SpellBuildRequest struct {
	PlayerID    string
	Marks       []MarkID
	ManaCharged int
	MagicLevel  int
}

type SpellBuildResult struct {
	PreparedSpell PreparedSpell
}
