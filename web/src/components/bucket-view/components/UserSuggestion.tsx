import type { FC } from "react";
import type { IUserDisplayInfo } from "@/types/user.ts";
import { getUserDisplayName } from "@/types/user.ts";

interface IUserSuggestionProps {
  user: IUserDisplayInfo;
}

export const UserSuggestion: FC<IUserSuggestionProps> = ({
  user,
}: IUserSuggestionProps) => {
  const name = getUserDisplayName(user, user.email);

  return (
    <div className="flex flex-col">
      <span className="truncate font-medium">{name}</span>
      {name !== user.email && (
        <span className="truncate text-xs text-muted-foreground">
          {user.email}
        </span>
      )}
    </div>
  );
};
