import { describe, expect, it } from "vitest";
import {
  arrowTargetIndex,
  rangeBetween,
} from "@/components/bucket-view/helpers/selection";

const IDS = ["a", "b", "c", "d"];

describe("rangeBetween", () => {
  it("selects the same range when the anchor is after the target", () => {
    expect(rangeBetween(IDS, "d", "b")).toEqual(["b", "c", "d"]);
  });

  it("falls back to the target alone when the anchor is no longer visible", () => {
    expect(rangeBetween(IDS, "gone", "c")).toEqual(["c"]);
  });
});

const grid = (count: number, columns: number, width = 100, top = 0) =>
  Array.from({ length: count }, (_, i) => ({
    top: top + Math.floor(i / columns) * 100,
    left: (i % columns) * width,
    right: (i % columns) * width + width - 10,
  }));

describe("arrowTargetIndex", () => {
  it("starts at the first item when nothing is focused", () => {
    expect(arrowTargetIndex("ArrowDown", -1, grid(4, 1))).toBe(0);
  });

  it("stays put at the edges instead of wrapping", () => {
    expect(arrowTargetIndex("ArrowUp", 0, grid(4, 1))).toBe(0);
    expect(arrowTargetIndex("ArrowDown", 3, grid(4, 1))).toBe(3);
  });

  it("stays put when there is no item directly below in the grid", () => {
    expect(arrowTargetIndex("ArrowDown", 2, grid(5, 3))).toBe(2);
  });

  it("moves like up and down in a single column", () => {
    expect(arrowTargetIndex("ArrowRight", 0, grid(4, 1))).toBe(1);
    expect(arrowTargetIndex("ArrowLeft", 1, grid(4, 1))).toBe(0);
  });

  it("moves between grids with different column widths", () => {
    const boxes = [...grid(4, 4, 220), ...grid(5, 5, 180, 200)];
    expect(arrowTargetIndex("ArrowDown", 2, boxes)).toBe(7);
    expect(arrowTargetIndex("ArrowUp", 7, boxes)).toBe(2);
  });
});
