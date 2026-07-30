import type { MapCell } from "./draft";

export const MAX_AREA_PAINT_CELLS = 50_000;

export function inclusiveRectangleCellCount(
  start: MapCell,
  end: MapCell
) {
  requireIntegerCell(start);
  requireIntegerCell(end);
  const width = Math.abs(end.x - start.x) + 1;
  const height = Math.abs(end.y - start.y) + 1;
  const count = width * height;
  return Number.isSafeInteger(count) ? count : Number.POSITIVE_INFINITY;
}

export function inclusiveRectangleCells(
  start: MapCell,
  end: MapCell,
  maximum = MAX_AREA_PAINT_CELLS
): MapCell[] {
  const count = inclusiveRectangleCellCount(start, end);
  if (count > maximum) {
    throw new Error(
      `Area paint covers ${formatCellCount(count)} cells; the limit is ${maximum.toLocaleString()}.`
    );
  }

  const minimumX = Math.min(start.x, end.x);
  const maximumX = Math.max(start.x, end.x);
  const minimumY = Math.min(start.y, end.y);
  const maximumY = Math.max(start.y, end.y);
  const cells: MapCell[] = [];
  for (let y = minimumY; y <= maximumY; y += 1) {
    for (let x = minimumX; x <= maximumX; x += 1) {
      cells.push({ x, y });
    }
  }
  return cells;
}

export function rasterizeCellLine(start: MapCell, end: MapCell): MapCell[] {
  requireIntegerCell(start);
  requireIntegerCell(end);

  const cells: MapCell[] = [];
  let x = start.x;
  let y = start.y;
  const deltaX = Math.abs(end.x - start.x);
  const stepX = start.x < end.x ? 1 : -1;
  const deltaY = -Math.abs(end.y - start.y);
  const stepY = start.y < end.y ? 1 : -1;
  let error = deltaX + deltaY;

  while (true) {
    cells.push({ x, y });
    if (x === end.x && y === end.y) {
      return cells;
    }
    const doubledError = error * 2;
    if (doubledError >= deltaY) {
      error += deltaY;
      x += stepX;
    }
    if (doubledError <= deltaX) {
      error += deltaX;
      y += stepY;
    }
  }
}

export function rasterizedLineCellCount(start: MapCell, end: MapCell) {
  requireIntegerCell(start);
  requireIntegerCell(end);
  return Math.max(Math.abs(end.x - start.x), Math.abs(end.y - start.y)) + 1;
}

function requireIntegerCell(cell: MapCell) {
  if (!Number.isInteger(cell.x) || !Number.isInteger(cell.y)) {
    throw new Error("Paint coordinates must be integers.");
  }
}

function formatCellCount(count: number) {
  return Number.isFinite(count) ? count.toLocaleString() : "more than safely countable";
}
