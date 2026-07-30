import { describe, expect, it, vi } from "vitest";
import type {
  AttackResultMessage,
  MonsterAttackResultMessage,
  SpellResultMessage
} from "../../shared/types";
import { BattleController } from "./BattleController";

describe("BattleController presentation isolation", () => {
  it("renders every combat and spell variant without mutating replicated state", () => {
    const authoritative = {
      player: { playerId: "player", currentHp: 70, currentMana: 30, position: { x: 1, y: 1 } },
      players: [{ playerId: "other", alive: true, position: { x: 2, y: 1 } }],
      monsters: [{ monsterId: "monster", currentHp: 8, state: "alive", position: { x: 3, y: 1 } }],
      loot: [{ containerId: "loot", items: [{ instanceId: "item" }] }],
      targetId: "monster",
      selection: { kind: "monster", id: "monster" }
    };
    const before = structuredClone(authoritative);
    const showFloatingText = vi.fn();
    const controller = new BattleController({
      scene: { showFloatingText }
    });

    const attacks: AttackResultMessage[] = [
      {
        type: "attack_result",
        payload: {
          attackerId: "player",
          targetId: "monster",
          attackerPosition: { x: 1, y: 1 },
          targetPosition: { x: 3, y: 1 },
          outcome: "hit",
          damage: 3,
          attackHand: "main_hand"
        }
      },
      {
        type: "attack_result",
        payload: {
          attackerId: "player",
          targetId: "monster",
          attackerPosition: { x: 1, y: 1 },
          targetPosition: { x: 3, y: 1 },
          outcome: "dodged",
          damage: 0,
          attackHand: "off_hand"
        }
      }
    ];
    const monsterAttacks: MonsterAttackResultMessage[] = [
      {
        type: "monster_attack_result",
        payload: {
          monsterId: "monster",
          playerId: "player",
          monsterPosition: { x: 3, y: 1 },
          playerPosition: { x: 1, y: 1 },
          outcome: "blocked",
          damage: 0
        }
      },
      {
        type: "monster_attack_result",
        payload: {
          monsterId: "monster",
          playerId: "player",
          monsterPosition: { x: 3, y: 1 },
          playerPosition: { x: 1, y: 1 },
          outcome: "killed",
          damage: 70
        }
      }
    ];
    const spellKinds: SpellResultMessage["payload"]["eventKind"][] = [
      "damage",
      "healing",
      "effect_applied",
      "buff_applied",
      "effect_tick",
      "backlash"
    ];

    attacks.forEach((message) => controller.applyAttackResult(message));
    monsterAttacks.forEach((message) => controller.applyMonsterAttackResult(message));
    spellKinds.forEach((eventKind) => controller.applySpellResult({
      type: "spell_result",
      payload: {
        eventKind,
        sourceId: "player",
        sourceKind: "player",
        targetId: eventKind === "healing" || eventKind === "buff_applied" || eventKind === "backlash"
          ? "player"
          : "monster",
        targetKind: eventKind === "healing" || eventKind === "buff_applied" || eventKind === "backlash"
          ? "player"
          : "monster",
        sourcePosition: { x: 1, y: 1 },
        targetPosition: { x: 9, y: 7 },
        elementMarkId: "fire",
        effectType: "burn",
        amount: 4,
        killed: eventKind === "backlash"
      }
    }));

    expect(authoritative).toEqual(before);
    expect(showFloatingText).toHaveBeenCalledTimes(10);
  });

  it.each(["presentation-first", "state-first"] as const)(
    "does not depend on %s delivery ordering",
    (order) => {
      const state = { monsterHp: 10 };
      const showFloatingText = vi.fn();
      const controller = new BattleController({
        scene: { showFloatingText }
      });
      const presentation: SpellResultMessage = {
        type: "spell_result",
        payload: {
          eventKind: "damage",
          sourceId: "player",
          sourceKind: "player",
          targetId: "monster",
          targetKind: "monster",
          sourcePosition: { x: 1, y: 1 },
          targetPosition: { x: 6, y: 4 },
          amount: 6
        }
      };
      const applyState = () => {
        state.monsterHp = 4;
      };
      const applyPresentation = () => controller.applySpellResult(presentation);

      if (order === "presentation-first") {
        applyPresentation();
        applyState();
      } else {
        applyState();
        applyPresentation();
      }

      expect(state.monsterHp).toBe(4);
      expect(showFloatingText).toHaveBeenCalledWith({ x: 6, y: 4 }, "6", expect.any(Number));
    }
  );
});
