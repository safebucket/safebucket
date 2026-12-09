import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import type { FC, SubmitEvent } from "react";
import { createFolderMutationFn } from "@/components/upload/helpers/api.ts";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { errorToast } from "@/lib/toast";

interface IMoveNewFolderFormProps {
  bucketId: string;
  parentId: string | undefined;
  onCreated: (folderId: string) => void;
  onCancel: () => void;
}

export const MoveNewFolderForm: FC<IMoveNewFolderFormProps> = ({
  bucketId,
  parentId,
  onCreated,
  onCancel,
}) => {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [name, setName] = useState("");

  const createMutation = useMutation({
    mutationFn: createFolderMutationFn,
    onSuccess: async (folder) => {
      await queryClient.invalidateQueries({ queryKey: ["buckets", bucketId] });
      onCreated(folder.id);
    },
    onError: (error) => errorToast(error),
  });

  const handleSubmit = (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) return;
    createMutation.mutate({ name: trimmed, folderId: parentId, bucketId });
  };

  return (
    <form onSubmit={handleSubmit} className="flex items-center gap-2">
      <Input
        value={name}
        onChange={(e) => setName(e.target.value)}
        placeholder={t("move_dialog.new_folder_placeholder")}
        className="h-8"
        maxLength={255}
        autoFocus
      />
      <Button
        type="button"
        variant="ghost"
        size="sm"
        onClick={onCancel}
        disabled={createMutation.isPending}
      >
        {t("common.cancel")}
      </Button>
      <Button
        type="submit"
        size="sm"
        disabled={!name.trim() || createMutation.isPending}
      >
        {t("common.create")}
      </Button>
    </form>
  );
};
