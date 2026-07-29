import type { Vec2 } from "../../shared/types";
import type { GamePointerCoordinates } from "../mobile/MobileGameMode";

const DRAG_THRESHOLD_PX = 12;
const MOVEMENT_ZONE_WIDTH_RATIO = 0.5;
const MOVEMENT_ZONE_HEIGHT_RATIO = 0.7;

export type SceneTap = {
  x: number;
  y: number;
  pointerType: string;
};

export type GameInputOptions = {
  onSceneTap?: (tap: SceneTap) => void;
  toGamePointerCoordinates?: (
    clientX: number,
    clientY: number
  ) => GamePointerCoordinates;
};

type PointerGesture = {
  pointerType: string;
  startStage: Vec2;
  startShell: Vec2;
  didDrag: boolean;
  movementCandidate: boolean;
};

export class GameInput {
  private readonly keys = new Set<string>();
  private readonly joystickVector: Vec2 = { x: 0, y: 0 };
  private readonly gestures = new Map<number, PointerGesture>();
  private readonly joystickEl?: HTMLDivElement;
  private readonly joystickKnobEl?: HTMLDivElement;
  private movementPointerId?: number;

  constructor(
    private readonly root: HTMLElement,
    private readonly stage: HTMLElement,
    private readonly options: GameInputOptions = {}
  ) {
    this.joystickEl = root.querySelector<HTMLDivElement>("[data-touch-joystick]") ?? undefined;
    this.joystickKnobEl = root.querySelector<HTMLDivElement>("[data-touch-joystick-knob]") ?? undefined;
    this.hideJoystick();

    stage.addEventListener("pointerdown", this.handlePointerDown);
    window.addEventListener("pointermove", this.handlePointerMove, { passive: false });
    window.addEventListener("pointerup", this.handlePointerUp);
    window.addEventListener("pointercancel", this.handlePointerCancel);
    window.addEventListener("keydown", this.handleKeyDown);
    window.addEventListener("keyup", this.handleKeyUp);
  }

  destroy() {
    this.hideJoystick();
    this.gestures.clear();
    this.stage.removeEventListener("pointerdown", this.handlePointerDown);
    window.removeEventListener("pointermove", this.handlePointerMove);
    window.removeEventListener("pointerup", this.handlePointerUp);
    window.removeEventListener("pointercancel", this.handlePointerCancel);
    window.removeEventListener("keydown", this.handleKeyDown);
    window.removeEventListener("keyup", this.handleKeyUp);
    this.keys.clear();
  }

  readMovement(): Vec2 {
    let x = 0;
    let y = 0;

    if (this.keys.has("arrowleft") || this.keys.has("a")) {
      x -= 1;
    }

    if (this.keys.has("arrowright") || this.keys.has("d")) {
      x += 1;
    }

    if (this.keys.has("arrowdown") || this.keys.has("s")) {
      y -= 1;
    }

    if (this.keys.has("arrowup") || this.keys.has("w")) {
      y += 1;
    }

    if (Math.hypot(this.joystickVector.x, this.joystickVector.y) > 0.02) {
      x += this.joystickVector.x;
      y += this.joystickVector.y;
    }

    if (x === 0 && y === 0) {
      return { x, y };
    }

    const length = Math.hypot(x, y);
    return {
      x: x / length,
      y: y / length
    };
  }

  private readonly handlePointerDown = (event: PointerEvent) => {
    if (isInteractiveTarget(event.target)) {
      return;
    }

    if (event.pointerType === "mouse" && event.button !== 0) {
      return;
    }

    const start = this.toGamePointerCoordinates(event.clientX, event.clientY);
    if (!start.insideStage) {
      return;
    }
    const movementCandidate =
      event.pointerType === "touch" &&
      this.movementPointerId === undefined &&
      this.isInMovementZone(start.stagePoint.x, start.stagePoint.y);

    this.gestures.set(event.pointerId, {
      pointerType: event.pointerType,
      startStage: start.stagePoint,
      startShell: start.shellPoint,
      didDrag: false,
      movementCandidate
    });

    if (movementCandidate) {
      try {
        this.stage.setPointerCapture(event.pointerId);
      } catch {
        // Pointer capture can fail if the pointer is already gone.
      }
    }
  };

