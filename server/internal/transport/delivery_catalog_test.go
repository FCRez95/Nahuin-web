package transport

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestDeliveryCatalogClassifiesOptimizedMessages(t *testing.T) {
	t.Parallel()

	revision := world.EntityRevision(7)
	player := protocol.PublicPlayerState{
		Revision: revision,
		PlayerID: "player-1",
		ZoneID:   "zone-1",
	}
	loot := protocol.LootContainerSnapshot{
		Revision:    revision,
		ContainerID: "loot-1",
		ZoneID:      "zone-1",
		Items:       []protocol.LootItemSnapshot{},
	}
	tests := []struct {
		name       string
		message    any
		intent     deliveryIntent
		class      deliveryClass
		lifecycle  bool
		projection projectionKind
	}{
		{
			name: "self player state",
			message: protocol.SelfPlayerStateMessage{
				Type: "self_player_state",
				Payload: protocol.SelfPlayerState{
					Revision:      revision,
					PlayerID:      "player-1",
					ZoneID:        "zone-1",
					ActiveEffects: []protocol.SelfPlayerEffect{},
				},
			},
			class: deliveryLatestState,
		},
		{
			name: "public player state",
			message: protocol.PublicPlayerStateMessage{
				Type:    "player_state",
				Payload: player,
			},
			class: deliveryLatestState,
		},
		{
			name: "player joined",
			message: protocol.PlayerStateMessage{
				Type:    "player_joined",
				Payload: player,
			},
			class:     deliveryOrdered,
			lifecycle: true,
		},
		{
			name: "loot update",
			message: protocol.LootContainerUpdatedMessage{
				Type:    "loot_container_updated",
				Payload: loot,
			},
			class: deliveryLatestState,
		},
		{
			name: "loot spawn",
			message: protocol.LootContainerSpawnedMessage{
				Type:    "loot_container_spawned",
				Payload: loot,
			},
			class:     deliveryOrdered,
			lifecycle: true,
		},
		{
			name:    "private refresh",
			message: protocol.BuildCharacterRefreshRequiredMessage(),
			class:   deliveryLatestState,
		},
		{
			name: "presentation",
			message: protocol.AttackResultMessage{
				Type: "attack_result",
			},
			class: deliveryEphemeral,
		},
		{
			name: "unknown ordered fallback",
			message: protocol.Message{
				Type: "future_server_control",
			},
			class: deliveryOrdered,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			prepared, err := prepareDelivery(
				test.message,
				test.intent,
				DefaultDeliveryConfig(),
			)
			if err != nil {
				t.Fatalf("prepareDelivery() returned error: %v", err)
			}
			if prepared.Class != test.class {
				t.Fatalf("class = %v, want %v", prepared.Class, test.class)
			}
			if prepared.Lifecycle != test.lifecycle {
				t.Fatalf(
					"lifecycle = %t, want %t",
					prepared.Lifecycle,
					test.lifecycle,
				)
			}
			if len(prepared.Projections) != 1 {
				t.Fatalf(
					"projection count = %d, want 1",
					len(prepared.Projections),
				)
			}
			if test.class == deliveryEphemeral &&
				prepared.TTL != 750*time.Millisecond {
				t.Fatalf("ephemeral TTL = %v, want 750ms", prepared.TTL)
			}
		})
	}
}

