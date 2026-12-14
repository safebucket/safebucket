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

export interface IItemBox {
  top: number;
  left: number;
  right: number;
}

const verticalTargetIndex = (
  boxes: Array<IItemBox>,
  index: number,
  direction: 1 | -1,
): number => {
  const current = boxes[index];
  const rowTops = boxes
    .map((box) => box.top)
    .filter((top) => (top - current.top) * direction > 0);
  if (rowTops.length === 0) return index;

  const rowTop = direction === 1 ? Math.min(...rowTops) : Math.max(...rowTops);
  const centerX = (current.left + current.right) / 2;
  const target = boxes.findIndex(
    (box) => box.top === rowTop && box.left <= centerX && centerX <= box.right,
  );
  return target === -1 ? index : target;
};

export const arrowTargetIndex = (
  key: string,
  index: number,
  boxes: Array<IItemBox>,
): number | null => {
  if (!["ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight"].includes(key)) {
    return null;
  }
  if (index === -1) return 0;

  switch (key) {
    case "ArrowLeft":
      return Math.max(index - 1, 0);
    case "ArrowRight":
      return Math.min(index + 1, boxes.length - 1);
    case "ArrowUp":
      return verticalTargetIndex(boxes, index, -1);
    default:
      return verticalTargetIndex(boxes, index, 1);
  }
};

export interface IBox {
  left: number;
  top: number;
  right: number;
  bottom: number;
}

export const boxBetween = (
  ax: number,
  ay: number,
  bx: number,
  by: number,
): IBox => ({
  left: Math.min(ax, bx),
  top: Math.min(ay, by),
  right: Math.max(ax, bx),
  bottom: Math.max(ay, by),
});

export const boxesIntersect = (a: IBox, b: IBox): boolean =>
  a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top;

export const mergeSelection = (
  base: RowSelectionState,
  ids: Array<string>,
  toggle: boolean,
): RowSelectionState => {
  if (!toggle) return { ...base, ...toSelection(ids) };
  const next = { ...base };
  for (const id of ids) {
    if (id in next) delete next[id];
    else next[id] = true;
  }
  return next;
};

export const getScrollParent = (element: HTMLElement): HTMLElement | null => {
  for (let node = element.parentElement; node; node = node.parentElement) {
    const { overflowY } = getComputedStyle(node);
    if (overflowY === "auto" || overflowY === "scroll") return node;
  }
  return null;
};
