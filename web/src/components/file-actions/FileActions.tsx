import { useTranslation } from "react-i18next";

import {
  Download,
  Eye,
  FolderInput,
  History,
  MessageSquare,
  Share2,
  Trash2,
} from "lucide-react";
import { useParams } from "@tanstack/react-router";
import type { FC, ReactNode } from "react";

import type { BucketItem } from "@/types/bucket.ts";
import { FileStatus } from "@/types/file.ts";
import { FolderStatus } from "@/types/folder.ts";
import { isFile } from "@/components/bucket-view/helpers/utils";
import { useOpenBucketItem } from "@/components/bucket-view/hooks/useOpenBucketItem";
import { useBucketPermissions } from "@/hooks/usePermissions";
import { useConfig } from "@/hooks/useConfig";
import { FileVersionsDialog } from "@/components/file-actions/components/FileVersionsDialog";
import { FileCommentsSheet } from "@/components/file-comments/FileCommentsSheet";
import { useFileActions } from "@/components/file-actions/hooks/useFileActions";
import { CustomAlertDialog } from "@/components/dialogs/components/CustomAlertDialog";
import { useDialog } from "@/components/dialogs/hooks/useDialog";
import { QuickShareDialog } from "@/components/quick-share/QuickShareDialog";
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

interface IFileActionsProps {
  children: ReactNode;
  file: BucketItem;
  type: "context" | "dropdown";
  onMove?: (itemId: string) => void;
}

export const FileActions: FC<IFileActionsProps> = ({
  children,
  file,
  type,
  onMove,
}: IFileActionsProps) => {
  const { t } = useTranslation();
  const { trashRetentionDays } = useConfig();
  const { bucketId } = useParams({
    from: "/_authenticated/buckets/$bucketId/files/{-$folderId}",
  });
  const openItem = useOpenBucketItem();
  const { isContributor, isOwner } = useBucketPermissions(bucketId);
  const { downloadFile, deleteFile } = useFileActions();
  const deleteFileDialog = useDialog();
  const shareDialog = useDialog();
  const versionsDialog = useDialog();
  const commentsSheet = useDialog();

  const Menu = type === "context" ? ContextMenu : DropdownMenu;
  const MenuTrigger =
    type === "context" ? ContextMenuTrigger : DropdownMenuTrigger;
  const MenuContent =
    type === "context" ? ContextMenuContent : DropdownMenuContent;
  const MenuItem = type === "context" ? ContextMenuItem : DropdownMenuItem;
  const Separator =
    type === "context" ? ContextMenuSeparator : DropdownMenuSeparator;

  const isTrashed =
    file.status === FileStatus.deleted || file.status === FolderStatus.deleted;

  const isActive = isFile(file)
    ? file.status === FileStatus.uploaded
    : file.status === FolderStatus.created;

  return (
    <>
      <Menu>
        <MenuTrigger asChild>{children}</MenuTrigger>
        <MenuContent className="w-48">
          {isFile(file) && file.status === FileStatus.uploaded && (
            <MenuItem onClick={() => openItem(file)}>
              <Eye className="mr-2 h-4 w-4" />
              {t("file_actions.preview")}
            </MenuItem>
          )}
          {isFile(file) && (
            <MenuItem
              onClick={() => !isTrashed && downloadFile(file.id, file.name)}
              disabled={isTrashed}
            >
              <Download className="mr-2 h-4 w-4" />
              {t("file_actions.download")}
            </MenuItem>
          )}
          {isFile(file) && file.status === FileStatus.uploaded && (
            <MenuItem onClick={versionsDialog.trigger}>
              <History className="mr-2 h-4 w-4" />
              {t("file_versions.title")}
            </MenuItem>
          )}
          {isFile(file) && file.status === FileStatus.uploaded && (
            <MenuItem onClick={commentsSheet.trigger}>
              <MessageSquare className="mr-2 h-4 w-4" />
              {t("file_comments.see_comments")}
            </MenuItem>
          )}
          {isOwner && isActive && (
            <MenuItem onClick={shareDialog.trigger}>
              <Share2 className="mr-2 h-4 w-4" />
              {t("file_actions.share")}
            </MenuItem>
          )}
          {isContributor && isActive && onMove && (
            <MenuItem onClick={() => onMove(file.id)}>
              <FolderInput className="mr-2 h-4 w-4" />
              {t("file_actions.move_to")}
            </MenuItem>
          )}
          {isContributor && (
            <>
              <Separator />
              <MenuItem
                variant="destructive"
                onClick={deleteFileDialog.trigger}
              >
                <Trash2 className="mr-2 h-4 w-4" />
                {t("file_actions.move_to_trash")}
              </MenuItem>
            </>
          )}
        </MenuContent>
      </Menu>
      {isFile(file) && versionsDialog.props.open && (
        <FileVersionsDialog
          {...versionsDialog.props}
          bucketId={bucketId}
          file={file}
          canManage={isContributor}
        />
      )}
      {isFile(file) && file.status === FileStatus.uploaded && (
        <FileCommentsSheet
          {...commentsSheet.props}
          bucketId={bucketId}
          file={file}
        />
      )}
      {isOwner && (
        <QuickShareDialog
          {...shareDialog.props}
          initialItem={file}
          bucketId={bucketId}
        />
      )}
      {isContributor && (
        <CustomAlertDialog
          {...deleteFileDialog.props}
          destructive
          title={t("file_actions.delete_dialog.title", {
            fileName: file.name,
          })}
          description={t("file_actions.delete_dialog.description", {
            retentionDays: trashRetentionDays,
          })}
          confirmLabel={t("file_actions.delete_dialog.confirm")}
          cancelLabel={t("common.cancel")}
          onConfirm={() => deleteFile(file.id, file.name, !isFile(file))}
        />
      )}
    </>
  );
};
