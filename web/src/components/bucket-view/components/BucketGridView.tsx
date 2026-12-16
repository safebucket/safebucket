import { FolderOpen } from "lucide-react";
import { useTranslation } from "react-i18next";
import type { FC, MouseEvent } from "react";
import type { BucketItem } from "@/types/bucket.ts";
import { FileGridCard } from "@/components/bucket-view/components/FileGridCard";
import { FolderGridCard } from "@/components/bucket-view/components/FolderGridCard";
import { isFile, isFolder } from "@/components/bucket-view/helpers/utils";
import { useOpenBucketItem } from "@/components/bucket-view/hooks/useOpenBucketItem";

interface IBucketGridViewProps {
  items: Array<BucketItem>;
  isSearching?: boolean;
  enabled: boolean;
  selectedIds: Array<string>;
  onMove?: (itemId: string) => void;
  onItemClick: (item: BucketItem, event: MouseEvent<HTMLElement>) => void;
  onItemCheck: (item: BucketItem, event: MouseEvent) => void;
}

export const BucketGridView: FC<IBucketGridViewProps> = ({
  items,
  isSearching = false,
  enabled,
  selectedIds,
  onMove,
  onItemClick,
  onItemCheck,
}: IBucketGridViewProps) => {
  const { t } = useTranslation();
  const openItem = useOpenBucketItem();

  if (items.length === 0 && isSearching) {
    return (
      <p className="text-muted-foreground py-12 text-center text-sm">
        {t("bucket.view.no_search_results")}
      </p>
    );
  }

  if (items.length === 0) {
    return (
      <div className="flex min-h-[400px] flex-col items-center justify-center py-12 text-center">
        <FolderOpen className="text-muted-foreground mb-4 h-16 w-16" />
        <h3 className="text-muted-foreground mb-2 text-lg font-semibold">
          {t("bucket.grid_view.empty_folder")}
        </h3>
        <p className="text-muted-foreground max-w-sm text-sm">
          {t("bucket.grid_view.empty_description")}
        </p>
        <p className="text-muted-foreground mt-2 text-xs">
          {t("bucket.grid_view.drag_drop_hint")}
        </p>
      </div>
    );
  }

  const folders = items.filter(isFolder);
  const files = items.filter(isFile);

  return (
    <div className="flex flex-col gap-5">
      {folders.length > 0 ? (
        <section className="flex flex-col gap-2.5">
          <h2 className="text-muted-foreground text-[13px] font-medium">
            {t("bucket.grid_view.folders")}
          </h2>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(220px,1fr))] gap-3">
            {folders.map((folder) => (
              <FolderGridCard
                key={folder.id}
                folder={folder}
                isSelected={selectedIds.includes(folder.id)}
                onClick={onItemClick}
                onDoubleClick={openItem}
                enabled={enabled}
                selectedIds={selectedIds}
                onMove={onMove}
                showLocation={isSearching}
              />
            ))}
          </div>
        </section>
      ) : null}

      {files.length > 0 ? (
        <section className="flex flex-col gap-2.5">
          <h2 className="text-muted-foreground text-[13px] font-medium">
            {t("bucket.grid_view.files")}
          </h2>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(208px,1fr))] gap-4">
            {files.map((file) => (
              <FileGridCard
                key={file.id}
                file={file}
                isSelected={selectedIds.includes(file.id)}
                onClick={onItemClick}
                onCheck={onItemCheck}
                onDoubleClick={openItem}
                enabled={enabled}
                selectedIds={selectedIds}
                onMove={onMove}
                showLocation={isSearching}
              />
            ))}
          </div>
        </section>
      ) : null}
    </div>
  );
};
