import type { RowSelectionState } from "@tanstack/react-table";

export const toSelection = (ids: Array<string>): RowSelectionState =>
  Object.fromEntries(ids.map((id) => [id, true]));

export const rangeBetween = (
  orderedIds: Array<string>,
  fromId: string,
  toId: string,
): Array<string> => {
  const from = orderedIds.indexOf(fromId);
  const to = orderedIds.indexOf(toId);
  if (from === -1 || to === -1) return [toId];
  return orderedIds.slice(Math.min(from, to), Math.max(from, to) + 1);
};

export const countColumns = (elements: Array<HTMLElement>): number => {
  if (elements.length === 0) return 1;
  const firstRowTop = elements[0].offsetTop;
  const nextRowStart = elements.findIndex(
    (element) => element.offsetTop !== firstRowTop,
  );
  return nextRowStart === -1 ? elements.length : nextRowStart;
};

export const arrowTargetIndex = (
  key: string,
  index: number,
  count: number,
  columns: number,
): number | null => {
  const steps: Partial<Record<string, number>> = {
    ArrowUp: -columns,
    ArrowDown: columns,
    ArrowLeft: -1,
    ArrowRight: 1,
  };
  const step = steps[key];
  if (step === undefined) return null;
  if (index === -1) return 0;
  const target = index + step;
  return target < 0 || target >= count ? index : target;
};
