import { useCallback, useMemo, useRef } from "react";
import { useTranslation } from "react-i18next";
import type { FC, MouseEvent } from "react";
import type { OnChangeFn, RowSelectionState } from "@tanstack/react-table";
import type { IDataTableColumn } from "@/components/common/components/DataTable/DataTable";
import type { IDataTableRowProps } from "@/components/common/components/DataTable/DataTableRow";
import type { BucketItem } from "@/types/bucket.ts";
import { DataTable } from "@/components/common/components/DataTable/DataTable";
import { BucketItemRow } from "@/components/bucket-view/components/BucketItemRow";
import { FileIconView } from "@/components/bucket-view/components/FileIconView";
import { FileStatusBadge } from "@/components/bucket-view/components/FileStatusBadge";
import { ItemLocation } from "@/components/bucket-view/components/ItemLocation";
import { RowActionsMenu } from "@/components/bucket-view/components/RowActionsMenu";
import { FileActions } from "@/components/file-actions/FileActions";
import { isFolder, isSelectable } from "@/components/bucket-view/helpers/utils";
import { useOpenBucketItem } from "@/components/bucket-view/hooks/useOpenBucketItem";
import { formatDate, formatFileSize } from "@/lib/utils";

interface IFilesTableProps {
  items: Array<BucketItem>;
  isSearching?: boolean;
  rowSelection: RowSelectionState;
  setRowSelection: OnChangeFn<RowSelectionState>;
  enabled: boolean;
  selectedIds: Array<string>;
  onMove?: (itemId: string) => void;
  onItemClick: (item: BucketItem, event: MouseEvent<HTMLElement>) => void;
  onItemCheck: (item: BucketItem, event: MouseEvent) => void;
}

export const FilesTable: FC<IFilesTableProps> = ({
  items,
  isSearching = false,
  rowSelection,
  setRowSelection,
  enabled,
  selectedIds,
  onMove,
  onItemClick,
  onItemCheck,
}: IFilesTableProps) => {
  const { t } = useTranslation();
  const openItem = useOpenBucketItem();

  const selectedIdsRef = useRef(selectedIds);
  selectedIdsRef.current = selectedIds;
  const getSelectedIds = useCallback(() => selectedIdsRef.current, []);

  const rowComponent = useMemo(
    () =>
      function BucketItemRowBound(props: IDataTableRowProps<BucketItem>) {
        return (
          <BucketItemRow
            {...props}
            enabled={enabled}
            getSelectedIds={getSelectedIds}
          />
        );
      },
    [enabled, getSelectedIds],
  );

  const columns = useMemo<Array<IDataTableColumn<BucketItem>>>(() => {
    const nameColumn: IDataTableColumn<BucketItem> = {
      id: "name",
      header: t("bucket.list_view.name"),
      sortAccessor: (item) => item.name,
      cell: (item) => (
        <div className="flex items-center gap-2.5 overflow-hidden">
          <FileIconView
            className="text-primary h-5 w-5 shrink-0"
            isFolder={isFolder(item)}
            extension={!isFolder(item) ? item.extension : undefined}
          />
          <span className="truncate font-medium">{item.name}</span>
        </div>
      ),
    };

    const actionsColumn: IDataTableColumn<BucketItem> = {
      id: "actions",
      header: "",
      headerClassName: "w-13",
      cellClassName: "text-right",
      cell: (item) => <RowActionsMenu item={item} onMove={onMove} />,
    };

    if (isSearching) {
      return [
        nameColumn,
        {
          id: "location",
          header: t("bucket.list_view.location"),
          cellClassName: "text-muted-foreground max-w-64",
          cell: (item) => <ItemLocation item={item} />,
        },
        actionsColumn,
      ];
    }

    return [
      nameColumn,
      {
        id: "size",
        header: t("bucket.list_view.size"),
        sortAccessor: (item) => (isFolder(item) ? 0 : item.size),
        responsive: "md",
        cellClassName: "text-muted-foreground",
        cell: (item) => (isFolder(item) ? "-" : formatFileSize(item.size)),
      },
      {
        id: "created_at",
        header: t("bucket.list_view.uploaded_at"),
        sortAccessor: (item) => new Date(item.created_at).getTime(),
        responsive: "lg",
        cellClassName: "text-muted-foreground",
        cell: (item) => formatDate(item.created_at),
      },
      {
        id: "status",
        header: t("bucket.list_view.status"),
        responsive: "sm",
        cell: (item) => <FileStatusBadge item={item} />,
      },
      actionsColumn,
    ];
  }, [t, onMove, isSearching]);

  return (
    <DataTable
      columns={columns}
      data={items}
      getRowId={(item) => item.id}
      emptyMessage={
        isSearching
          ? t("bucket.view.no_search_results")
          : t("bucket.list_view.empty_folder")
      }
      groupOrder={(item) => (isFolder(item) ? 0 : 1)}
      defaultSortId="name"
      selection={{
        rowSelection,
        onRowSelectionChange: setRowSelection,
        getIsSelectable: isSelectable,
        onRowCheckboxClick: onItemCheck,
      }}
      onRowClick={onItemClick}
      onRowDoubleClick={openItem}
      renderRow={(item, row) => (
        <FileActions file={item} type="context" onMove={onMove}>
          {row}
        </FileActions>
      )}
      rowComponent={rowComponent}
    />
  );
};
