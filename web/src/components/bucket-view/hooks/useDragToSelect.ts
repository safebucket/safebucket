import { useEffect, useRef } from "react";
import type { Dispatch, PointerEvent, RefObject, SetStateAction } from "react";
import type { RowSelectionState } from "@tanstack/react-table";
import type { BucketItem } from "@/types/bucket.ts";
import {
  boxBetween,
  boxesIntersect,
  getScrollParent,
  mergeSelection,
} from "@/components/bucket-view/helpers/selection";
import { isSelectable } from "@/components/bucket-view/helpers/utils";

const ACTIVATION_DISTANCE = 4;
const AUTO_SCROLL_EDGE = 48;
const AUTO_SCROLL_STEP = 16;
const IGNORED_TARGETS =
  "[data-item-id], thead, button, a, input, label, textarea, select";

interface IDragToSelectState {
  pointerId: number;
  originX: number;
  originY: number;
  clientX: number;
  clientY: number;
  base: RowSelectionState;
  toggle: boolean;
  selectableIds: Set<string>;
  scrollParent: HTMLElement | null;
  active: boolean;
  hitsKey: string | null;
  frame: number;
}

interface IUseDragToSelectOptions {
  containerRef: RefObject<HTMLDivElement | null>;
  items: Array<BucketItem>;
  rowSelection: RowSelectionState;
  setRowSelection: Dispatch<SetStateAction<RowSelectionState>>;
}

const clamp = (value: number, min: number, max: number) =>
  Math.min(Math.max(value, min), max);

const autoScroll = ({ scrollParent, clientY }: IDragToSelectState) => {
  if (!scrollParent) return;
  const { top, bottom } = scrollParent.getBoundingClientRect();
  if (clientY < top + AUTO_SCROLL_EDGE) {
    scrollParent.scrollTop -= AUTO_SCROLL_STEP;
  } else if (clientY > bottom - AUTO_SCROLL_EDGE) {
    scrollParent.scrollTop += AUTO_SCROLL_STEP;
  }
};

export const useDragToSelect = ({
  containerRef,
  items,
  rowSelection,
  setRowSelection,
}: IUseDragToSelectOptions) => {
  const boxRef = useRef<HTMLDivElement>(null);
  const stateRef = useRef<IDragToSelectState | null>(null);

  const update = () => {
    const state = stateRef.current;
    const container = containerRef.current;
    const box = boxRef.current;
    if (!state || !container || !box) return;

    autoScroll(state);

    const bounds = container.getBoundingClientRect();
    const local = boxBetween(
      state.originX,
      state.originY,
      clamp(state.clientX - bounds.left, 0, bounds.width),
      clamp(state.clientY - bounds.top, 0, bounds.height),
    );
    box.style.left = `${local.left}px`;
    box.style.top = `${local.top}px`;
    box.style.width = `${local.right - local.left}px`;
    box.style.height = `${local.bottom - local.top}px`;

    const area = {
      left: local.left + bounds.left,
      top: local.top + bounds.top,
      right: local.right + bounds.left,
      bottom: local.bottom + bounds.top,
    };
    const hits = Array.from(
      container.querySelectorAll<HTMLElement>("[data-item-id]"),
    )
      .filter((element) => {
        const id = element.dataset.itemId;
        return (
          id !== undefined &&
          state.selectableIds.has(id) &&
          boxesIntersect(area, element.getBoundingClientRect())
        );
      })
      .map((element) => element.dataset.itemId as string);

    const hitsKey = hits.join(",");
    if (hitsKey !== state.hitsKey) {
      state.hitsKey = hitsKey;
      setRowSelection(mergeSelection(state.base, hits, state.toggle));
    }

    state.frame = requestAnimationFrame(update);
  };

  const stop = () => {
    const state = stateRef.current;
    if (!state) return;
    cancelAnimationFrame(state.frame);
    if (boxRef.current) boxRef.current.hidden = true;
    stateRef.current = null;
  };

  const onPointerDown = (event: PointerEvent<HTMLDivElement>) => {
    if (event.button !== 0 || event.pointerType !== "mouse") return;
    const target = event.target as HTMLElement;
    if (!event.currentTarget.contains(target)) return;
    if (target.closest(IGNORED_TARGETS)) return;

    event.preventDefault();
    if (document.activeElement instanceof HTMLElement) {
      document.activeElement.blur();
    }
    event.currentTarget.setPointerCapture(event.pointerId);

    const bounds = event.currentTarget.getBoundingClientRect();
    const toggle = event.metaKey || event.ctrlKey;
    stateRef.current = {
      pointerId: event.pointerId,
      originX: event.clientX - bounds.left,
      originY: event.clientY - bounds.top,
      clientX: event.clientX,
      clientY: event.clientY,
      base: toggle || event.shiftKey ? rowSelection : {},
      toggle,
      selectableIds: new Set(items.filter(isSelectable).map((item) => item.id)),
      scrollParent: getScrollParent(event.currentTarget),
      active: false,
      hitsKey: null,
      frame: 0,
    };
  };

  const onPointerMove = (event: PointerEvent<HTMLDivElement>) => {
    const state = stateRef.current;
    if (!state || event.pointerId !== state.pointerId) return;

    state.clientX = event.clientX;
    state.clientY = event.clientY;
    if (state.active) return;

    const bounds = event.currentTarget.getBoundingClientRect();
    const distance = Math.hypot(
      event.clientX - bounds.left - state.originX,
      event.clientY - bounds.top - state.originY,
    );
    if (distance < ACTIVATION_DISTANCE) return;

    state.active = true;
    if (boxRef.current) boxRef.current.hidden = false;
    update();
  };

  const onPointerUp = (event: PointerEvent<HTMLDivElement>) => {
    const state = stateRef.current;
    if (!state || event.pointerId !== state.pointerId) return;
    if (!state.active) setRowSelection(state.base);
    stop();
  };

  useEffect(() => stop, []);

  return {
    boxRef,
    dragToSelectProps: {
      onPointerDown,
      onPointerMove,
      onPointerUp,
      onPointerCancel: stop,
      onLostPointerCapture: stop,
    },
  };
};
