package world

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
)

func TestPerformNPCActionHealsOnlyMissingHP(t *testing.T) {
	now := time.Unix(100, 0)
	player := npcActionTestPlayer()
	player.CurrentHP = 17
	player.CurrentMana = 23
	player.SelectedTargetID = "monster"
	player.NextSpellCastUnix = 999
	player.PreparedSpell = &magic.PreparedSpell{SpellID: "prepared"}
	player.ActiveEffects = []PlayerStatusEffect{{
		EffectType: PlayerStatusEffectBuff, ElementMarkID: "buff", ExpiresAtUnix: now.Add(time.Minute).UnixMilli(),
		DefensePercent: 20,
	}}
	player.Quests = []character.QuestProgress{{
		QuestID: "quest", Status: character.QuestStatusActive,
		Requirements: []character.QuestRequirementProgress{{RequirementID: "one", CurrentCount: 1}},
	}}
	state, registry := npcActionTestState(t, player)

	before := copyRuntimePlayer(player)
	maxHP := PlayerFinalBattleStats(player, registry.Items(), now.UnixMilli()).MaxHP
	result, err := state.PerformNPCAction(
		player.PlayerID, content.NPCIDRookGuardHealer, content.NPCActionIDHeal, registry, now,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.PlayerID != player.PlayerID || result.ZoneID != player.ZoneID ||
		result.NPCID != content.NPCIDRookGuardHealer || result.ActionID != content.NPCActionIDHeal ||
		result.Healing == nil || result.Healing.Amount != maxHP-before.CurrentHP ||
		result.Healing.CurrentHP != maxHP || result.Healing.MaxHP != maxHP ||
		!result.PublishSelf || result.PublishPublic ||
		result.RealtimeFacts.Player.CurrentHP != maxHP ||
		result.MutationTimeUnix != now.UnixMilli() {
		t.Fatalf("unexpected healing result: %+v", result)
	}
	after, _ := state.PlayerCopy(player.PlayerID)
	if after.CurrentHP != maxHP {
		t.Fatalf("CurrentHP = %d, want %d", after.CurrentHP, maxHP)
	}
	before.CurrentHP = maxHP
	before.persistenceRevision = after.persistenceRevision
	before.persistedRevision = after.persistedRevision
	before.persistenceDirtySince = after.persistenceDirtySince
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("healing changed unrelated player state:\nafter:  %+v\nbefore: %+v", after, before)
	}
}

func TestPerformNPCActionFullAndAboveMaximumAreNonReducingSuccesses(t *testing.T) {
	for _, offset := range []int{0, 15} {
		t.Run(map[bool]string{true: "full", false: "above"}[offset == 0], func(t *testing.T) {
			player := npcActionTestPlayer()
			state, registry := npcActionTestState(t, player)
			maxHP := PlayerFinalBattleStats(player, registry.Items(), 0).MaxHP
			player.CurrentHP = maxHP + offset

			result, err := state.PerformNPCAction(
				player.PlayerID, content.NPCIDRookGuardHealer, content.NPCActionIDHeal,
				registry, time.Unix(0, 0),
			)
			if err != nil {
				t.Fatal(err)
			}
			if result.Healing == nil || result.Healing.Amount != 0 ||
				result.Healing.CurrentHP != maxHP+offset || result.Healing.MaxHP != maxHP ||
				result.PublishSelf || result.PublishPublic {
				t.Fatalf("unexpected capped result: %+v", result)
			}
			after, _ := state.PlayerCopy(player.PlayerID)
			if after.CurrentHP != maxHP+offset {
				t.Fatalf("healing reduced above-maximum HP: %+v", after)
			}
		})
	}
}

