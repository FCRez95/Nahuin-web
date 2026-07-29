import type {
  AttackResultMessage,
  MonsterAttackResultMessage,
  SpellResultMessage,
  Vec2
} from "../../shared/types";
import type { GameScene } from "../scene/GameScene";

export type BattleControllerOptions = {
  scene: Pick<GameScene, "showFloatingText">;
};

const SPELL_DAMAGE_COLOR_BY_ELEMENT: Record<string, number> = {
  fire: 0xef4444,
  water: 0x38bdf8,
  earth: 0x92400e,
  air: 0x9ca3af
};

const DEFAULT_SPELL_DAMAGE_COLOR = 0xc4b5fd;
const SPELL_HEALING_COLOR = 0x22c55e;

export class BattleController {
  constructor(private readonly options: BattleControllerOptions) {}

  applyAttackResult(message: AttackResultMessage) {
    const payload = message.payload;
    if (payload.outcome === "dodged" || payload.outcome === "blocked") {
      this.showAt(
        payload.targetPosition,
        payload.outcome === "dodged" ? "DODGED" : "BLOCKED",
        0xfacc15
      );
      return;
    }

    this.showAt(payload.targetPosition, String(payload.damage), 0xffedd5);
  }

  applyMonsterAttackResult(message: MonsterAttackResultMessage) {
    const payload = message.payload;
    if (payload.outcome === "dodged" || payload.outcome === "blocked") {
      this.options.scene.showFloatingText(
        payload.playerPosition,
        payload.outcome === "dodged" ? "DODGED" : "BLOCKED",
        0x93c5fd
      );
      return;
    }

    this.options.scene.showFloatingText(
      payload.playerPosition,
      String(payload.damage),
      0xfca5a5
    );
  }

  applySpellResult(message: SpellResultMessage) {
    const payload = message.payload;
    switch (payload.eventKind) {
      case "healing":
        this.showAt(
          payload.targetPosition,
          `+${payload.amount ?? 0}`,
          SPELL_HEALING_COLOR
        );
        return;
      case "buff_applied":
        this.showAt(
          payload.targetPosition,
          "BUFF",
          spellDamageColor(payload.elementMarkId)
        );
        return;
      case "effect_applied":
        this.showAt(
          payload.targetPosition,
          (payload.effectType ?? "EFFECT").replaceAll("_", " ").toUpperCase(),
          spellDamageColor(payload.elementMarkId)
        );
        return;
      case "backlash":
        this.showAt(payload.targetPosition, String(payload.amount ?? 0), 0xfca5a5);
        return;
      case "damage":
      case "effect_tick":
        this.showAt(
          payload.targetPosition,
          String(payload.amount ?? 0),
          spellDamageColor(payload.elementMarkId)
        );
        return;
    }
  }

  private showAt(position: Vec2 | undefined, text: string, color: number) {
    if (!position) {
      return;
    }

    this.options.scene.showFloatingText(position, text, color);
  }
}

function spellDamageColor(elementMarkId: string | undefined) {
  if (!elementMarkId) {
    return DEFAULT_SPELL_DAMAGE_COLOR;
  }

  return SPELL_DAMAGE_COLOR_BY_ELEMENT[elementMarkId] ?? DEFAULT_SPELL_DAMAGE_COLOR;
}
