import { FolderClosed } from "lucide-react";
import { useTranslation } from "react-i18next";
import type { FC, MouseEvent } from "react";

import type { BucketItem } from "@/types/bucket.ts";
import type { IFolder } from "@/types/folder.ts";
import { useBucketItemDnd } from "@/components/bucket-view/components/FilesDndProvider/hooks/useBucketItemDnd";
import { cn, formatDate, formatShortDate } from "@/lib/utils";
import { FileActions } from "@/components/file-actions/FileActions";
import { ItemLocation } from "@/components/bucket-view/components/ItemLocation";
import { RowActionsMenu } from "@/components/bucket-view/components/RowActionsMenu";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";

interface IFolderGridCardProps {
  folder: IFolder;
  isSelected: boolean;
  onClick: (item: BucketItem, event: MouseEvent<HTMLElement>) => void;
  onDoubleClick: (item: BucketItem) => void;
  enabled: boolean;
  selectedIds: Array<string>;
  onMove?: (itemId: string) => void;
  showLocation?: boolean;
}

export const FolderGridCard: FC<IFolderGridCardProps> = ({
  folder,
  isSelected,
  onClick,
  onDoubleClick,
  enabled,
  selectedIds,
  onMove,
  showLocation = false,
}: IFolderGridCardProps) => {
  const { t } = useTranslation();

  const { attributes, listeners, setNodeRef, isDragging, isOver, dragCount } =
    useBucketItemDnd({
      item: folder,
      enabled,
      selectedIds,
    });

  return (
    <FileActions file={folder} type="context" onMove={onMove}>
      <Item
        ref={setNodeRef}
        data-item-id={folder.id}
        {...attributes}
        {...listeners}
        variant="outline"
        size="xs"
        style={isDragging ? { opacity: 0.4 } : undefined}
        className={cn(
          "bg-card hover:bg-muted/50 cursor-pointer",
          isSelected && "bg-accent/60 hover:bg-accent/70",
          isOver && "bg-primary/10 outline-primary outline-2 -outline-offset-2",
        )}
        onClick={(event) => onClick(folder, event)}
        onDoubleClick={() => onDoubleClick(folder)}
      >
        <ItemMedia variant="icon" className="text-primary">
          <FolderClosed />
        </ItemMedia>
        <ItemContent className="min-w-0">
          <ItemTitle className="max-w-full" title={folder.name}>
            <span className="truncate">{folder.name}</span>
          </ItemTitle>
          {showLocation && !isOver ? (
            <ItemLocation
              item={folder}
              className="text-muted-foreground text-xs"
            />
          ) : (
            <ItemDescription
              className="line-clamp-1 text-xs"
              title={formatDate(folder.updated_at)}
            >
              {isOver
                ? t("bucket.grid_view.drop_to_move", { count: dragCount })
                : t("bucket.grid_view.updated", {
                    date: formatShortDate(folder.updated_at),
                  })}
            </ItemDescription>
          )}
        </ItemContent>
        <ItemActions>
          <RowActionsMenu item={folder} onMove={onMove} />
        </ItemActions>
      </Item>
    </FileActions>
  );
};
