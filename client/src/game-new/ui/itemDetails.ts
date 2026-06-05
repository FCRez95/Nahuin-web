import type { ItemDefinition } from "../../shared/types";

export type ItemDetailInput = {
  itemId: string;
  name: string;
  itemType: string;
  quantity?: number;
  definition?: ItemDefinition;
};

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

export function itemDetailRows(item: ItemDetailInput) {
  const definition = item.definition;
  const rows = [
    detailRow("Type", formatItemType(definition?.itemType ?? item.itemType))
  ];

  if (typeof item.quantity === "number") {
    rows.push(detailRow("Quantity", String(item.quantity)));
  }

  if (!definition) {
    rows.push(detailRow("Item ID", item.itemId));
    return rows;
  }

  rows.push(
    detailRow("Required Level", String(definition.requiredLevel)),
    detailRow("Slot", formatList(definition.allowedSlots))
  );

  addPositiveNumber(rows, "Attack", definition.attackPowerBonus, true);
  addPositiveNumber(rows, "Defense", definition.defenseBonus, true);

  if (definition.attackInterval > 0) {
    rows.push(detailRow("Attack Interval", `${formatNumber(definition.attackInterval)}s`));
  }

  if (definition.attackRange > 0) {
    rows.push(detailRow("Attack Range", formatNumber(definition.attackRange)));
  }

  if (definition.weaponSkillType && definition.weaponSkillType !== "none") {
    rows.push(detailRow("Weapon Skill", formatItemType(definition.weaponSkillType)));
  }

  if (definition.twoHanded) {
    rows.push(detailRow("Hands", "Two-handed"));
  }

  for (const bonus of skillBonusRows(definition)) {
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

function skillBonusRows(definition: ItemDefinition) {
  const bonuses = definition.skillBonuses;
  if (!bonuses) {
    return [];
  }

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
