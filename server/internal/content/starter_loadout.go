package content

func NewStarterEquipment() PlayerEquipment {
	return PlayerEquipment{
		Head:     "cloth_hood",
		Chest:    "cloth_tunic",
		Legs:     "cloth_pants",
		Feet:     "cloth_boots",
		MainHand: "training_axe",
		OffHand:  "wooden_shield",
	}
}
