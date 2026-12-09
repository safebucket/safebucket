import { Fragment, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ArrowLeft, FolderPlus, Loader2 } from "lucide-react";
import { useTranslation } from "react-i18next";
import type { FC } from "react";
import type { BucketItem } from "@/types/bucket.ts";
import { getFolderPathTrail } from "@/components/bucket-view/helpers/utils";
import { useMoveItems } from "@/components/bucket-view/hooks/useMoveItems";
import { MoveFolderList } from "@/components/bucket-view/components/MoveItemsDialog/components/MoveFolderList";
import { MoveNewFolderForm } from "@/components/bucket-view/components/MoveItemsDialog/components/MoveNewFolderForm";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { bucketDataQueryOptions } from "@/queries/bucket";

interface IMoveItemsDialogProps {
  bucketId: string;
  itemIds: Array<string>;
  initialFolderId: string | undefined;
  onOpenChange: (open: boolean) => void;
  onMoved: () => void;
}

export const MoveItemsDialog: FC<IMoveItemsDialogProps> = ({
  bucketId,
  itemIds,
  initialFolderId,
  onOpenChange,
  onMoved,
}) => {
  const { t } = useTranslation();
  const { data: bucket } = useQuery(bucketDataQueryOptions(bucketId));
  const [folderId, setFolderId] = useState(initialFolderId);
  const [isCreating, setIsCreating] = useState(false);
  const moveMutation = useMoveItems(bucketId, { onSuccess: onMoved });

  const folders = useMemo(() => bucket?.folders ?? [], [bucket]);
  const movingIds = useMemo(() => new Set(itemIds), [itemIds]);

  const items = useMemo<Array<BucketItem>>(
    () =>
      [...folders, ...(bucket?.files ?? [])].filter((item) =>
        movingIds.has(item.id),
      ),
    [bucket, folders, movingIds],
  );

  const subfolders = useMemo(
    () =>
      folders
        .filter((folder) => (folder.folder_id ?? undefined) === folderId)
        .sort((a, b) => a.name.localeCompare(b.name)),
    [folders, folderId],
  );

  const trail = getFolderPathTrail(folders, folderId);
  const parentFolderId = trail.at(-2)?.id;

  const canMove =
    items.length > 0 && folderId !== initialFolderId && !moveMutation.isPending;

  return (
    <Dialog open onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {t("move_dialog.title", { count: itemIds.length })}
          </DialogTitle>
          <DialogDescription>{t("move_dialog.description")}</DialogDescription>
        </DialogHeader>

        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7 shrink-0"
            aria-label={t("bucket.view.go_back")}
            disabled={!folderId}
            onClick={() => setFolderId(parentFolderId)}
          >
            <ArrowLeft className="h-4 w-4" />
          </Button>
          <Breadcrumb className="min-w-0 flex-1">
            <BreadcrumbList>
              <BreadcrumbItem>
                {trail.length === 0 ? (
                  <BreadcrumbPage>{bucket?.name}</BreadcrumbPage>
                ) : (
                  <button
                    type="button"
                    className="hover:text-foreground cursor-pointer"
                    onClick={() => setFolderId(undefined)}
                  >
                    {bucket?.name}
                  </button>
                )}
              </BreadcrumbItem>
              {trail.map((folder, index) => (
                <Fragment key={folder.id}>
                  <BreadcrumbSeparator />
                  <BreadcrumbItem>
                    {index === trail.length - 1 ? (
                      <BreadcrumbPage>{folder.name}</BreadcrumbPage>
                    ) : (
                      <button
                        type="button"
                        className="hover:text-foreground cursor-pointer"
                        onClick={() => setFolderId(folder.id)}
                      >
                        {folder.name}
                      </button>
                    )}
                  </BreadcrumbItem>
                </Fragment>
              ))}
            </BreadcrumbList>
          </Breadcrumb>
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7 shrink-0"
            aria-label={t("file_actions.new_folder")}
            title={t("file_actions.new_folder")}
            onClick={() => setIsCreating(true)}
            disabled={isCreating}
          >
            <FolderPlus className="h-4 w-4" />
          </Button>
        </div>

        {isCreating && (
          <MoveNewFolderForm
            bucketId={bucketId}
            parentId={folderId}
            onCreated={(id) => {
              setIsCreating(false);
              setFolderId(id);
            }}
            onCancel={() => setIsCreating(false)}
          />
        )}

        <MoveFolderList
          folders={subfolders}
          disabledIds={movingIds}
          onOpen={setFolderId}
        />

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {t("common.cancel")}
          </Button>
          <Button
            disabled={!canMove}
            onClick={() =>
              moveMutation.mutate({ items, targetFolderId: folderId })
            }
          >
            {moveMutation.isPending && (
              <Loader2 className="h-4 w-4 animate-spin" />
            )}
            {t("move_dialog.confirm")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
};
