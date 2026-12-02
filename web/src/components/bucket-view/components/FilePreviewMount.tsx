import { useQuery, useSuspenseQuery } from "@tanstack/react-query";
import { useNavigate, useParams, useSearch } from "@tanstack/react-router";
import type { FC } from "react";
import type { IFile } from "@/types/file.ts";

import { FilePreviewDialog } from "@/components/file-actions/components/FilePreviewDialog";
import { api_downloadFile } from "@/components/file-actions/helpers/api";
import { useFileActions } from "@/components/file-actions/hooks/useFileActions";
import { FileCommentsPanel } from "@/components/file-comments/FileCommentsPanel";
import { bucketDataQueryOptions } from "@/queries/bucket.ts";
import { fileCommentsQueryOptions } from "@/queries/file-comments";
import { FileStatus } from "@/types/file.ts";

export const FilePreviewMount: FC = () => {
  const { bucketId, folderId } = useParams({
    from: "/_authenticated/buckets/$bucketId/files/{-$folderId}",
  });
  const { preview } = useSearch({
    from: "/_authenticated/buckets/$bucketId/files/{-$folderId}",
  });
  const navigate = useNavigate();
  const bucket = useSuspenseQuery(bucketDataQueryOptions(bucketId)).data;
  const { downloadFile } = useFileActions();
  const comments = useQuery({
    ...fileCommentsQueryOptions(bucketId, preview ?? ""),
    enabled: !!preview,
  });

  const file = preview
    ? bucket.files.find((item) => item.id === preview)
    : undefined;

  if (!file) return null;

  const files = bucket.files
    .filter(
      (item) =>
        item.folder_id === file.folder_id &&
        item.status === FileStatus.uploaded,
    )
    .sort((a, b) => a.name.localeCompare(b.name));
  const index = files.findIndex((item) => item.id === file.id);
  const previous = index > 0 ? files[index - 1] : undefined;
  const next = index >= 0 ? files[index + 1] : undefined;

  const close = () =>
    navigate({
      to: "/buckets/$bucketId/files/{-$folderId}",
      params: { bucketId, folderId },
      search: {},
    });

  const show = (target: IFile) =>
    navigate({
      to: "/buckets/$bucketId/files/{-$folderId}",
      params: { bucketId, folderId },
      search: { preview: target.id },
      replace: true,
    });

  return (
    <FilePreviewDialog
      open
      onOpenChange={(isOpen) => {
        if (!isOpen) close();
      }}
      file={file}
      fetchUrl={() => api_downloadFile(bucketId, file.id, "preview")}
      onDownload={() => {
        close();
        downloadFile(file.id, file.name);
      }}
      comments={<FileCommentsPanel bucketId={bucketId} fileId={file.id} />}
      commentCount={comments.data?.length}
      onPrevious={previous && (() => show(previous))}
      onNext={next && (() => show(next))}
    />
  );
};
