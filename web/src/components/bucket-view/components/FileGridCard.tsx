import { useTranslation } from "react-i18next";
import type { FC, MouseEvent } from "react";

import type { BucketItem } from "@/types/bucket.ts";
import type { IFile } from "@/types/file.ts";
import { FileStatus } from "@/types/file.ts";
import { isSelectable } from "@/components/bucket-view/helpers/utils";
import { getFileKindStyle } from "@/components/bucket-view/helpers/file-kind";
import { useBucketItemDnd } from "@/components/bucket-view/components/FilesDndProvider/hooks/useBucketItemDnd";
import { cn, formatDate, formatFileSize, formatShortDate } from "@/lib/utils";
import { FileActions } from "@/components/file-actions/FileActions";
import { FileIconView } from "@/components/bucket-view/components/FileIconView";
import { ItemLocation } from "@/components/bucket-view/components/ItemLocation";
import { RowActionsMenu } from "@/components/bucket-view/components/RowActionsMenu";
import { Badge } from "@/components/ui/badge";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemHeader,
  ItemTitle,
} from "@/components/ui/item";

interface IFileGridCardProps {
  file: IFile;
  isSelected: boolean;
  onClick: (item: BucketItem, event: MouseEvent<HTMLElement>) => void;
  onCheck: (item: BucketItem, event: MouseEvent) => void;
  onDoubleClick: (item: BucketItem) => void;
  enabled: boolean;
  selectedIds: Array<string>;
  onMove?: (itemId: string) => void;
  showLocation?: boolean;
}

export const FileGridCard: FC<IFileGridCardProps> = ({
  file,
  isSelected,
  onClick,
  onCheck,
  onDoubleClick,
  enabled,
  selectedIds,
  onMove,
  showLocation = false,
}: IFileGridCardProps) => {
  const { t } = useTranslation();
  const kind = getFileKindStyle(file.extension);
  const isUploading = file.status === FileStatus.uploading;
  const isDeleting = file.status === FileStatus.deleting;

  const { attributes, listeners, setNodeRef, isDragging } = useBucketItemDnd({
    item: file,
    enabled,
    selectedIds,
  });

  const renderMeta = () => {
    if (isUploading) return t("bucket.grid_view.uploading");
    if (isDeleting) return t("bucket.grid_view.moving_to_trash");
    return `${formatFileSize(file.size)} · ${formatShortDate(file.created_at)}`;
  };

  return (
    <FileActions file={file} type="context" onMove={onMove}>
      <Item
        ref={setNodeRef}
        data-item-id={file.id}
        {...attributes}
        {...listeners}
        variant="outline"
        size="sm"
        style={isDragging ? { opacity: 0.4 } : undefined}
        className={cn(
          "bg-card hover:bg-muted/50 cursor-pointer",
          isSelected && "bg-accent/60 hover:bg-accent/70",
          isDeleting && "opacity-50",
        )}
        onClick={(event) => onClick(file, event)}
        onDoubleClick={() => onDoubleClick(file)}
      >
        <ItemHeader
          className={cn(
            "relative aspect-[4/3] justify-center rounded-lg",
            kind.tile,
            kind.text,
          )}
        >
          <FileIconView
            className="size-10"
            isFolder={false}
            extension={file.extension}
          />
          <Checkbox
            aria-label={t("bucket.bulk_download.select_row")}
            checked={isSelected}
            disabled={!isSelectable(file)}
            className={cn(
              "bg-card absolute top-2 left-2 opacity-0 group-hover/item:opacity-100 focus-visible:opacity-100",
              selectedIds.length > 0 && "opacity-100",
            )}
            onClick={(event) => {
              event.preventDefault();
              event.stopPropagation();
              onCheck(file, event);
            }}
            onDoubleClick={(event) => event.stopPropagation()}
          />
          {file.extension ? (
            <Badge
              variant="outline"
              className="bg-card absolute top-2 right-2 uppercase"
            >
              {file.extension}
            </Badge>
          ) : null}
        </ItemHeader>
        <ItemContent className="min-w-0">
          <ItemTitle className="max-w-full" title={file.name}>
            <span className="truncate">{file.name}</span>
          </ItemTitle>
          {showLocation ? (
            <ItemLocation
              item={file}
              className="text-muted-foreground text-sm"
            />
          ) : (
            <ItemDescription title={formatDate(file.created_at)}>
              {renderMeta()}
            </ItemDescription>
          )}
        </ItemContent>
        <ItemActions>
          <RowActionsMenu item={file} onMove={onMove} />
        </ItemActions>
      </Item>
    </FileActions>
  );
};
