package transport

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestCombatAndSpellPresentationReachOnlyExactZone(t *testing.T) {
	state := world.NewState()
	actor := normalizedTestPlayer("actor", "zone_1", world.Position{X: 1, Y: 1})
	victim := normalizedTestPlayer("victim", "zone_1", world.Position{X: 2, Y: 1})
	observer := normalizedTestPlayer("observer", "zone_1", world.Position{X: 3, Y: 1})
	outOfZone := normalizedTestPlayer("out", world.ZoneRookGuard2, world.Position{X: 1, Y: 1})
	for _, player := range []*world.RuntimePlayer{actor, victim, observer, outOfZone} {
		state.AddOrUpdatePlayer(player)
	}
	server := newTestServerWithState(t, state)
	actorClient := activeM3RouteClient(t, server, actor.PlayerID, actor.ZoneID)
	victimClient := activeM3RouteClient(t, server, victim.PlayerID, victim.ZoneID)
	observerClient := activeM3RouteClient(t, server, observer.PlayerID, observer.ZoneID)
	outClient := activeM3RouteClient(t, server, outOfZone.PlayerID, outOfZone.ZoneID)

	presentations := []any{
		protocol.AttackResultMessage{Type: "attack_result", Payload: protocol.AttackResultPayload{
			AttackerID: "actor", TargetID: "monster", Outcome: "hit", Damage: 3,
			AttackHand: content.EquipmentSlotMainHand,
		}},
		protocol.MonsterAttackResultMessage{Type: "monster_attack_result", Payload: protocol.MonsterAttackResultPayload{
			MonsterID: "monster", PlayerID: "victim", Outcome: "dodged",
		}},
		protocol.MonsterAttackResultMessage{Type: "monster_attack_result", Payload: protocol.MonsterAttackResultPayload{
			MonsterID: "monster", PlayerID: "victim", Outcome: "blocked",
		}},
	}
	for _, eventKind := range []string{
		"damage", "healing", "effect_applied", "buff_applied", "effect_tick", "backlash",
	} {
		presentations = append(presentations, protocol.BuildSpellResultMessage(
			protocol.SpellResultPayload{
				EventKind:  eventKind,
				TargetID:   "monster",
				TargetKind: "monster",
				Amount:     2,
			},
		))
	}

	for _, presentation := range presentations {
		server.broadcastJSONToZoneAlreadyHeld("zone_1", presentation)
	}
	for _, client := range []*Client{actorClient, victimClient, observerClient} {
		if got := len(queuedPayloads(t, client)); got != len(presentations) {
			t.Fatalf("same-zone presentation count = %d, want %d", got, len(presentations))
		}
	}
	if got := queuedPayloads(t, outClient); len(got) != 0 {
		t.Fatalf("out-of-zone route received presentation: %s", got)
	}
}

func TestCombatPlayerProjectionUsesSelfAndObserverAudiences(t *testing.T) {
	state := world.NewState()
	actor := normalizedTestPlayer("actor", "zone_1", world.Position{X: 1, Y: 1})
	observer := normalizedTestPlayer("observer", "zone_1", world.Position{X: 2, Y: 1})
	outOfZone := normalizedTestPlayer("out", world.ZoneRookGuard2, world.Position{X: 1, Y: 1})
	for _, player := range []*world.RuntimePlayer{actor, observer, outOfZone} {
		state.AddOrUpdatePlayer(player)
	}
	server := newTestServerWithState(t, state)
	actorClient := activeM3RouteClient(t, server, actor.PlayerID, actor.ZoneID)
	observerClient := activeM3RouteClient(t, server, observer.PlayerID, observer.ZoneID)
	outClient := activeM3RouteClient(t, server, outOfZone.PlayerID, outOfZone.ZoneID)

	facts := world.PlayerRealtimeFactsAt(*actor, server.Content.Items(), time.Now().UnixMilli())
	server.publishPlayerRealtimeAlreadyHeld(facts, true, true)

	assertOnlyMessageType(t, actorClient, "self_player_state")
	assertOnlyMessageType(t, observerClient, "player_state")
	if got := queuedPayloads(t, outClient); len(got) != 0 {
		t.Fatalf("out-of-zone route received player projection: %s", got)
	}
}