func TestPerformNPCActionRevalidatesEveryAuthorityBoundaryWithoutMutation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*State, *content.Registry, *RuntimePlayer) (*content.Registry, string, content.NPCActionID)
		wantErr error
	}{
		{
			name: "missing registry",
			mutate: func(_ *State, _ *content.Registry, _ *RuntimePlayer) (*content.Registry, string, content.NPCActionID) {
				return nil, content.NPCIDRookGuardHealer, content.NPCActionIDHeal
			},
			wantErr: ErrNPCActionRegistryUnavailable,
		},
		{
			name: "missing player",
			mutate: func(state *State, registry *content.Registry, player *RuntimePlayer) (*content.Registry, string, content.NPCActionID) {
				delete(state.Players, player.PlayerID)
				return registry, content.NPCIDRookGuardHealer, content.NPCActionIDHeal
			},
			wantErr: ErrNPCActionPlayerNotFound,
		},
		{
			name: "missing runtime NPC",
			mutate: func(state *State, registry *content.Registry, _ *RuntimePlayer) (*content.Registry, string, content.NPCActionID) {
				delete(state.NPCs, content.NPCIDRookGuardHealer)
				return registry, content.NPCIDRookGuardHealer, content.NPCActionIDHeal
			},
			wantErr: ErrNPCActionNPCNotFound,
		},
		{
			name: "wrong interaction type",
			mutate: func(state *State, registry *content.Registry, _ *RuntimePlayer) (*content.Registry, string, content.NPCActionID) {
				state.NPCs[content.NPCIDRookGuardCrys] = state.NPCs[content.NPCIDRookGuardHealer]
				state.NPCs[content.NPCIDRookGuardCrys].NPCID = content.NPCIDRookGuardCrys
				return registry, content.NPCIDRookGuardCrys, content.NPCActionIDHeal
			},
			wantErr: ErrNPCActionUnavailable,
		},
		{
			name: "unknown action",
			mutate: func(_ *State, registry *content.Registry, _ *RuntimePlayer) (*content.Registry, string, content.NPCActionID) {
				return registry, content.NPCIDRookGuardHealer, "unknown"
			},
			wantErr: ErrNPCActionUnavailable,
		},
		{
			name: "wrong zone",
			mutate: func(_ *State, registry *content.Registry, player *RuntimePlayer) (*content.Registry, string, content.NPCActionID) {
				player.ZoneID = ZoneRookGuard1
				return registry, content.NPCIDRookGuardHealer, content.NPCActionIDHeal
			},
			wantErr: ErrNPCActionWrongZone,
		},
		{
			name: "just out of range",
			mutate: func(_ *State, registry *content.Registry, player *RuntimePlayer) (*content.Registry, string, content.NPCActionID) {
				player.Position = Position{X: 10, Y: 8.999}
				return registry, content.NPCIDRookGuardHealer, content.NPCActionIDHeal
			},
			wantErr: ErrNPCActionOutOfRange,
		},
		{
			name: "dead",
			mutate: func(_ *State, registry *content.Registry, player *RuntimePlayer) (*content.Registry, string, content.NPCActionID) {
				player.CurrentHP = 0
				return registry, content.NPCIDRookGuardHealer, content.NPCActionIDHeal
			},
			wantErr: ErrNPCActionPlayerDead,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			player := npcActionTestPlayer()
			state, registry := npcActionTestState(t, player)
			registry, npcID, actionID := test.mutate(state, registry, player)
			var before RuntimePlayer
			if current := state.Players[player.PlayerID]; current != nil {
				before = copyRuntimePlayer(current)
			}
			_, err := state.PerformNPCAction(player.PlayerID, npcID, actionID, registry, time.Now())
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if current := state.Players[player.PlayerID]; current != nil {
				after := copyRuntimePlayer(current)
				if !reflect.DeepEqual(after, before) {
					t.Fatalf("failure mutated player:\nafter:  %+v\nbefore: %+v", after, before)
				}
			}
		})
	}
}

func TestPerformNPCActionAcceptsExactInteractionRange(t *testing.T) {
	player := npcActionTestPlayer()
	player.Position = Position{X: 10, Y: 9}
	state, registry := npcActionTestState(t, player)
	if _, err := state.PerformNPCAction(
		player.PlayerID, content.NPCIDRookGuardHealer, content.NPCActionIDHeal, registry, time.Now(),
	); err != nil {
		t.Fatalf("exactly one unit must succeed: %v", err)
	}
}

func npcActionTestPlayer() *RuntimePlayer {
	return &RuntimePlayer{
		PlayerID: "player", Name: "Player", ZoneID: ZoneRookGuard2,
		Position: Position{X: 10, Y: 9.5}, CurrentHP: 50, CurrentMana: 50,
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
		Magic:          magic.NewBootstrapCharacterMagic(),
	}
}

func npcActionTestState(t *testing.T, player *RuntimePlayer) (*State, *content.Registry) {
	t.Helper()
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	state.Players[player.PlayerID] = player
	state.NPCs[content.NPCIDRookGuardHealer] = &RuntimeNPC{
		NPCID: content.NPCIDRookGuardHealer, ZoneID: ZoneRookGuard2,
		Position: Position{X: 10, Y: 10}, BodyRadius: 0.35,
	}
	return state, registry
}
