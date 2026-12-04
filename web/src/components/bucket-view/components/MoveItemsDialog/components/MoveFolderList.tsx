import { ChevronRight, Folder } from "lucide-react";
import { useTranslation } from "react-i18next";
import type { FC } from "react";
import type { IFolder } from "@/types/folder.ts";
import { cn } from "@/lib/utils";

interface IMoveFolderListProps {
  folders: Array<IFolder>;
  disabledIds: Set<string>;
  onOpen: (folderId: string) => void;
}

export const MoveFolderList: FC<IMoveFolderListProps> = ({
  folders,
  disabledIds,
  onOpen,
}) => {
  const { t } = useTranslation();

  if (folders.length === 0) {
    return (
      <div className="text-muted-foreground flex h-60 items-center justify-center rounded-lg border border-dashed text-sm">
        {t("move_dialog.no_subfolders")}
      </div>
    );
  }

  return (
    <div className="h-60 space-y-0.5 overflow-y-auto rounded-lg border p-1">
      {folders.map((folder) => {
        const disabled = disabledIds.has(folder.id);
        return (
          <button
            key={folder.id}
            type="button"
            disabled={disabled}
            onClick={() => onOpen(folder.id)}
            className={cn(
              "flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-left text-sm",
              disabled
                ? "cursor-not-allowed opacity-50"
                : "hover:bg-accent cursor-pointer",
            )}
          >
            <Folder className="text-primary h-4 w-4 shrink-0" />
            <span className="flex-1 truncate">{folder.name}</span>
            {!disabled && (
              <ChevronRight className="text-muted-foreground h-4 w-4 shrink-0" />
            )}
          </button>
        );
      })}
    </div>
  );
};
