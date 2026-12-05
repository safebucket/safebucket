import { describe, expect, it } from "vitest";
import { getVisibleShareItems } from "../items";
import type { IFile } from "@/types/file";
import type { IFolder } from "@/types/folder";
import { FileStatus } from "@/types/file";
import { FolderStatus } from "@/types/folder";

const file = (id: string, folderId?: string): IFile => ({
  id,
  name: `${id}.txt`,
  size: 1,
  extension: "txt",
  folder_id: folderId,
  status: FileStatus.uploaded,
  created_at: "",
  deleted_at: null,
  expires_at: null,
});

const folder = (id: string, parentId?: string): IFolder => ({
  id,
  name: id,
  folder_id: parentId,
  bucket_id: "bucket",
  status: FolderStatus.created,
  created_at: "",
  updated_at: "",
});

const ids = (items: Array<{ id: string }>) => items.map((item) => item.id);

describe("getVisibleShareItems", () => {
  it("lists every file of a files share, including files inside folders", () => {
    const content = {
      type: "files" as const,
      files: [
        file("root"),
        file("nested", "folder-a"),
        file("deep", "folder-b"),
      ],
      folders: [],
    };

    expect(ids(getVisibleShareItems(content, undefined))).toEqual([
      "root",
      "nested",
      "deep",
    ]);
  });

  it("shows the shared folder's direct children for a folder share", () => {
    const content = {
      type: "folder" as const,
      files: [file("top", "shared"), file("inner", "child")],
      folders: [folder("child", "shared")],
    };

    expect(ids(getVisibleShareItems(content, "shared"))).toEqual([
      "child",
      "top",
    ]);
    expect(ids(getVisibleShareItems(content, "child"))).toEqual(["inner"]);
  });

  it("shows root items for a bucket share with no folder selected", () => {
    const content = {
      type: "bucket" as const,
      files: [file("root"), file("nested", "folder-a")],
      folders: [folder("folder-a")],
    };

    expect(ids(getVisibleShareItems(content, undefined))).toEqual([
      "folder-a",
      "root",
    ]);
  });
});
