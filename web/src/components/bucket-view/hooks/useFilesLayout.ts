import { useState } from "react";

export type FilesLayout = "list" | "grid";

const LAYOUT_KEY = "files-layout";

export const useFilesLayout = () => {
  const [layout, setLayoutState] = useState<FilesLayout>(() =>
    localStorage.getItem(LAYOUT_KEY) === "grid" ? "grid" : "list",
  );

  const setLayout = (next: FilesLayout) => {
    setLayoutState(next);
    localStorage.setItem(LAYOUT_KEY, next);
  };

  return { layout, setLayout };
};
