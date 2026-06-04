import {
  MIN_POSITION_SEND_DISTANCE,
  POSITION_SEND_INTERVAL_MS
} from "../../game/constants";
import type { PlayerCorrectionMessage, Vec2 } from "../../shared/types";
import type { GameInput } from "../input/GameInput";
import { distance } from "../map/coordinates";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";
import { nextPlayerPosition } from "./movement";

export type PlayerControllerOptions = {
  scene: GameScene;
  input: GameInput;
  connection: GameConnection;
};

export class PlayerController {
  private lastPositionSendAt = 0;
  private lastSentPosition?: Vec2;

  constructor(private readonly options: PlayerControllerOptions) {}

  resetLastSentPosition() {
    const player = this.options.scene.playerSnapshot();
    this.lastSentPosition = player ? { ...player.position } : undefined;
  }

  applyCorrection(message: PlayerCorrectionMessage) {
    this.options.scene.applyPlayerCorrection(message);
    this.resetLastSentPosition();
  }

  tick(deltaSeconds: number) {
    const movementState = this.options.scene.movementState();
    if (!movementState) {
      return;
    }

    const position = nextPlayerPosition({
      ...movementState,
      input: this.options.input.readMovement(),
      deltaSeconds
    });
    if (!position) {
      return;
    }

    if (!this.options.scene.movePlayerTo(position)) {
      return;
    }

    this.trySendPlayerPosition();
  }

  private trySendPlayerPosition() {
    const player = this.options.scene.playerSnapshot();
    if (!player) {
      return;
    }

    const now = performance.now();
    if (now - this.lastPositionSendAt < POSITION_SEND_INTERVAL_MS) {
      return;
    }

    if (
      this.lastSentPosition &&
      distance(player.position, this.lastSentPosition) < MIN_POSITION_SEND_DISTANCE
    ) {
      return;
    }

    this.lastPositionSendAt = now;
    this.lastSentPosition = { ...player.position };
    this.options.connection.sendPlayerPosition(player.playerId, player.position);
  }
}
