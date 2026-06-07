import type {
  AttackResultMessage,
  MonsterAttackResultMessage,
  SpellResultMessage,
  Vec2
} from "../../shared/types";
import type { GameScene } from "../scene/GameScene";
import type { TargetController } from "../targeting/TargetController";
import type { GameShell } from "../ui/GameShell";

export type BattleControllerOptions = {
  scene: GameScene;
  shell: GameShell;
  targetController: TargetController;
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
    if (!payload.accepted) {
      this.options.shell.setStatus(payload.reason ?? "Attack rejected", "error");
      return;
    }

    const target = this.options.scene.monsterById(payload.targetId);
    const targetPosition = target?.targetPosition;

    if (payload.dodged || payload.blocked) {
      this.showAt(targetPosition, payload.dodged ? "DODGED" : "BLOCKED", 0xfacc15);
      return;
    }

    const updatedTarget = this.options.scene.updateMonsterHealth(
      payload.targetId,
      payload.monsterCurrentHp,
      payload.monsterMaxHp
    );
    this.showAt(targetPosition ?? updatedTarget?.targetPosition, String(payload.damage), 0xffedd5);

    if (payload.killed) {
      this.options.scene.removeMonster(payload.targetId);
      this.options.targetController.handleMonsterRemoved(payload.targetId);
      return;
    }

    this.options.targetController.syncWithScene();
  }

  applyMonsterAttackResult(message: MonsterAttackResultMessage) {
    const payload = message.payload;
    const player = this.options.scene.playerSnapshot();
    if (!player || payload.playerId !== player.playerId) {
      const remotePlayer = this.options.scene.updateRemotePlayerVitals(
        payload.playerId,
        payload.playerCurrentHp,
        payload.playerMaxHp
      );
      if (remotePlayer && !payload.dodged && !payload.blocked) {
        this.options.scene.showFloatingText(remotePlayer.position, String(payload.damage), 0xfca5a5);
      }
      return;
    }

    if (payload.dodged || payload.blocked) {
      this.options.scene.showFloatingText(
        player.position,
        payload.dodged ? "DODGED" : "BLOCKED",
        0x93c5fd
      );
      return;
    }

    const updatedPlayer = this.options.scene.updatePlayerVitals(
      payload.playerCurrentHp,
      payload.playerMaxHp
    );
    if (!updatedPlayer) {
      return;
    }

    this.options.shell.setPlayer(updatedPlayer);
    this.options.scene.showFloatingText(updatedPlayer.position, String(payload.damage), 0xfca5a5);
  }

  applySpellResult(message: SpellResultMessage) {
    const payload = message.payload;

    if (payload.playerCurrentHp !== undefined && payload.playerMaxHp !== undefined) {
      this.applySpellHealResult(message);
      return;
    }

    if (payload.playerActiveEffects) {
      this.applySpellBuffResult(message);
      return;
    }

    const target = this.options.scene.monsterById(payload.targetId);
    const targetPosition = target?.targetPosition;

    const updatedTarget = this.options.scene.updateMonsterHealth(
      payload.targetId,
      payload.monsterCurrentHp,
      payload.monsterMaxHp
    );
    this.showAt(
      targetPosition ?? updatedTarget?.targetPosition,
      String(payload.damage),
      spellDamageColor(payload.elementMarkId)
    );

    if (payload.killed) {
      this.options.scene.removeMonster(payload.targetId);
      this.options.targetController.handleMonsterRemoved(payload.targetId);
      return;
    }

    this.options.targetController.syncWithScene();
  }

  private applySpellHealResult(message: SpellResultMessage) {
    const payload = message.payload;
    const healingText = `+${payload.healing ?? 0}`;
    const localPlayer = this.options.scene.playerSnapshot();

    if (localPlayer?.playerId === payload.playerId) {
      const updatedPlayer = this.options.scene.updatePlayerVitals(
        payload.playerCurrentHp ?? localPlayer.currentHp,
        payload.playerMaxHp ?? localPlayer.stats.maxHp
      );
      if (!updatedPlayer) {
        return;
      }

      this.options.shell.setPlayer(updatedPlayer);
      this.options.scene.showFloatingText(updatedPlayer.position, healingText, SPELL_HEALING_COLOR);
      return;
    }

    const remotePlayer = this.options.scene.updateRemotePlayerVitals(
      payload.playerId,
      payload.playerCurrentHp ?? 0,
      payload.playerMaxHp ?? 0
    );
    if (remotePlayer) {
      this.options.scene.showFloatingText(remotePlayer.position, healingText, SPELL_HEALING_COLOR);
    }
  }

  private applySpellBuffResult(message: SpellResultMessage) {
    const payload = message.payload;
    const updatedPlayer = this.options.scene.updatePlayerActiveEffects(
      payload.playerId,
      payload.playerActiveEffects ?? []
    );
    if (!updatedPlayer) {
      return;
    }

    const localPlayer = this.options.scene.playerSnapshot();
    if (localPlayer?.playerId === payload.playerId) {
      this.options.shell.setPlayer(updatedPlayer);
    }
    this.options.scene.showFloatingText(
      updatedPlayer.position,
      "BUFF",
      spellDamageColor(payload.elementMarkId)
    );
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
