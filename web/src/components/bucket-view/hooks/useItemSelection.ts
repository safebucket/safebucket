import { useEffect, useEffectEvent, useRef } from "react";
import type { Dispatch, MouseEvent, SetStateAction } from "react";
import type { RowSelectionState } from "@tanstack/react-table";
import type { BucketItem } from "@/types/bucket.ts";
import {
  arrowTargetIndex,
  countColumns,
  rangeBetween,
  toSelection,
} from "@/components/bucket-view/helpers/selection";
import { isSelectable } from "@/components/bucket-view/helpers/utils";
import { useOpenBucketItem } from "@/components/bucket-view/hooks/useOpenBucketItem";

interface IUseItemSelectionOptions {
  items: Array<BucketItem>;
  rowSelection: RowSelectionState;
  setRowSelection: Dispatch<SetStateAction<RowSelectionState>>;
  onDelete?: () => void;
}

interface ISelectOptions {
  range: boolean;
  toggle: boolean;
  anchorFallback?: string;
}

const isModifierPressed = (event: KeyboardEvent | MouseEvent) =>
  event.metaKey || event.ctrlKey;

export const useItemSelection = ({
  items,
  rowSelection,
  setRowSelection,
  onDelete,
}: IUseItemSelectionOptions) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const anchorRef = useRef<string | null>(null);
  const openItem = useOpenBucketItem();

  const findItem = (id: string | undefined) =>
    items.find((item) => item.id === id);

  const keepSelectable = (ids: Array<string>) =>
    ids.filter((id) => {
      const item = findItem(id);
      return item !== undefined && isSelectable(item);
    });

  const getItemElements = () =>
    Array.from(
      containerRef.current?.querySelectorAll<HTMLElement>("[data-item-id]") ??
        [],
    );

  const getOrderedIds = () =>
    getItemElements().map((element) => element.dataset.itemId ?? "");

  const selectItem = (
    id: string,
    { range, toggle, anchorFallback = id }: ISelectOptions,
  ) => {
    const hasSelection = Object.values(rowSelection).some(Boolean);
    if (range && hasSelection) {
      const orderedIds = getOrderedIds();
      const anchor = anchorRef.current;
      const from =
        anchor !== null && orderedIds.includes(anchor)
          ? anchor
          : anchorFallback;
      anchorRef.current = from;
      const ids = keepSelectable(rangeBetween(orderedIds, from, id));
      setRowSelection((prev) =>
        toggle ? { ...prev, ...toSelection(ids) } : toSelection(ids),
      );
      return;
    }

    anchorRef.current = id;
    if (!toggle) {
      setRowSelection(toSelection(keepSelectable([id])));
      return;
    }
    if (keepSelectable([id]).length === 0) return;
    setRowSelection((prev) => {
      const next = { ...prev };
      if (id in next) delete next[id];
      else next[id] = true;
      return next;
    });
  };

  const onItemClick = (item: BucketItem, event: MouseEvent<HTMLElement>) => {
    if (!event.currentTarget.contains(event.target as Node)) return;
    selectItem(item.id, {
      range: event.shiftKey,
      toggle: isModifierPressed(event),
    });
  };

  const onItemCheck = (item: BucketItem, event: MouseEvent) => {
    selectItem(item.id, { range: event.shiftKey, toggle: true });
  };

  const onKeyDown = useEffectEvent((event: KeyboardEvent) => {
    const target = event.target as HTMLElement;
    if (
      event.defaultPrevented ||
      target.closest(
        'input, textarea, select, [contenteditable], [role="dialog"], [role="alertdialog"], [role="menu"], [role="listbox"]',
      )
    ) {
      return;
    }

    const current = target.closest<HTMLElement>("[data-item-id]");
    const currentId = current?.dataset.itemId;

    if (isModifierPressed(event) && event.key.toLowerCase() === "a") {
      event.preventDefault();
      setRowSelection(toSelection(keepSelectable(getOrderedIds())));
      return;
    }

    if (event.key === "Escape") {
      setRowSelection({});
      return;
    }

    if (event.key === "Enter") {
      const item = findItem(currentId);
      if (item) openItem(item);
      return;
    }

    if (event.key === "Delete" || event.key === "Backspace") {
      if (!onDelete) return;
      event.preventDefault();
      onDelete();
      return;
    }

    if (isModifierPressed(event) || event.altKey) return;

    const elements = getItemElements();
    const index = current ? elements.indexOf(current) : -1;
    const targetIndex = arrowTargetIndex(
      event.key,
      index,
      elements.length,
      countColumns(elements),
    );
    if (targetIndex === null) return;

    event.preventDefault();
    const next = elements[targetIndex] as HTMLElement | undefined;
    const nextId = next?.dataset.itemId;
    if (!next || !nextId || targetIndex === index) return;

    next.focus();
    selectItem(nextId, {
      range: event.shiftKey,
      toggle: false,
      anchorFallback: currentId,
    });
  });

  useEffect(() => {
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, []);

  return { containerRef, onItemClick, onItemCheck };
};
