import { describe, expect, it } from "vitest";
import { extractFilesFromDrop } from "../file-processing";

type FakeFile = {
  isFile: boolean;
  isDirectory: boolean;
  name: string;
  file: (
    successCallback: (file: File) => void,
    errorCallback?: (error: DOMException) => void,
  ) => void;
};

const fakeFile = (file: File): FakeFile => ({
  isFile: true,
  isDirectory: false,
  name: file.name,
  file: (successCallback) => setTimeout(() => successCallback(file)),
});

const unreadableFile = (name: string): FakeFile => ({
  isFile: true,
  isDirectory: false,
  name,
  file: (_, errorCallback) =>
    setTimeout(() => errorCallback?.(new DOMException("NotReadableError"))),
});

const createDataTransfer = (
  entries: Array<FakeFile | null>,
  files: Array<File>,
): DataTransfer => {
  let disabled = false;
  queueMicrotask(() => {
    disabled = true;
  });

  const items = new Proxy(
    entries.map((entry) => ({
      kind: "file",
      webkitGetAsEntry: () => entry,
    })),
    {
      get: (target, prop) =>
        prop === "length" && disabled ? 0 : Reflect.get(target, prop),
    },
  );

  return {
    items,
    get files() {
      return disabled ? [] : files;
    },
  } as unknown as DataTransfer;
};

const names = (result: Array<{ file: File }>) => result.map((f) => f.file.name);

describe("extractFilesFromDrop", () => {
  it("returns every dropped file when the item list is emptied after the first await", async () => {
    const files = ["a.txt", "b.txt", "c.txt"].map((n) => new File([n], n));
    const dataTransfer = createDataTransfer(
      files.map(fakeFile),
      files,
    );

    const result = await extractFilesFromDrop(dataTransfer);

    expect(names(result)).toEqual(["a.txt", "b.txt", "c.txt"]);
  });

  it("falls back to the file list captured before the first await", async () => {
    const files = ["a.txt", "b.txt"].map((n) => new File([n], n));
    const dataTransfer = createDataTransfer([null, null], files);

    const result = await extractFilesFromDrop(dataTransfer);

    expect(names(result)).toEqual(["a.txt", "b.txt"]);
  });

  it("skips files that fail to read", async () => {
    const file = new File(["b"], "b.txt");
    const dataTransfer = createDataTransfer(
      [unreadableFile("a.txt"), fakeFile(file)],
      [],
    );

    const result = await extractFilesFromDrop(dataTransfer);

    expect(names(result)).toEqual(["b.txt"]);
  });
});
