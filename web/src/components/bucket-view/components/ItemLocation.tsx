import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import type { FC } from "react";
import type { BucketItem } from "@/types/bucket.ts";
import { getFolderPathTrail } from "@/components/bucket-view/helpers/utils";
import { cn } from "@/lib/utils";
import { bucketDataQueryOptions } from "@/queries/bucket.ts";

interface IItemLocationProps {
  item: BucketItem;
  className?: string;
}

export const ItemLocation: FC<IItemLocationProps> = ({ item, className }) => {
  const { bucketId } = useParams({
    from: "/_authenticated/buckets/$bucketId/files/{-$folderId}",
  });
  const bucket = useSuspenseQuery(bucketDataQueryOptions(bucketId)).data;
  const trail = getFolderPathTrail(bucket.folders, item.folder_id);
  const label = [bucket.name, ...trail.map((folder) => folder.name)].join(
    " / ",
  );

  return (
    <Link
      to="/buckets/$bucketId/files/{-$folderId}"
      params={{ bucketId, folderId: item.folder_id }}
      title={label}
      className={cn("block truncate hover:underline", className)}
      onClick={(event) => event.stopPropagation()}
      onDoubleClick={(event) => event.stopPropagation()}
    >
      {label}
    </Link>
  );
};