func TestPreparedHealCastSplitsPrivateCompletionStateAndZonePresentation(t *testing.T) {
	state := world.NewState()
	actor := normalizedTestPlayer("actor", "zone_1", world.Position{X: 1, Y: 1})
	actor.CurrentHP = 50
	observer := normalizedTestPlayer("observer", "zone_1", world.Position{X: 2, Y: 1})
	outOfZone := normalizedTestPlayer("out", world.ZoneRookGuard2, world.Position{X: 1, Y: 1})
	for _, player := range []*world.RuntimePlayer{actor, observer, outOfZone} {
		state.AddOrUpdatePlayer(player)
	}
	if !state.PreparePlayerSpell(actor.PlayerID, magic.PreparedSpell{
		SpellID:         "heal",
		DisplayName:     "Heal",
		TemplateID:      magic.SpellTemplateHeal,
		HealingMin:      10,
		HealingMax:      10,
		CooldownSeconds: 1,
	}) {
		t.Fatal("could not prepare heal")
	}
	server := newTestServerWithState(t, state)
	actorClient := activeM3RouteClient(t, server, actor.PlayerID, actor.ZoneID)
	observerClient := activeM3RouteClient(t, server, observer.PlayerID, observer.ZoneID)
	outClient := activeM3RouteClient(t, server, outOfZone.PlayerID, outOfZone.ZoneID)

	server.handleCastSpell(context.Background(), actorClient, json.RawMessage(`{}`))

	if got := messageTypes(t, actorClient); !equalStrings(
		got,
		[]string{
			"spell_cast_succeeded",
			"self_player_state",
			"character_refresh_required",
			"spell_result",
		},
	) {
		t.Fatalf("caster messages = %v", got)
	}
	assertOnlyMessageType(t, observerClient, "spell_result")
	if got := queuedPayloads(t, outClient); len(got) != 0 {
		t.Fatalf("out-of-zone route received spell cast: %s", got)
	}
}

func TestBacklashPublishesStateAndPresentationWithoutPrivateFailureFields(t *testing.T) {
	state := world.NewState()
	actor := normalizedTestPlayer("actor", "zone_1", world.Position{X: 1, Y: 1})
	observer := normalizedTestPlayer("observer", "zone_1", world.Position{X: 2, Y: 1})
	outOfZone := normalizedTestPlayer("out", world.ZoneRookGuard2, world.Position{X: 1, Y: 1})
	for _, player := range []*world.RuntimePlayer{actor, observer, outOfZone} {
		state.AddOrUpdatePlayer(player)
	}
	server := newTestServerWithState(t, state)
	actorClient := activeM3RouteClient(t, server, actor.PlayerID, actor.ZoneID)
	observerClient := activeM3RouteClient(t, server, observer.PlayerID, observer.ZoneID)
	outClient := activeM3RouteClient(t, server, outOfZone.PlayerID, outOfZone.ZoneID)
	actor.CurrentHP = 0
	facts := world.PlayerRealtimeFactsAt(*actor, server.Content.Items(), 123)

	server.publishSpellCreationFailureAlreadyHeld(world.SpellCreationFailureResult{
		PlayerFound:      true,
		ZoneID:           actor.ZoneID,
		RealtimeFacts:    facts,
		HasRealtimeFacts: true,
		PublishPublic:    true,
		AppliedDamage:    10,
		PlayerKilled:     true,
	}, actor.PlayerID)

	actorMessages := queuedPayloads(t, actorClient)
	observerMessages := queuedPayloads(t, observerClient)
	if len(actorMessages) != 3 || len(observerMessages) != 2 {
		t.Fatalf("backlash delivery actor=%d observer=%d", len(actorMessages), len(observerMessages))
	}
	for _, encoded := range append(actorMessages, observerMessages...) {
		var envelope struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(encoded, &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Type != "spell_result" {
			continue
		}
		for _, forbidden := range []string{"reason", "currentMana", "nextSpellCastUnix"} {
			if jsonContainsField(string(encoded), forbidden) {
				t.Fatalf("backlash zone delivery exposed %q: %s", forbidden, encoded)
			}
		}
	}
	if got := queuedPayloads(t, outClient); len(got) != 0 {
		t.Fatalf("out-of-zone route received backlash: %s", got)
	}
}

func activeM3RouteClient(
	t *testing.T,
	server *Server,
	playerID string,
	zoneID string,
) *Client {
	client := registerQueuedRouteClient(t, server, playerID, OutboxLimits{
		MaxEntries:    32,
		MaxBytes:      32 * 1024,
		MaxFrameBytes: 8 * 1024,
		MaxAge:        time.Minute,
	})
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = zoneID
	client.routeGeneration = 1
	server.clientsMu.Unlock()
	return client
}

func assertOnlyMessageType(t *testing.T, client *Client, want string) {
	t.Helper()
	got := queuedPayloads(t, client)
	if len(got) != 1 {
		t.Fatalf("message count = %d, want 1", len(got))
	}
	var envelope struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(got[0], &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Type != want {
		t.Fatalf("message type = %q, want %q", envelope.Type, want)
	}
}

func messageTypes(t *testing.T, client *Client) []string {
	t.Helper()
	payloads := queuedPayloads(t, client)
	types := make([]string, 0, len(payloads))
	for _, payload := range payloads {
		var envelope struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(payload, &envelope); err != nil {
			t.Fatal(err)
		}
		types = append(types, envelope.Type)
	}
	return types
}

func equalStrings(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
