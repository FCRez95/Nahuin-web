import type { ItemDefinition, SkillBonuses } from "../../shared/types";

export type ItemDetailRow = {
  label: string;
  value: string;
};

export function appendMetadata(parent: HTMLDListElement, label: string, value: string) {
  const term = document.createElement("dt");
  term.textContent = label;
  const detail = document.createElement("dd");
  detail.textContent = value;
  parent.append(term, detail);
}

export function itemDetailRows(definition: ItemDefinition, quantity?: number) {
  const type = definition.itemKind === "equipment"
    ? definition.equipment.equipmentType
    : definition.itemKind;
  const rows = [
    detailRow("Type", formatItemType(type)),
    detailRow("Description", definition.description)
  ];

  if (typeof quantity === "number") {
    rows.push(detailRow("Quantity", String(quantity)));
  }

  if (definition.itemKind === "consumable") {
    rows.push(
      detailRow("Health Restore", `${definition.consumable.healthRestoreAmount} HP`),
      detailRow("Item ID", definition.itemId)
    );
    return rows;
  }

  if (definition.itemKind === "ingredient") {
    rows.push(detailRow("Item ID", definition.itemId));
    return rows;
  }

  const equipment = definition.equipment;
  rows.push(
    detailRow("Required Level", String(equipment.requiredLevel)),
    detailRow("Slot", formatList(equipment.allowedSlots))
  );

  addPositiveNumber(rows, "Attack", equipment.attackPowerBonus, true);
  addPositiveNumber(rows, "Defense", equipment.defenseBonus, true);

  if (equipment.attackInterval > 0) {
    rows.push(detailRow("Attack Interval", `${formatNumber(equipment.attackInterval)}s`));
  }

  if (equipment.attackRange > 0) {
    rows.push(detailRow("Attack Range", formatNumber(equipment.attackRange)));
  }

  if (equipment.weaponSkillType && equipment.weaponSkillType !== "none") {
    rows.push(detailRow("Weapon Skill", formatItemType(equipment.weaponSkillType)));
  }

  for (const bonus of skillBonusRows(equipment.skillBonuses)) {
    rows.push(bonus);
  }

  rows.push(detailRow("Item ID", definition.itemId));
  return rows;
}

export function itemImageUrl(itemId: string) {
  return `/assets/items/${encodeURIComponent(itemId)}.png`;
}

export function formatItemType(itemType: string) {
  return itemType
    .split(/[_\s-]+/)
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

export function formatNumber(value: number) {
  return Number.isInteger(value) ? String(value) : value.toFixed(2).replace(/\.?0+$/, "");
}

export function formatPercent(value: number) {
  return `${formatNumber(value * 100)}%`;
}

function skillBonusRows(bonuses: SkillBonuses) {
  const rows = [
    detailRow("Running", bonuses.running),
    detailRow("Dodging", bonuses.dodging),
    detailRow("Blocking", bonuses.blocking),
    detailRow("Unarmed", bonuses.unarmedCombat),
    detailRow("Axe", bonuses.axeFighting),
    detailRow("Sword", bonuses.swordFighting),
    detailRow("Club", bonuses.clubFighting),
    detailRow("Distance", bonuses.distanceFighting),
    detailRow("Shield", bonuses.shield),
    detailRow("Magic", bonuses.magic)
  ];

  return rows
    .filter((row) => Number(row.value) !== 0)
    .map((row) => detailRow(`${row.label} Skill`, `+${row.value}`));
}

function addPositiveNumber(
  rows: ItemDetailRow[],
  label: string,
  value: number,
  showSign = false
) {
  if (value <= 0) {
    return;
  }

  rows.push(detailRow(label, `${showSign ? "+" : ""}${formatNumber(value)}`));
}

function detailRow(label: string, value: string | number) {
  return {
    label,
    value: String(value)
  };
}

function formatList(values: string[]) {
  if (values.length === 0) {
    return "-";
  }

  return values.map(formatItemType).join(", ");
}
