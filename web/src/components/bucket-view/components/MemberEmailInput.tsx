import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { FC } from "react";
import { useSession } from "@/hooks/useAuth";
import { useConfig } from "@/hooks/useConfig";
import { useDebouncedValue } from "@/hooks/useDebouncedValue";
import { useUserSearchQuery } from "@/queries/user";
import { UserSuggestion } from "@/components/bucket-view/components/UserSuggestion";
import { Autocomplete } from "@/components/ui/autocomplete";
import { Input } from "@/components/ui/input";

const MIN_SEARCH_LENGTH = 3;
const SEARCH_DELAY_MS = 300;

interface IMemberEmailInputProps {
  id: string;
  value: string;
  onChange: (value: string) => void;
  memberEmails: Array<string>;
}

export const MemberEmailInput: FC<IMemberEmailInputProps> = ({
  id,
  value,
  onChange,
  memberEmails,
}: IMemberEmailInputProps) => {
  const { t } = useTranslation();
  const { allowUserSearch } = useConfig();
  const session = useSession();
  const [open, setOpen] = useState(false);

  const canSearch =
    allowUserSearch && session !== null && session.role !== "guest";
  const search = value.trim();
  const debouncedSearch = useDebouncedValue(search, SEARCH_DELAY_MS);
  const searchEnabled =
    canSearch &&
    open &&
    search === debouncedSearch &&
    search.length >= MIN_SEARCH_LENGTH;

  const { data } = useUserSearchQuery(debouncedSearch, searchEnabled);
  const suggestions = searchEnabled
    ? (data ?? []).filter((user) => !memberEmails.includes(user.email))
    : [];

  if (!canSearch) {
    return (
      <Input
        id={id}
        type="email"
        placeholder={t("bucket.settings.members.enter_email")}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  }

  return (
    <Autocomplete
      id={id}
      inputMode="email"
      placeholder={t("bucket.settings.members.enter_name_or_email")}
      value={value}
      onValueChange={onChange}
      open={open}
      onOpenChange={setOpen}
      items={suggestions}
      itemToValue={(user) => user.email}
      renderItem={(user) => <UserSuggestion user={user} />}
      listLabel={t("bucket.settings.members.suggestions")}
    />
  );
};
