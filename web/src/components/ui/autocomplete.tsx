import * as React from "react";

import { cn } from "@/lib/utils";
import { Input } from "@/components/ui/input";

interface IAutocompleteProps<TItem> extends Pick<
  React.ComponentProps<"input">,
  "id" | "placeholder" | "inputMode"
> {
  value: string;
  onValueChange: (value: string) => void;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  items: Array<TItem>;
  itemToValue: (item: TItem) => string;
  renderItem: (item: TItem) => React.ReactNode;
  listLabel: string;
}

function Autocomplete<TItem>({
  value,
  onValueChange,
  open,
  onOpenChange,
  items,
  itemToValue,
  renderItem,
  listLabel,
  ...props
}: IAutocompleteProps<TItem>) {
  const listId = React.useId();
  const [activeIndex, setActiveIndex] = React.useState(-1);

  const expanded = open && items.length > 0;
  const optionId = (index: number) => `${listId}-${index}`;

  const setOpen = (isOpen: boolean) => {
    onOpenChange(isOpen);
    setActiveIndex(-1);
  };

  const select = (item: TItem) => {
    onValueChange(itemToValue(item));
    setOpen(false);
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Escape") {
      setOpen(false);
      return;
    }
    if (e.key === "ArrowDown" && !expanded) {
      setOpen(true);
      return;
    }
    if (!expanded) return;

    if (e.key === "ArrowDown") {
      e.preventDefault();
      setActiveIndex((activeIndex + 1) % items.length);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setActiveIndex(activeIndex <= 0 ? items.length - 1 : activeIndex - 1);
    } else if (e.key === "Enter" && activeIndex >= 0) {
      e.preventDefault();
      select(items[activeIndex]);
    }
  };

  return (
    <div data-slot="autocomplete" className="relative">
      <Input
        {...props}
        type="text"
        role="combobox"
        autoComplete="off"
        aria-autocomplete="list"
        aria-expanded={expanded}
        aria-controls={expanded ? listId : undefined}
        aria-activedescendant={
          expanded && activeIndex >= 0 ? optionId(activeIndex) : undefined
        }
        value={value}
        onChange={(e) => {
          onValueChange(e.target.value);
          setOpen(true);
        }}
        onKeyDown={handleKeyDown}
        onBlur={() => setOpen(false)}
      />
      {expanded && (
        <div
          id={listId}
          role="listbox"
          aria-label={listLabel}
          className="absolute top-full z-10 mt-1 max-h-60 w-full overflow-y-auto rounded-3xl bg-popover p-1.5 text-popover-foreground shadow-lg ring-1 ring-foreground/5 dark:ring-foreground/10"
        >
          {items.map((item, index) => (
            <div
              key={itemToValue(item)}
              id={optionId(index)}
              ref={(node) => {
                if (index === activeIndex) {
                  node?.scrollIntoView({ block: "nearest" });
                }
              }}
              role="option"
              tabIndex={-1}
              aria-selected={index === activeIndex}
              className={cn(
                "cursor-default rounded-2xl px-3 py-2 hover:bg-accent",
                index === activeIndex && "bg-accent text-accent-foreground",
              )}
              onMouseDown={(e) => {
                e.preventDefault();
                select(item);
              }}
            >
              {renderItem(item)}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export { Autocomplete };
