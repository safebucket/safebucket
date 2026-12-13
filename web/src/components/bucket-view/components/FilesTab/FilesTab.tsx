import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import type { FC } from "react";
import type { RowSelectionState } from "@tanstack/react-table";
import type { BucketItem, IBucket } from "@/types/bucket.ts";
import { BucketGridView } from "@/components/bucket-view/components/BucketGridView";
import { FolderPathBar } from "@/components/bucket-view/components/FolderPathBar";
import { useBulkDownload } from "@/components/bucket-view/hooks/useBulkDownload";
import { useBulkTrash } from "@/components/bucket-view/hooks/useBulkTrash";
import { useFilesLayout } from "@/components/bucket-view/hooks/useFilesLayout";
import { useItemSelection } from "@/components/bucket-view/hooks/useItemSelection";
import { useDragToSelect } from "@/components/bucket-view/hooks/useDragToSelect";
import { FilesTable } from "@/components/bucket-view/components/FilesTable";
import { FilesDndProvider } from "@/components/bucket-view/components/FilesDndProvider/FilesDndProvider";
import { FilesToolbar } from "@/components/bucket-view/components/FilesTab/components/FilesToolbar";
import { MoveItemsDialog } from "@/components/bucket-view/components/MoveItemsDialog/MoveItemsDialog";
import { resolveDragIds } from "@/components/bucket-view/helpers/utils";
import { CustomAlertDialog } from "@/components/dialogs/components/CustomAlertDialog";
import { FormDialog } from "@/components/dialogs/components/FormDialog";
import { useDialog } from "@/components/dialogs/hooks/useDialog";
import { useFileActions } from "@/components/file-actions/hooks/useFileActions.ts";
import { UploadDialog } from "@/components/upload/components/UploadDialog";
import { useUploadDialog } from "@/components/upload/hooks/useUploadDialog";
import { formatFileSize } from "@/lib/utils";

interface IFilesTabProps {
  bucket: IBucket;
  items: Array<BucketItem>;
  folderId: string | undefined;
  isContributor: boolean;
}

