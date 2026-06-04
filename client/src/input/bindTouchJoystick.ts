import type { Vec2 } from "../shared/types";

export function bindTouchJoystick(
  joystickEl: HTMLDivElement,
  joystickKnobEl: HTMLDivElement,
  joystickVector: Vec2
) {
  let activePointerId: number | undefined;

  const updateVector = (event: PointerEvent) => {
    const rect = joystickEl.getBoundingClientRect();
    const centerX = rect.left + rect.width * 0.5;
    const centerY = rect.top + rect.height * 0.5;
    const maxDistance = rect.width * 0.32;
    const rawX = event.clientX - centerX;
    const rawY = event.clientY - centerY;
    const distance = Math.hypot(rawX, rawY);
    const ratio = distance > maxDistance ? maxDistance / distance : 1;
    const offsetX = rawX * ratio;
    const offsetY = rawY * ratio;

    joystickVector.x = offsetX / maxDistance;
    joystickVector.y = -offsetY / maxDistance;
    joystickKnobEl.style.transform =
      `translate(calc(-50% + ${offsetX}px), calc(-50% + ${offsetY}px))`;
    event.preventDefault();
  };

  const resetVector = () => {
    activePointerId = undefined;
    joystickVector.x = 0;
    joystickVector.y = 0;
    joystickKnobEl.style.transform = "translate(-50%, -50%)";
  };

  joystickEl.addEventListener("pointerdown", (event) => {
    activePointerId = event.pointerId;
    joystickEl.setPointerCapture(event.pointerId);
    updateVector(event);
  });

  joystickEl.addEventListener("pointermove", (event) => {
    if (event.pointerId !== activePointerId) {
      return;
    }
    updateVector(event);
  });

  joystickEl.addEventListener("pointerup", (event) => {
    if (event.pointerId === activePointerId) {
      resetVector();
    }
  });

  joystickEl.addEventListener("pointercancel", (event) => {
    if (event.pointerId === activePointerId) {
      resetVector();
    }
  });
}
