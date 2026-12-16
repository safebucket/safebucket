import { useMemo } from "react";
import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { FilePreviewMount } from "@/components/bucket-view/components/FilePreviewMount.tsx";
import { FilesTab } from "@/components/bucket-view/components/FilesTab/FilesTab";
import {
  itemsToShow,
  searchBucketItems,
} from "@/components/bucket-view/helpers/utils";
import { useBucketPermissions } from "@/hooks/usePermissions";
import { bucketDataQueryOptions } from "@/queries/bucket.ts";

export const Route = createFileRoute(
  "/_authenticated/buckets/$bucketId/files/{-$folderId}",
)({
  validateSearch: (
    search: Record<string, unknown>,
  ): { preview?: string; q?: string } => ({
    preview: typeof search.preview === "string" ? search.preview : undefined,
    q: typeof search.q === "string" && search.q ? search.q : undefined,
  }),
  component: FilesRoute,
});

function FilesRoute() {
  const { bucketId, folderId } = Route.useParams();
  const { q = "" } = Route.useSearch();
  const navigate = Route.useNavigate();
  const bucket = useSuspenseQuery(bucketDataQueryOptions(bucketId)).data;
  const { isContributor } = useBucketPermissions(bucketId);

  const query = q.trim();

  const items = useMemo(
    () =>
      query
        ? searchBucketItems(bucket.files, bucket.folders, query)
        : itemsToShow(bucket.files, bucket.folders, folderId),
    [bucket, folderId, query],
  );

  const setQuery = (value: string) =>
    navigate({
      search: (prev) => ({ ...prev, q: value || undefined }),
      replace: true,
    });

  return (
    <>
      <FilesTab
        bucket={bucket}
        items={items}
        folderId={folderId}
        query={q}
        isSearching={query !== ""}
        onQueryChange={setQuery}
        isContributor={isContributor}
      />
      <FilePreviewMount />
    </>
  );
}
