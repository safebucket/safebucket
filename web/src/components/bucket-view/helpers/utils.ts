import type { Modifier } from "@dnd-kit/core";
import type { IFile } from "@/types/file.ts";
import type { IFolder } from "@/types/folder.ts";
import type { BucketItem } from "@/types/bucket.ts";
import { FileStatus } from "@/types/file.ts";

export const isFolder = (item: BucketItem): item is IFolder => {
  return !("extension" in item);
};

export const isFile = (item: BucketItem): item is IFile => {
  return "extension" in item;
};

export const isSelectable = (item: BucketItem): boolean =>
  isFolder(item) || item.status === FileStatus.uploaded;

export const itemsToShow = (
  files: Array<IFile>,
  folders: Array<IFolder>,
  folderId: string | undefined,
): Array<BucketItem> => {
  const folderItems = folders.filter(
    (folder) =>
      (!folderId && !folder.folder_id) || folder.folder_id === folderId,
  );

  const fileItems = files.filter(
    (file) => (!folderId && !file.folder_id) || file.folder_id === folderId,
  );

  return [...folderItems, ...fileItems];
};

export const searchBucketItems = (
  files: Array<IFile>,
  folders: Array<IFolder>,
  query: string,
): Array<BucketItem> => {
  const normalizedQuery = query.trim().toLowerCase();
  const matches = (item: BucketItem) =>
    item.name.toLowerCase().includes(normalizedQuery);

  return [...folders.filter(matches), ...files.filter(matches)];
};

export const getFolderPathTrail = (
  folders: Array<IFolder>,
  currentFolderId: string | undefined,
): Array<IFolder> => {
  if (!currentFolderId) return [];

  const trail: Array<IFolder> = [];
  const visited = new Set<string>();
  let nextId: string | undefined = currentFolderId;

  while (nextId && !visited.has(nextId)) {
    visited.add(nextId);
    const current = folders.find((folder) => folder.id === nextId);
    if (!current) break;
    trail.unshift(current);
    nextId = current.folder_id;
  }

  return trail;
};

export const resolveDragIds = (
  selectedIds: Array<string>,
  itemId: string,
): Array<string> =>
  selectedIds.includes(itemId) && selectedIds.length > 1
    ? [...selectedIds]
    : [itemId];

export const canDropInto = (
  dragIds: Array<string> | undefined,
  folderId: string | undefined,
): boolean => {
  if (!dragIds || folderId === undefined) return true;
  return !dragIds.includes(folderId);
};

export const cursorToTopLeft: Modifier = ({
  activatorEvent,
  activeNodeRect,
  transform,
}) => {
  const event = activatorEvent as PointerEvent | null;
  if (!event || !activeNodeRect || typeof event.clientX !== "number") {
    return transform;
  }

  return {
    ...transform,
    x: transform.x + (event.clientX - activeNodeRect.left),
    y: transform.y + (event.clientY - activeNodeRect.top),
  };
};
