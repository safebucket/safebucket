import type { IPublicShareResponse } from "@/types/share.ts";
import type { BucketItem } from "@/types/bucket.ts";

type ShareItemsContent = Pick<
  IPublicShareResponse,
  "type" | "files" | "folders"
>;

export const getVisibleShareItems = (
  content: ShareItemsContent,
  currentFolderId: string | undefined,
): Array<BucketItem> => {
  // A files share is a flat list of hand-picked files. The files keep their
  // real folder_id from the bucket, but the share carries no folders, so the
  // folder filter below would hide every file that is not at the bucket root.
  if (content.type === "files") {
    return [...content.files];
  }

  const folderItems = content.folders.filter(
    (folder) =>
      (!currentFolderId && !folder.folder_id) ||
      folder.folder_id === currentFolderId,
  );
  const fileItems = content.files.filter(
    (file) =>
      (!currentFolderId && !file.folder_id) ||
      file.folder_id === currentFolderId,
  );
  return [...folderItems, ...fileItems];
};