  private readonly handlePointerMove = (event: PointerEvent) => {
    const gesture = this.gestures.get(event.pointerId);
    if (!gesture) {
      return;
    }

    const point = this.toGamePointerCoordinates(event.clientX, event.clientY);
    const distance = Math.hypot(
      point.stagePoint.x - gesture.startStage.x,
      point.stagePoint.y - gesture.startStage.y
    );
    if (distance > DRAG_THRESHOLD_PX) {
      gesture.didDrag = true;
    }

    if (!gesture.movementCandidate) {
      return;
    }

    if (this.movementPointerId === undefined && gesture.didDrag) {
      this.movementPointerId = event.pointerId;
      this.showJoystick(gesture.startShell.x, gesture.startShell.y);
    }

    if (this.movementPointerId === event.pointerId) {
      this.updateJoystickVector(gesture, point.stagePoint);
      event.preventDefault();
    }
  };

  private readonly handlePointerUp = (event: PointerEvent) => {
    const gesture = this.gestures.get(event.pointerId);
    if (!gesture) {
      return;
    }

    if (this.movementPointerId === event.pointerId) {
      this.resetMovementPointer(event.pointerId);
    } else if (!gesture.didDrag) {
      const point = this.toGamePointerCoordinates(event.clientX, event.clientY);
      if (!point.insideStage) {
        this.gestures.delete(event.pointerId);
        return;
      }
      this.options.onSceneTap?.({
        x: point.stagePoint.x,
        y: point.stagePoint.y,
        pointerType: gesture.pointerType
      });
    }

    this.gestures.delete(event.pointerId);
  };

  private readonly handlePointerCancel = (event: PointerEvent) => {
    if (this.movementPointerId === event.pointerId) {
      this.resetMovementPointer(event.pointerId);
    }
    this.gestures.delete(event.pointerId);
  };

  private readonly handleKeyDown = (event: KeyboardEvent) => {
    this.keys.add(event.key.toLowerCase());
  };

  private readonly handleKeyUp = (event: KeyboardEvent) => {
    this.keys.delete(event.key.toLowerCase());
  };

  private isInMovementZone(x: number, y: number) {
    const width = this.stage.clientWidth || window.innerWidth;
    const height = this.stage.clientHeight || window.innerHeight;
    return (
      x <= width * MOVEMENT_ZONE_WIDTH_RATIO &&
      y >= height * (1 - MOVEMENT_ZONE_HEIGHT_RATIO)
    );
  }

  private showJoystick(centerX: number, centerY: number) {
    if (!this.joystickEl) {
      return;
    }

    const size = this.joystickEl.offsetWidth || 112;
    this.joystickEl.style.left = `${Math.round(centerX - size * 0.5)}px`;
    this.joystickEl.style.top = `${Math.round(centerY - size * 0.5)}px`;
    this.joystickEl.classList.add("is-active");
  }

  private hideJoystick() {
    this.movementPointerId = undefined;
    this.joystickVector.x = 0;
    this.joystickVector.y = 0;
    this.joystickEl?.classList.remove("is-active");
    if (this.joystickKnobEl) {
      this.joystickKnobEl.style.transform = "translate(-50%, -50%)";
    }
  }

  private updateJoystickVector(gesture: PointerGesture, point: Vec2) {
    if (!this.joystickEl || !this.joystickKnobEl) {
      return;
    }

    const maxDistance = this.joystickEl.offsetWidth * 0.32;
    const rawX = point.x - gesture.startStage.x;
    const rawY = point.y - gesture.startStage.y;
    const distance = Math.hypot(rawX, rawY);
    const ratio = distance > maxDistance ? maxDistance / distance : 1;
    const offsetX = rawX * ratio;
    const offsetY = rawY * ratio;

    this.joystickVector.x = offsetX / maxDistance;
    this.joystickVector.y = -offsetY / maxDistance;
    this.joystickKnobEl.style.transform =
      `translate(calc(-50% + ${offsetX}px), calc(-50% + ${offsetY}px))`;
  }

  private resetMovementPointer(pointerId: number) {
    this.hideJoystick();
    try {
      this.stage.releasePointerCapture(pointerId);
    } catch {
      // The browser may release capture automatically before pointerup.
    }
  }

  private toGamePointerCoordinates(clientX: number, clientY: number) {
    return (
      this.options.toGamePointerCoordinates?.(clientX, clientY) ?? {
        shellPoint: { x: clientX, y: clientY },
        stagePoint: { x: clientX, y: clientY },
        insideStage: true
      }
    );
  }
}

function isInteractiveTarget(target: EventTarget | null) {
  return target instanceof Element && Boolean(
    target.closest("button,input,select,textarea,a,[data-game-ui]")
  );
}
