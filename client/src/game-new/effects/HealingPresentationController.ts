import type { HealingAppliedMessage } from "../../shared/types";
import type { GameScene } from "../scene/GameScene";

const HEALING_COLOR = 0x22c55e;

export class HealingPresentationController {
  constructor(
    private readonly scene: Pick<GameScene, "showFloatingText">
  ) {}

  apply(message: HealingAppliedMessage) {
    this.scene.showFloatingText(
      message.payload.playerPosition,
      `+${message.payload.amount}`,
      HEALING_COLOR
    );
  }
}
