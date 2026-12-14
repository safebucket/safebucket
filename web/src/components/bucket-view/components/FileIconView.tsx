import {
  FileArchive,
  FileAudio,
  FileChartColumn,
  FileChartPie,
  FileCode,
  FileIcon,
  FileImage,
  FileTerminal,
  FileText,
  FileVideo,
  FolderClosed,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";
import type { FC } from "react";
import type { FileKind } from "@/components/bucket-view/helpers/file-kind";
import { getFileKind } from "@/components/bucket-view/helpers/file-kind";

interface IFileIconViewProps {
  className?: string;
  extension?: string;
  isFolder: boolean;
}

const KIND_ICONS: Record<FileKind, LucideIcon> = {
  doc: FileText,
  pdf: FileText,
  sheet: FileChartColumn,
  slides: FileChartPie,
  image: FileImage,
  video: FileVideo,
  audio: FileAudio,
  archive: FileArchive,
  code: FileCode,
  executable: FileTerminal,
  other: FileIcon,
};

export const FileIconView: FC<IFileIconViewProps> = ({
  className = "",
  extension,
  isFolder,
}: IFileIconViewProps) => {
  const Icon = isFolder ? FolderClosed : KIND_ICONS[getFileKind(extension)];
  return <Icon className={className} />;
};
