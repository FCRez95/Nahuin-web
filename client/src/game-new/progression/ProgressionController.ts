import type { GameScene } from "../scene/GameScene";
import type { GameShell } from "../ui/GameShell";

export type ProgressionControllerOptions = {
  scene: GameScene;
  shell: GameShell;
};

export class ProgressionController {
  constructor(private readonly options: ProgressionControllerOptions) {}

  applyCharacterLevelUp() {
    const player = this.options.scene.playerSnapshot();
    if (!player) {
      return;
    }

    this.options.scene.showFloatingText(player.position, "LEVEL UP", 0xfacc15);
    this.options.shell.setStatus("Level up");
  }

  applySkillLevelUp() {
    const player = this.options.scene.playerSnapshot();
    if (!player) {
      return;
    }

    this.options.scene.showFloatingText(player.position, "SKILL UP", 0x38bdf8);
    this.options.shell.setStatus("Skill up");
  }
}
