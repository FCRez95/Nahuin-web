import { describe, expect, it, vi } from "vitest";
import type {
  LocalPlayerState,
  SpellCastSucceededMessage,
  SpellCreatedMessage,
  SpellCreationFailedMessage
} from "../../shared/types";
import { MagicController } from "./MagicController";

describe("MagicController private result isolation", () => {
  it("updates prepared-spell UI without changing replicated player state", () => {
    const player: LocalPlayerState = {
      revision: 1,
      playerId: "player",
      name: "Player",
      zoneId: "zone_1",
      position: { x: 1, y: 1 },
      level: 1,
      currentHp: 70,
      maxHp: 100,
      currentMana: 25,
      maxMana: 100,
      movementSpeedBasis: 1,
      activeEffects: []
    };
    const before = structuredClone(player);
    const setPreparedSpell = vi.fn();
    const controller = new MagicController({
      shell: {
        bindMagicActions: vi.fn(),
        setMagicState: vi.fn(),
        setPreparedSpell
      } as never,
      connection: {} as never,
      scene: {} as never,
      getPlayer: () => player,
      getSelectedTargetId: () => undefined,
      loadCharacterSummary: vi.fn()
    });
    const created: SpellCreatedMessage = {
      type: "spell_created",
      payload: {
        playerId: "player",
        spellId: "spell",
        displayName: "Spell",
        templateId: "damage",
        path: { element: "fire", specialization: "damage" },
        aimType: "target",
        manaCost: 10,
        range: 5,
        cooldown: 2,
        damageMin: 2,
        damageMax: 4,
        nextSpellCastUnix: 0
      }
    };
    const failed: SpellCreationFailedMessage = {
      type: "spell_creation_failed",
      payload: { playerId: "player", reason: "invalid path" }
    };
    const succeeded: SpellCastSucceededMessage = {
      type: "spell_cast_succeeded",
      payload: { playerId: "player", spellId: "spell", nextSpellCastUnix: 123 }
    };

    controller.applySpellCreated(created);
    controller.applySpellCreationFailed(failed);
    controller.applySpellCreated(created);
    controller.applySpellCastSucceeded(succeeded);

    expect(player).toEqual(before);
    expect(setPreparedSpell).toHaveBeenLastCalledWith(undefined, undefined);
  });
});
