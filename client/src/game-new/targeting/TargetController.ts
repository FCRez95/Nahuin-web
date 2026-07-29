import type {
  AuthoritativeMonsterState,
  LocalMonsterRenderState
} from "../../shared/types";
import type { SceneTap } from "../input/GameInput";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";
import type { GameShell } from "../ui/GameShell";

export type TargetControllerOptions = {
  scene: GameScene;
  connection: GameConnection;
  shell: GameShell;
};

export class TargetController {
  private selectedTargetId?: string;

  constructor(private readonly options: TargetControllerOptions) {}

  trySelectTargetAt(tap: SceneTap) {
    const worldPosition = this.options.scene.screenToWorld(tap.x, tap.y);
    if (!worldPosition) {
      return false;
    }

    const monster = this.options.scene.findMonsterAt(worldPosition);
    if (monster) {
      this.selectMonster(monster.snapshot);
      return true;
    }

    return false;
  }

  handleUnclaimedSceneTap() {
    this.clearTarget();
  }

  selectedTarget() {
    return this.selectedTargetId;
  }

  syncWithScene() {
    if (!this.selectedTargetId) {
      this.options.scene.setSelectedMonster(undefined);
      this.options.shell.setSelectedTarget(undefined);
      return;
    }

    const monster = this.options.scene.monsterById(this.selectedTargetId);
    if (!monster) {
      this.clearLocalSelection();
      return;
    }

    this.options.scene.setSelectedMonster(this.selectedTargetId);
    this.options.shell.setSelectedTarget(monster.snapshot);
  }

  handleMonsterRemoved(monsterId: string) {
    if (this.selectedTargetId !== monsterId) {
      return;
    }

    this.clearLocalSelection();
  }

  handleMonsterVisibilityExit(monsterId: string) {
    this.handleMonsterRemoved(monsterId);
  }

  private selectMonster(
    monster: AuthoritativeMonsterState | LocalMonsterRenderState
  ) {
    const player = this.options.scene.playerSnapshot();
    if (!player) {
      return;
    }

    this.selectedTargetId = monster.monsterId;
    this.options.scene.setSelectedMonster(monster.monsterId);
    this.options.shell.setSelectedTarget(monster);
    if (!this.options.scene.isLocalMonster(monster.monsterId)) {
      this.options.connection.sendSelectTarget(player.playerId, monster.monsterId);
    }
  }

  private clearTarget() {
    const player = this.options.scene.playerSnapshot();
    if (!player || !this.selectedTargetId) {
      this.clearLocalSelection();
      return;
    }

    if (!this.options.scene.isLocalMonster(this.selectedTargetId)) {
      this.options.connection.sendClearTarget(player.playerId);
    }
    this.clearLocalSelection();
  }

  private clearLocalSelection() {
    this.selectedTargetId = undefined;
    this.options.scene.setSelectedMonster(undefined);
    this.options.shell.setSelectedTarget(undefined);
  }
}