export const FilesTab: FC<IFilesTabProps> = ({
  bucket,
  items,
  folderId,
  isContributor,
}: IFilesTabProps) => {
  const { t } = useTranslation();
  const { createFolder } = useFileActions();
  const uploadDialog = useUploadDialog({ bucketId: bucket.id, folderId });
  const newFolderDialog = useDialog();
  const bulkTrashDialog = useDialog();
  const [query, setQuery] = useState("");
  const { layout, setLayout } = useFilesLayout();
  const [rowSelection, setRowSelection] = useState<RowSelectionState>({});
  const [moveIds, setMoveIds] = useState<Array<string> | null>(null);

  const clearRowSelection = useCallback(() => setRowSelection({}), []);

  useEffect(() => {
    setRowSelection({});
  }, [folderId]);

  const {
    start,
    dismissBlocked,
    blocked,
    isRunning,
    fileCount,
    maxBytes,
    maxFiles,
  } = useBulkDownload({ bucket, rowSelection, clearRowSelection });

  const bulkTrash = useBulkTrash({
    bucketId: bucket.id,
    items,
    rowSelection,
    clearRowSelection,
  });

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return items;
    return items.filter((item) => item.name.toLowerCase().includes(q));
  }, [items, query]);

  const selectedCount = Object.values(rowSelection).filter(Boolean).length;
  const hasSelection = selectedCount > 0;

  const selectedIds = useMemo(
    () =>
      Object.entries(rowSelection)
        .filter(([, v]) => v)
        .map(([id]) => id),
    [rowSelection],
  );

  const { containerRef, onItemClick, onItemCheck } = useItemSelection({
    items,
    hasSelection,
    setRowSelection,
    onDelete:
      isContributor && hasSelection ? bulkTrashDialog.trigger : undefined,
  });

  const { boxRef, dragToSelectProps } = useDragToSelect({
    containerRef,
    items,
    rowSelection,
    setRowSelection,
  });

  const requestMove = useCallback(
    (itemId: string) => setMoveIds(resolveDragIds(selectedIds, itemId)),
    [selectedIds],
  );

  const handleMoved = useCallback(() => {
    setMoveIds(null);
    clearRowSelection();
  }, [clearRowSelection]);

  return (
    <FilesDndProvider
      bucketId={bucket.id}
      items={items}
      selectedIds={selectedIds}
      onMoveSuccess={clearRowSelection}
    >
      <div className="flex min-h-full flex-col gap-4">
        <FolderPathBar bucket={bucket} folderId={folderId} />

        <FilesToolbar
          query={query}
          onQueryChange={setQuery}
          layout={layout}
          onLayoutChange={setLayout}
          isContributor={isContributor}
          hasSelection={hasSelection}
          isRunning={isRunning}
          fileCount={fileCount}
          onUpload={uploadDialog.open}
          onNewFolder={newFolderDialog.trigger}
          onBulkDownload={start}
          onBulkTrash={bulkTrashDialog.trigger}
          onBulkMove={() => setMoveIds(selectedIds)}
        />

        <div
          ref={containerRef}
          className="relative flex-1"
          {...dragToSelectProps}
        >
          {layout === "list" ? (
            <FilesTable
              items={filtered}
              rowSelection={rowSelection}
              setRowSelection={setRowSelection}
              enabled={isContributor}
              selectedIds={selectedIds}
              onItemClick={onItemClick}
              onItemCheck={onItemCheck}
              onMove={isContributor ? requestMove : undefined}
            />
          ) : (
            <BucketGridView
              items={filtered}
              enabled={isContributor}
              selectedIds={selectedIds}
              onItemClick={onItemClick}
              onItemCheck={onItemCheck}
              onMove={isContributor ? requestMove : undefined}
            />
          )}
          <div
            ref={boxRef}
            hidden
            className="border-primary bg-primary/10 ring-primary/10 pointer-events-none absolute z-10 rounded-lg border ring-1 backdrop-blur-[1px]"
          />
        </div>

        <FormDialog
          {...newFolderDialog.props}
          title={t("file_actions.new_folder_dialog.title")}
          fields={[
            {
              id: "name",
              label: t("file_actions.new_folder_dialog.name_label"),
              type: "text",
              required: true,
            },
          ]}
          onSubmit={(data) => createFolder(data.name)}
          confirmLabel={t("file_actions.new_folder_dialog.create")}
        />

        <CustomAlertDialog
          open={blocked !== null}
          onOpenChange={(isOpen) => {
            if (!isOpen) dismissBlocked();
          }}
          title={t("bucket.bulk_download.over_limit_title")}
          description={t("bucket.bulk_download.over_limit_body", {
            count: blocked?.count ?? 0,
            size: formatFileSize(blocked?.bytes ?? 0),
            maxCount: maxFiles,
            maxSize: formatFileSize(maxBytes),
          })}
          confirmLabel={t("common.ok")}
          showCancel={false}
          onConfirm={dismissBlocked}
        />

        <CustomAlertDialog
          {...bulkTrashDialog.props}
          destructive
          title={t("bucket.bulk_trash.confirm_title", {
            count: bulkTrash.selectedCount,
          })}
          description={t("bucket.bulk_trash.confirm_description")}
          confirmLabel={t("bucket.bulk_trash.confirm")}
          cancelLabel={t("bucket.bulk_trash.cancel")}
          onConfirm={bulkTrash.run}
        />

        {moveIds && (
          <MoveItemsDialog
            bucketId={bucket.id}
            itemIds={moveIds}
            initialFolderId={folderId}
            onOpenChange={(open) => !open && setMoveIds(null)}
            onMoved={handleMoved}
          />
        )}

        <UploadDialog
          {...uploadDialog.dialogProps}
          stagedFiles={uploadDialog.stagedFiles}
          onAddFiles={uploadDialog.addFiles}
          onRemoveFile={uploadDialog.removeFile}
          expiresAt={uploadDialog.expiresAt}
          onExpiresAtChange={uploadDialog.setExpiresAt}
          isExpirationEnabled={uploadDialog.isExpirationEnabled}
          onExpirationEnabledChange={uploadDialog.setIsExpirationEnabled}
          onUpload={uploadDialog.handleUpload}
          existingFileNames={uploadDialog.existingFileNames}
        />
      </div>
    </FilesDndProvider>
  );
};