func TestDeliveryCatalogSplitsOrdinaryMonsterStateAndKeepsLifecycleWhole(
	t *testing.T,
) {
	t.Parallel()

	message := protocol.MonsterStateMessage{
		Type: "monster_state",
		Payload: protocol.MonsterStatePayload{
			Monsters: []protocol.AuthoritativeMonsterState{
				{
					Revision:      11,
					MonsterID:     "monster-a",
					ZoneID:        "zone-1",
					ActiveEffects: []protocol.VisibleMonsterEffect{},
				},
				{
					Revision:      12,
					MonsterID:     "monster-b",
					ZoneID:        "zone-1",
					ActiveEffects: []protocol.VisibleMonsterEffect{},
				},
			},
		},
	}

	prepared, err := prepareDelivery(
		message,
		deliveryIntentDefault,
		DefaultDeliveryConfig(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if prepared.Class != deliveryLatestState ||
		len(prepared.Projections) != 2 {
		t.Fatalf("ordinary monster delivery = %#v", prepared)
	}
	for index, projection := range prepared.Projections {
		if projection.Kind != projectionMonsterFragment {
			t.Fatalf("projection %d kind = %v", index, projection.Kind)
		}
		if projection.LogicalBytes <= len(projection.Payload) {
			t.Fatalf(
				"projection %d logical bytes = %d, want envelope-inclusive charge",
				index,
				projection.LogicalBytes,
			)
		}
	}

	message.Payload.Monsters = message.Payload.Monsters[:1]
	lifecycle, err := prepareDelivery(
		message,
		deliveryIntentMonsterLifecycle,
		DefaultDeliveryConfig(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if lifecycle.Class != deliveryOrdered ||
		!lifecycle.Lifecycle ||
		len(lifecycle.Projections) != 1 ||
		lifecycle.Projections[0].Kind != projectionFullFrame {
		t.Fatalf("monster lifecycle delivery = %#v", lifecycle)
	}
}

func TestDeliveryCatalogRejectsMalformedOptimizedMessages(t *testing.T) {
	t.Parallel()

	valid := protocol.PublicPlayerStateMessage{
		Type: "player_state",
		Payload: protocol.PublicPlayerState{
			Revision: 1,
			PlayerID: "player-1",
			ZoneID:   "zone-1",
		},
	}
	tests := []struct {
		name    string
		message any
	}{
		{
			name: "wrong wire discriminator",
			message: protocol.PublicPlayerStateMessage{
				Type:    "player_joined",
				Payload: valid.Payload,
			},
		},
		{
			name: "wrong concrete player struct",
			message: protocol.PlayerStateMessage{
				Type:    "player_state",
				Payload: valid.Payload,
			},
		},
		{
			name: "empty identifier",
			message: protocol.PublicPlayerStateMessage{
				Type: "player_state",
				Payload: protocol.PublicPlayerState{
					Revision: 1,
					ZoneID:   "zone-1",
				},
			},
		},
		{
			name: "empty zone",
			message: protocol.PublicPlayerStateMessage{
				Type: "player_state",
				Payload: protocol.PublicPlayerState{
					Revision: 1,
					PlayerID: "player-1",
				},
			},
		},
		{
			name: "zero revision",
			message: protocol.PublicPlayerStateMessage{
				Type: "player_state",
				Payload: protocol.PublicPlayerState{
					PlayerID: "player-1",
					ZoneID:   "zone-1",
				},
			},
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			_, err := prepareDelivery(
				test.message,
				deliveryIntentDefault,
				DefaultDeliveryConfig(),
			)
			if !errors.Is(err, ErrDeliveryPreparation) {
				t.Fatalf(
					"prepareDelivery() error = %v, want ErrDeliveryPreparation",
					err,
				)
			}
		})
	}
}

func TestMonsterStateAssemblyIsWireCompatibleAndBounded(t *testing.T) {
	t.Parallel()

	states := []protocol.AuthoritativeMonsterState{
		{
			Revision:      21,
			MonsterID:     "monster-a",
			ZoneID:        "zone-1",
			ActiveEffects: []protocol.VisibleMonsterEffect{},
		},
		{
			Revision:      22,
			MonsterID:     "monster-b",
			ZoneID:        "zone-1",
			ActiveEffects: []protocol.VisibleMonsterEffect{},
		},
	}
	fragments := make([][]byte, 0, len(states))
	for _, state := range states {
		fragment, err := json.Marshal(state)
		if err != nil {
			t.Fatal(err)
		}
		fragments = append(fragments, fragment)
	}

	got, err := assembleMonsterState(fragments, 64, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(protocol.MonsterStateMessage{
		Type: "monster_state",
		Payload: protocol.MonsterStatePayload{
			Monsters: states,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("assembled frame = %s, want %s", got, want)
	}

	if _, err := assembleMonsterState(nil, 64, 1<<20); !errors.Is(
		err,
		ErrMonsterStateSelectionEmpty,
	) {
		t.Fatalf("empty selection error = %v", err)
	}
	if _, err := assembleMonsterState(fragments, 1, 1<<20); !errors.Is(
		err,
		ErrMonsterStateSelectionTooLarge,
	) {
		t.Fatalf("entry limit error = %v", err)
	}
	if _, err := assembleMonsterState([][]byte{[]byte("{")}, 64, 1<<20); !errors.Is(
		err,
		ErrMonsterStateFragmentInvalid,
	) {
		t.Fatalf("malformed fragment error = %v", err)
	}
	if _, err := assembleMonsterState(fragments, 64, len(got)-1); !errors.Is(
		err,
		ErrMonsterStateFrameTooLarge,
	) {
		t.Fatalf("byte limit error = %v", err)
	}
}
