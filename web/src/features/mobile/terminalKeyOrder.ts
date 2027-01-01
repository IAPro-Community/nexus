const STORAGE_KEY = 'iapro:nexus:mobile-keys:v1';

/** The keys of the direct-typing row that the person may put in their own order. */
export const ORDERABLE_KEYS = [
  'up',
  'down',
  'interrupt',
  'shiftTab',
  'pageUp',
  'pageDown',
  'commands',
  'alt',
  'shiftEnter',
] as const;

export type OrderableKey = (typeof ORDERABLE_KEYS)[number];

const known = (value: unknown): value is OrderableKey =>
  ORDERABLE_KEYS.includes(value as OrderableKey);

/** The stored order, without what this version does not know, completed with the rest. */
export function keyOrder(): OrderableKey[] {
  let stored: unknown = [];
  try {
    stored = JSON.parse(localStorage.getItem(STORAGE_KEY) || '[]');
  } catch {
    // A broken value falls back to the original order.
  }
  const first = Array.isArray(stored) ? [...new Set(stored.filter(known))] : [];
  return [...first, ...ORDERABLE_KEYS.filter((id) => !first.includes(id))];
}

function save(order: OrderableKey[]): OrderableKey[] {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(order));
  } catch {
    // Without storage the order lasts while the screen is open.
  }
  return order;
}

/** Swaps the key with its neighbor among the ones on screen. */
export function moveKey(
  order: OrderableKey[],
  shown: readonly OrderableKey[],
  id: OrderableKey,
  step: -1 | 1,
): OrderableKey[] {
  const onScreen = order.filter((item) => shown.includes(item));
  const other = onScreen[onScreen.indexOf(id) + step];
  if (!other) return order;
  return save(order.map((item) => (item === id ? other : item === other ? id : item)));
}

export const restoreKeyOrder = (): OrderableKey[] => save([...ORDERABLE_KEYS]);
