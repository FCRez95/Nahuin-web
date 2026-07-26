package content

const (
	NPCIDRookGuardShopKeeper      = "rookguard_shop_keeper"
	MerchantIDRookGuardShopKeeper = "rookguard_shop_keeper_merchant"
)

func merchantContent() contentDefinitions {
	price := func(value int) *int {
		copied := value
		return &copied
	}
	item := func(itemID string) MerchantItemDefinition {
		return MerchantItemDefinition{
			ItemID:          itemID,
			PlayerBuyPrice:  price(1),
			PlayerSellPrice: price(1),
		}
	}
	return contentDefinitions{
		npcs: []NPCDefinition{{
			NPCID:                NPCIDRookGuardShopKeeper,
			Name:                 "Shop Keeper",
			BodyRadius:           0.35,
			InteractionDistance:  1,
			VisualID:             NPCIDRookGuardShopKeeper,
			InteractionType:      NPCInteractionTypeMerchant,
			InteractionContentID: MerchantIDRookGuardShopKeeper,
		}},
		merchants: []MerchantDefinition{{
			ID:       MerchantIDRookGuardShopKeeper,
			Greeting: "Buy what you need, or sell what you no longer need.",
			Items: []MerchantItemDefinition{
				item("cloth_hood"),
				item("cloth_tunic"),
				item("cloth_pants"),
				item("cloth_boots"),
				item("training_sword"),
				item("training_axe"),
				item("battle_axe"),
				item("training_club"),
				item("training_spear"),
				item("wooden_shield"),
				item("weak_health_potion"),
			},
		}},
	}
}
