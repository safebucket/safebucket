import { useTranslation } from "react-i18next";
import type { ComponentProps, MouseEvent } from "react";
import type {
  IDataTableColumn,
  IDataTableSelection,
} from "@/components/common/components/DataTable/DataTable";
import { Checkbox } from "@/components/ui/checkbox";
import { cn } from "@/lib/utils";

export const DATA_TABLE_CELL_CLASS = "px-4 py-3 align-middle";

export const DATA_TABLE_RESPONSIVE_HIDDEN = {
  sm: "hidden sm:table-cell",
  md: "hidden md:table-cell",
  lg: "hidden lg:table-cell",
  xl: "hidden xl:table-cell",
} as const;

export interface IDataTableRowProps<TData> extends ComponentProps<"tr"> {
  rowId: string;
  row: TData;
  columns: Array<IDataTableColumn<TData>>;
  selection?: IDataTableSelection<TData>;
  isSelected: boolean;
  interactive: boolean;
  onRowClick?: (row: TData, event: MouseEvent<HTMLTableRowElement>) => void;
  onRowDoubleClick?: (row: TData) => void;
}

export function DataTableRow<TData>({
  rowId,
  row,
  columns,
  selection,
  isSelected,
  interactive,
  onRowClick,
  onRowDoubleClick,
  className,
  ...trProps
}: IDataTableRowProps<TData>) {
  const { t } = useTranslation();

  return (
    <tr
      {...trProps}
      onClick={onRowClick ? (event) => onRowClick(row, event) : undefined}
      onDoubleClick={onRowDoubleClick ? () => onRowDoubleClick(row) : undefined}
      className={cn(
        "border-border hover:bg-muted/50 border-t transition-colors",
        interactive && "cursor-pointer",
        isSelected && "bg-accent/60 hover:bg-accent/70",
        className,
      )}
    >
      {selection ? (
        <td
          className={DATA_TABLE_CELL_CLASS}
          onClick={(e) => e.stopPropagation()}
        >
          <Checkbox
            aria-label={t("bucket.bulk_download.select_row")}
            checked={isSelected}
            disabled={!(selection.getIsSelectable?.(row) ?? true)}
            onClick={(event) => {
              if (!selection.onRowCheckboxClick) return;
              event.preventDefault();
              selection.onRowCheckboxClick(row, event);
            }}
            onCheckedChange={(value) =>
              selection.onRowSelectionChange((prev) => {
                const next = { ...prev };
                if (value === true) next[rowId] = true;
                else delete next[rowId];
                return next;
              })
            }
          />
        </td>
      ) : null}
      {columns.map((column) => (
        <td
          key={column.id}
          className={cn(
            DATA_TABLE_CELL_CLASS,
            column.responsive &&
              DATA_TABLE_RESPONSIVE_HIDDEN[column.responsive],
            column.cellClassName,
          )}
        >
          {column.cell(row)}
        </td>
      ))}
    </tr>
  );
}
