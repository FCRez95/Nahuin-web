package content

type NPCActionID string

const NPCActionIDHeal NPCActionID = "heal"

func (id NPCActionID) Valid() bool {
	return id == NPCActionIDHeal
}
