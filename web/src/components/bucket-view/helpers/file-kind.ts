export type FileKind =
  | "doc"
  | "pdf"
  | "sheet"
  | "slides"
  | "image"
  | "video"
  | "audio"
  | "archive"
  | "code"
  | "executable"
  | "other";

interface IFileKindStyle {
  tile: string;
  text: string;
}

const EXTENSION_KINDS: Record<string, FileKind> = {
  txt: "doc",
  md: "doc",
  doc: "doc",
  docx: "doc",
  odt: "doc",
  rtf: "doc",
  pages: "doc",
  pdf: "pdf",
  xls: "sheet",
  xlsx: "sheet",
  csv: "sheet",
  tsv: "sheet",
  ods: "sheet",
  numbers: "sheet",
  ppt: "slides",
  pptx: "slides",
  odp: "slides",
  key: "slides",
  jpg: "image",
  jpeg: "image",
  png: "image",
  gif: "image",
  bmp: "image",
  svg: "image",
  webp: "image",
  avif: "image",
  ico: "image",
  heic: "image",
  mp4: "video",
  avi: "video",
  mkv: "video",
  mov: "video",
  webm: "video",
  m4v: "video",
  mp3: "audio",
  wav: "audio",
  ogg: "audio",
  flac: "audio",
  aac: "audio",
  m4a: "audio",
  zip: "archive",
  rar: "archive",
  "7z": "archive",
  tar: "archive",
  gz: "archive",
  tgz: "archive",
  bz2: "archive",
  xz: "archive",
  py: "code",
  ts: "code",
  tsx: "code",
  js: "code",
  jsx: "code",
  go: "code",
  java: "code",
  rs: "code",
  rb: "code",
  c: "code",
  cpp: "code",
  h: "code",
  sh: "executable",
  exe: "executable",
  bat: "executable",
  jar: "executable",
  json: "code",
  yaml: "code",
  yml: "code",
  xml: "code",
  html: "code",
  css: "code",
  sql: "code",
};

const KIND_STYLES: Record<FileKind, IFileKindStyle> = {
  doc: { tile: "bg-info-subtle", text: "text-info-subtle-foreground" },
  pdf: {
    tile: "bg-destructive-subtle",
    text: "text-destructive-subtle-foreground",
  },
  sheet: { tile: "bg-success-subtle", text: "text-success-subtle-foreground" },
  slides: { tile: "bg-warning-subtle", text: "text-warning-subtle-foreground" },
  image: { tile: "bg-primary/10", text: "text-primary" },
  video: { tile: "bg-chart-5/15", text: "text-chart-5" },
  audio: { tile: "bg-chart-2/15", text: "text-chart-2" },
  archive: { tile: "bg-secondary", text: "text-secondary-foreground" },
  code: { tile: "bg-accent", text: "text-accent-foreground" },
  executable: { tile: "bg-accent", text: "text-accent-foreground" },
  other: { tile: "bg-muted", text: "text-muted-foreground" },
};

export const getFileKind = (extension: string | undefined): FileKind =>
  EXTENSION_KINDS[extension?.toLowerCase() ?? ""] ?? "other";

export const getFileKindStyle = (extension: string): IFileKindStyle =>
  KIND_STYLES[getFileKind(extension)];
