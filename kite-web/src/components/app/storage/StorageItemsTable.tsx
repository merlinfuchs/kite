import ConfirmDialog from "@/components/common/ConfirmDialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import {
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useStorageItemsDeleteMutation } from "@/lib/api/mutations";
import { useAppId } from "@/lib/hooks/params";
import { StorageItem, StorageOverviewGetResponse } from "@/lib/types/wire.gen";
import { cn, formatBytes } from "@/lib/utils";
import {
  ArrowDownIcon,
  ArrowUpDownIcon,
  ArrowUpIcon,
  ExternalLinkIcon,
  EyeIcon,
  RefreshCwIcon,
  Trash2Icon,
} from "lucide-react";
import Link from "next/link";
import { KeyboardEvent, useId, useMemo, useRef, useState } from "react";
import { toast } from "sonner";
import {
  formatRelativeTime,
  formatStorageName,
  formatStorageRefLabel,
  getCategoryMeta,
  getStorageEntityHref,
  getStorageItemIcon,
  getStorageRefHref,
  storageCategoryOrder,
  type StorageCategoryKey,
} from "./storageMeta";

export type CategoryFilter = "all" | StorageCategoryKey;
export type StatusFilter = "all" | "unused" | "inactive";
type SortKey = "name" | "type" | "status" | "last_used" | "size";
type SortDirection = "ascending" | "descending";

const PAGE_SIZE = 15;

const textCollator = new Intl.Collator(undefined, {
  numeric: true,
  sensitivity: "base",
});

function itemKey(item: Pick<StorageItem, "type" | "id">) {
  return `${item.type}:${item.id}`;
}

function effectiveActivityTime(item: StorageItem): number {
  const source = item.last_used_at || item.updated_at || item.created_at;
  const ts = new Date(source).getTime();
  return Number.isNaN(ts) ? 0 : ts;
}

interface StorageItemsTableProps {
  overview: StorageOverviewGetResponse;
  categoryFilter: CategoryFilter;
  onCategoryFilterChange: (next: CategoryFilter) => void;
  statusFilter: StatusFilter;
  onStatusFilterChange: (next: StatusFilter) => void;
  onRefresh: () => void;
  isRefreshing: boolean;
}

export default function StorageItemsTable({
  overview,
  categoryFilter,
  onCategoryFilterChange,
  statusFilter,
  onStatusFilterChange,
  onRefresh,
  isRefreshing,
}: StorageItemsTableProps) {
  const appId = useAppId();
  const deleteMutation = useStorageItemsDeleteMutation(appId);

  const [search, setSearch] = useState("");
  const [sortKey, setSortKey] = useState<SortKey>("size");
  const [sortDir, setSortDir] = useState<SortDirection>("descending");
  const [sortAnnouncement, setSortAnnouncement] = useState("");
  const [page, setPage] = useState(0);
  const [selectedKeys, setSelectedKeys] = useState<Set<string>>(new Set());
  const [previewAsset, setPreviewAsset] = useState<StorageItem | null>(null);

  const captionId = useId();
  const tabRefs = useRef<Record<string, HTMLButtonElement | null>>({});

  const categoryTabs = useMemo(() => {
    const countMap = new Map(
      overview.categories.map((cat) => [cat.type, cat.count])
    );
    return [
      { id: "all" as const, label: "All", count: overview.items.length },
      ...storageCategoryOrder.map((type) => ({
        id: type,
        label: getCategoryMeta(type).label,
        count: countMap.get(type) ?? 0,
      })),
    ];
  }, [overview.categories, overview.items.length]);

  const categoryFiltered = useMemo(() => {
    const query = search.trim().toLowerCase();
    return overview.items.filter((item) => {
      if (categoryFilter !== "all" && item.type !== categoryFilter) {
        return false;
      }
      if (!query) return true;
      const displayName = formatStorageName(
        item.type,
        item.name,
        item.sub_type,
        item.description
      ).toLowerCase();
      return (
        displayName.includes(query) ||
        item.name.toLowerCase().includes(query) ||
        (item.description && item.description.toLowerCase().includes(query)) ||
        item.used_by.some((ref) =>
          formatStorageRefLabel(ref).toLowerCase().includes(query)
        )
      );
    });
  }, [overview.items, categoryFilter, search]);

  const statusCounts = useMemo(() => {
    let unused = 0;
    let inactive = 0;
    for (const item of categoryFiltered) {
      if (item.status === "unused") unused++;
      else if (item.status === "inactive") inactive++;
    }
    return {
      all: categoryFiltered.length,
      unused,
      inactive,
    };
  }, [categoryFiltered]);

  const sortedItems = useMemo(() => {
    const filtered = categoryFiltered.filter((item) => {
      if (statusFilter === "unused") return item.status === "unused";
      if (statusFilter === "inactive") return item.status === "inactive";
      return true;
    });

    const factor = sortDir === "ascending" ? 1 : -1;
    const statusOrder: Record<string, number> = {
      unused: 0,
      inactive: 1,
      disabled: 2,
      active: 3,
    };

    return [...filtered].sort((a, b) => {
      let cmp = 0;
      switch (sortKey) {
        case "name":
          cmp = textCollator.compare(
            formatStorageName(a.type, a.name, a.sub_type, a.description),
            formatStorageName(b.type, b.name, b.sub_type, b.description)
          );
          break;
        case "type":
          cmp = textCollator.compare(
            getCategoryMeta(a.type).shortLabel,
            getCategoryMeta(b.type).shortLabel
          );
          break;
        case "status":
          cmp = (statusOrder[a.status] ?? 99) - (statusOrder[b.status] ?? 99);
          break;
        case "last_used":
          cmp = effectiveActivityTime(a) - effectiveActivityTime(b);
          break;
        case "size":
        default:
          cmp = a.size_bytes - b.size_bytes;
          break;
      }
      if (cmp !== 0) return cmp * factor;
      return textCollator.compare(
        formatStorageName(a.type, a.name, a.sub_type, a.description),
        formatStorageName(b.type, b.name, b.sub_type, b.description)
      );
    });
  }, [categoryFiltered, statusFilter, sortKey, sortDir]);

  const visibleSelectedItems = useMemo(
    () => sortedItems.filter((item) => selectedKeys.has(itemKey(item))),
    [sortedItems, selectedKeys]
  );

  const selectedBytes = useMemo(
    () => visibleSelectedItems.reduce((sum, item) => sum + item.size_bytes, 0),
    [visibleSelectedItems]
  );

  const selectedReferencedCount = useMemo(
    () => visibleSelectedItems.filter((item) => item.used_by.length > 0).length,
    [visibleSelectedItems]
  );

  const showTypeColumn = categoryFilter === "all";
  const columnCount = showTypeColumn ? 7 : 6;

  const totalPages = Math.max(1, Math.ceil(sortedItems.length / PAGE_SIZE));
  const safePage = Math.min(page, totalPages - 1);

  const paginatedItems = useMemo(
    () => sortedItems.slice(safePage * PAGE_SIZE, (safePage + 1) * PAGE_SIZE),
    [sortedItems, safePage]
  );

  const allPageSelected =
    paginatedItems.length > 0 &&
    paginatedItems.every((item) => selectedKeys.has(itemKey(item)));

  const toggleSort = (key: SortKey, columnLabel: string) => {
    const nextDir: SortDirection =
      sortKey === key
        ? sortDir === "ascending"
          ? "descending"
          : "ascending"
        : key === "size" || key === "last_used"
        ? "descending"
        : "ascending";
    setSortKey(key);
    setSortDir(nextDir);
    setPage(0);
    setSortAnnouncement(
      `Sorted by ${columnLabel}, ${nextDir}, ${sortedItems.length} ${
        sortedItems.length === 1 ? "item" : "items"
      }`
    );
  };

  const selectCategory = (id: CategoryFilter) => {
    onCategoryFilterChange(id);
    setPage(0);
    if (id !== "all" && sortKey === "type") {
      setSortKey("size");
      setSortDir("descending");
    }
    tabRefs.current[id]?.scrollIntoView({
      block: "nearest",
      inline: "nearest",
    });
  };

  const handleStatusChange = (next: StatusFilter) => {
    setPage(0);
    onStatusFilterChange(
      next !== "all" && statusFilter === next ? "all" : next
    );
  };

  const handleTabKeyDown = (
    e: KeyboardEvent<HTMLButtonElement>,
    index: number
  ) => {
    let nextIndex = -1;
    if (e.key === "ArrowRight") {
      nextIndex = (index + 1) % categoryTabs.length;
    } else if (e.key === "ArrowLeft") {
      nextIndex = (index - 1 + categoryTabs.length) % categoryTabs.length;
    } else if (e.key === "Home") {
      nextIndex = 0;
    } else if (e.key === "End") {
      nextIndex = categoryTabs.length - 1;
    }
    if (nextIndex === -1) return;
    e.preventDefault();
    const nextTab = categoryTabs[nextIndex];
    selectCategory(nextTab.id);
    tabRefs.current[nextTab.id]?.focus();
  };

  const toggleSelectPage = () => {
    setSelectedKeys((prev) => {
      const next = new Set(prev);
      if (allPageSelected) {
        for (const item of paginatedItems) next.delete(itemKey(item));
      } else {
        for (const item of paginatedItems) next.add(itemKey(item));
      }
      return next;
    });
  };

  const toggleSelectOne = (item: StorageItem) => {
    const key = itemKey(item);
    setSelectedKeys((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
  };

  const selectAllFiltered = () => {
    setSelectedKeys((prev) => {
      const next = new Set(prev);
      for (const item of sortedItems) next.add(itemKey(item));
      return next;
    });
  };

  const performDelete = (targets: StorageItem[]) => {
    deleteMutation.mutate(
      targets.map((t) => ({
        type: t.type,
        id: t.id,
        name: formatStorageName(t.type, t.name, t.sub_type, t.description),
      })),
      {
        onSuccess: (res) => {
          setSelectedKeys((prev) => {
            const next = new Set(prev);
            for (const target of targets) next.delete(itemKey(target));
            return next;
          });
          if (previewAsset && targets.some((t) => t.id === previewAsset.id)) {
            setPreviewAsset(null);
          }
          if (res.deleted > 0) {
            toast.success(
              `Deleted ${res.deleted} ${res.deleted === 1 ? "item" : "items"}.`
            );
          }
          if (res.failed.length > 0) {
            toast.error(`Failed to delete: ${res.failed.join(", ")}`);
          }
        },
        onError: () => {
          toast.error("Failed to delete selected items.");
        },
      }
    );
  };

  return (
    <div className="space-y-4">
      <div
        role="tablist"
        aria-label="Storage categories"
        className="flex flex-nowrap overflow-x-auto border-b border-border gap-1"
      >
        {categoryTabs.map((tab, index) => {
          const selected = categoryFilter === tab.id;
          return (
            <button
              key={tab.id}
              ref={(el) => {
                tabRefs.current[tab.id] = el;
              }}
              id={`storage-tab-${tab.id}`}
              type="button"
              role="tab"
              aria-selected={selected}
              tabIndex={selected ? 0 : -1}
              onClick={() => selectCategory(tab.id)}
              onKeyDown={(e) => handleTabKeyDown(e, index)}
              className={cn(
                "relative shrink-0 px-3 py-2 text-sm font-medium whitespace-nowrap transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset",
                "after:pointer-events-none after:absolute after:inset-x-0 after:bottom-0 after:border-b-2 after:border-transparent",
                "aria-[selected=true]:text-foreground aria-[selected=true]:after:border-primary",
                "text-muted-foreground hover:text-foreground"
              )}
            >
              {tab.label}
              <span className="ml-1.5 text-xs text-muted-foreground tabular-nums">
                {tab.count}
              </span>
            </button>
          );
        })}
      </div>

      <div
        role="tabpanel"
        aria-labelledby={`storage-tab-${categoryFilter}`}
        className="space-y-3"
      >
        <div className="flex flex-wrap items-center gap-2">
          <Input
            type="search"
            placeholder="Search..."
            aria-label="Search storage items"
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setPage(0);
            }}
            className="w-full sm:w-64 h-9"
          />
          <div className="flex flex-wrap items-center gap-1">
            {(
              [
                { id: "all", label: "All", count: statusCounts.all },
                {
                  id: "unused",
                  label: "Not used",
                  count: statusCounts.unused,
                },
                {
                  id: "inactive",
                  label: `Inactive ${overview.inactive_after_days}d+`,
                  count: statusCounts.inactive,
                },
              ] as const
            ).map((pill) => (
              <Button
                key={pill.id}
                type="button"
                size="sm"
                variant={statusFilter === pill.id ? "secondary" : "ghost"}
                onClick={() => handleStatusChange(pill.id)}
                className="h-9 px-2.5 text-xs gap-1.5"
              >
                <span>{pill.label}</span>
                <span className="text-muted-foreground tabular-nums">
                  {pill.count}
                </span>
              </Button>
            ))}
          </div>

          <div className="ml-auto flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="icon"
              className="h-9 w-9 flex-none"
              aria-label="Refresh storage"
              disabled={isRefreshing}
              onClick={onRefresh}
            >
              <RefreshCwIcon
                className={cn("h-4 w-4", isRefreshing && "animate-spin")}
                aria-hidden="true"
              />
            </Button>
          </div>
        </div>

        {visibleSelectedItems.length > 0 && (
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-md border bg-muted/40 px-3 py-2 text-xs sm:text-sm">
            <span className="font-medium tabular-nums">
              {visibleSelectedItems.length} selected ·{" "}
              {formatBytes(selectedBytes)}
            </span>
            <div className="flex flex-wrap items-center gap-1.5">
              {visibleSelectedItems.length < sortedItems.length && (
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  className="h-8 px-2.5 text-xs"
                  onClick={selectAllFiltered}
                >
                  Select all {sortedItems.length}
                </Button>
              )}
              <Button
                type="button"
                size="sm"
                variant="ghost"
                className="h-8 px-2.5 text-xs"
                onClick={() => setSelectedKeys(new Set())}
              >
                Clear
              </Button>
              <ConfirmDialog
                title={`Delete ${visibleSelectedItems.length} ${
                  visibleSelectedItems.length === 1 ? "item" : "items"
                }?`}
                description={
                  selectedReferencedCount > 0
                    ? `${selectedReferencedCount} of these ${
                        selectedReferencedCount === 1
                          ? "is still used in your app"
                          : "are still used in your app"
                      }. Deleting ${
                        visibleSelectedItems.length === 1 ? "it" : "them"
                      } may break those commands or messages.`
                    : `This permanently deletes ${
                        visibleSelectedItems.length
                      } ${
                        visibleSelectedItems.length === 1 ? "item" : "items"
                      } (${formatBytes(selectedBytes)}).`
                }
                onConfirm={() => performDelete(visibleSelectedItems)}
              >
                <Button
                  type="button"
                  size="sm"
                  variant="destructive"
                  disabled={deleteMutation.isPending}
                  className="h-8 px-3 text-xs gap-1.5"
                >
                  <Trash2Icon className="h-3.5 w-3.5" aria-hidden="true" />
                  <span>Delete selected</span>
                </Button>
              </ConfirmDialog>
            </div>
          </div>
        )}

        {(statusFilter === "unused" || statusFilter === "inactive") && (
          <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
            <span>
              {statusFilter === "unused"
                ? "Files, messages, and variables that aren't used by any command, event, or message."
                : `Items that haven't been used or updated in over ${overview.inactive_after_days} days.`}
            </span>
            {sortedItems.length > 0 &&
              visibleSelectedItems.length < sortedItems.length && (
                <button
                  type="button"
                  onClick={selectAllFiltered}
                  className="font-medium text-foreground underline-offset-4 hover:underline"
                >
                  Select all ({sortedItems.length})
                </button>
              )}
          </p>
        )}

        <div role="status" className="sr-only">
          {sortAnnouncement}
        </div>

        <div
          role="region"
          aria-labelledby={captionId}
          tabIndex={0}
          className="relative w-full overflow-x-auto rounded-md border focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <table className="w-full caption-bottom text-sm">
            <caption id={captionId} className="sr-only">
              App storage items filtered by{" "}
              {categoryFilter === "all"
                ? "all categories"
                : getCategoryMeta(categoryFilter).label}
            </caption>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead
                  scope="col"
                  className="w-9 pl-3 !pr-2 sm:w-10 sm:px-3 sm:!pr-3"
                >
                  <Checkbox
                    aria-label="Select all items on this page"
                    checked={allPageSelected}
                    onCheckedChange={toggleSelectPage}
                    disabled={paginatedItems.length === 0}
                  />
                </TableHead>
                <SortableHeader
                  label="Name"
                  column="name"
                  activeKey={sortKey}
                  direction={sortDir}
                  onSort={toggleSort}
                />
                {showTypeColumn && (
                  <SortableHeader
                    label="Type"
                    column="type"
                    activeKey={sortKey}
                    direction={sortDir}
                    onSort={toggleSort}
                    className="hidden sm:table-cell w-24"
                  />
                )}
                <SortableHeader
                  label="Usage"
                  column="status"
                  activeKey={sortKey}
                  direction={sortDir}
                  onSort={toggleSort}
                  className="hidden sm:table-cell"
                />
                <SortableHeader
                  label="Last used"
                  column="last_used"
                  activeKey={sortKey}
                  direction={sortDir}
                  onSort={toggleSort}
                  className="hidden md:table-cell w-32"
                />
                <SortableHeader
                  label="Size"
                  column="size"
                  activeKey={sortKey}
                  direction={sortDir}
                  onSort={toggleSort}
                  alignRight
                  className="w-20 sm:w-24"
                />
                <TableHead
                  scope="col"
                  className="w-16 sm:w-20 px-2 sm:px-4 text-right whitespace-nowrap"
                >
                  Actions
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {paginatedItems.length === 0 ? (
                <TableRow>
                  <TableCell
                    colSpan={columnCount}
                    className="h-24 text-center text-muted-foreground"
                  >
                    No items found.
                  </TableCell>
                </TableRow>
              ) : (
                paginatedItems.map((item) => {
                  const key = itemKey(item);
                  const checked = selectedKeys.has(key);
                  const meta = getCategoryMeta(item.type);
                  const ItemIcon = getStorageItemIcon(item);
                  const displayName = formatStorageName(
                    item.type,
                    item.name,
                    item.sub_type,
                    item.description
                  );
                  const subtitle = itemSubtitle(item);
                  const editHref = getStorageEntityHref(
                    appId,
                    item.type,
                    item.id
                  );
                  const isImage =
                    item.type === "asset" &&
                    item.asset_kind === "image" &&
                    !!item.url;

                  return (
                    <TableRow
                      key={key}
                      data-state={checked ? "selected" : undefined}
                    >
                      <TableCell className="w-9 pl-3 !pr-2 sm:w-10 sm:px-3 sm:!pr-3">
                        <Checkbox
                          aria-label={`Select ${displayName}`}
                          checked={checked}
                          onCheckedChange={() => toggleSelectOne(item)}
                        />
                      </TableCell>
                      <TableCell className="w-full max-w-0 sm:w-auto sm:max-w-md px-2 sm:px-4">
                        <div className="flex items-center gap-3 min-w-0">
                          {isImage ? (
                            <button
                              type="button"
                              onClick={() => setPreviewAsset(item)}
                              className="h-7 w-7 rounded border bg-muted overflow-hidden shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                              aria-label={`Preview ${displayName}`}
                            >
                              <img
                                src={item.url!}
                                alt={displayName}
                                loading="lazy"
                                referrerPolicy="no-referrer"
                                className="h-full w-full object-cover"
                              />
                            </button>
                          ) : (
                            <div className="h-7 w-7 rounded border bg-muted/40 flex items-center justify-center shrink-0">
                              <ItemIcon
                                className="h-3.5 w-3.5 text-muted-foreground"
                                aria-hidden="true"
                              />
                            </div>
                          )}
                          <div className="min-w-0 flex-1">
                            {isImage ? (
                              <button
                                type="button"
                                onClick={() => setPreviewAsset(item)}
                                className="font-medium truncate max-w-full block text-left hover:underline focus-visible:outline-none focus-visible:underline"
                              >
                                {displayName}
                              </button>
                            ) : editHref ? (
                              <Link
                                href={editHref}
                                className="font-medium truncate block hover:underline"
                              >
                                {displayName}
                              </Link>
                            ) : item.url ? (
                              <a
                                href={item.url}
                                target="_blank"
                                rel="noreferrer"
                                className="font-medium truncate block hover:underline"
                              >
                                {displayName}
                              </a>
                            ) : (
                              <div className="font-medium truncate">
                                {displayName}
                              </div>
                            )}
                            <div className="text-xs text-muted-foreground truncate">
                              <span>{subtitle}</span>
                              <MobileStatusNote
                                item={item}
                                inactiveAfterDays={overview.inactive_after_days}
                              />
                            </div>
                          </div>
                        </div>
                      </TableCell>
                      {showTypeColumn && (
                        <TableCell className="hidden sm:table-cell w-24 whitespace-nowrap">
                          <span className="text-xs text-muted-foreground">
                            {meta.shortLabel}
                          </span>
                        </TableCell>
                      )}
                      <TableCell className="hidden sm:table-cell">
                        <UsageCell
                          item={item}
                          appId={appId}
                          inactiveAfterDays={overview.inactive_after_days}
                        />
                      </TableCell>
                      <TableCell className="hidden md:table-cell w-32 whitespace-nowrap text-xs text-muted-foreground">
                        {item.last_used_at ? (
                          <time dateTime={item.last_used_at}>
                            {formatRelativeTime(item.last_used_at)}
                          </time>
                        ) : (
                          "Never"
                        )}
                      </TableCell>
                      <TableCell className="w-20 sm:w-24 px-2 sm:px-4 text-right whitespace-nowrap font-medium tabular-nums">
                        {formatBytes(item.size_bytes)}
                      </TableCell>
                      <TableCell className="w-16 sm:w-20 px-2 sm:px-4 text-right whitespace-nowrap">
                        <div className="inline-flex items-center justify-end gap-0.5">
                          {isImage ? (
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              className="h-8 w-8 text-muted-foreground hover:text-foreground"
                              title={`Preview ${displayName}`}
                              aria-label={`Preview ${displayName}`}
                              onClick={() => setPreviewAsset(item)}
                            >
                              <EyeIcon className="h-4 w-4" aria-hidden="true" />
                            </Button>
                          ) : editHref ? (
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              className="h-8 w-8 text-muted-foreground hover:text-foreground"
                              title={`Open ${displayName}`}
                              aria-label={`Open ${displayName}`}
                              asChild
                            >
                              <Link href={editHref}>
                                <ExternalLinkIcon
                                  className="h-4 w-4"
                                  aria-hidden="true"
                                />
                              </Link>
                            </Button>
                          ) : item.url ? (
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              className="h-8 w-8 text-muted-foreground hover:text-foreground"
                              title={`Open ${displayName}`}
                              aria-label={`Open ${displayName}`}
                              asChild
                            >
                              <a
                                href={item.url}
                                target="_blank"
                                rel="noreferrer"
                              >
                                <ExternalLinkIcon
                                  className="h-4 w-4"
                                  aria-hidden="true"
                                />
                              </a>
                            </Button>
                          ) : null}

                          <ConfirmDialog
                            title={`Delete ${displayName}?`}
                            description={buildDeleteDescription(item)}
                            onConfirm={() => performDelete([item])}
                          >
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              className="h-8 w-8 text-muted-foreground hover:text-destructive"
                              title={`Delete ${displayName}`}
                              aria-label={`Delete ${displayName}`}
                              disabled={deleteMutation.isPending}
                            >
                              <Trash2Icon
                                className="h-4 w-4"
                                aria-hidden="true"
                              />
                            </Button>
                          </ConfirmDialog>
                        </div>
                      </TableCell>
                    </TableRow>
                  );
                })
              )}
            </TableBody>
          </table>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
          <div className="text-xs sm:text-sm text-muted-foreground tabular-nums">
            {sortedItems.length === 0
              ? "0 items shown."
              : sortedItems.length <= PAGE_SIZE
              ? `${sortedItems.length} ${
                  sortedItems.length === 1 ? "item" : "items"
                } shown.`
              : `Showing ${safePage * PAGE_SIZE + 1}–${Math.min(
                  (safePage + 1) * PAGE_SIZE,
                  sortedItems.length
                )} of ${sortedItems.length} items.`}
          </div>
          {totalPages > 1 && (
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => setPage(Math.max(0, safePage - 1))}
                disabled={safePage === 0}
              >
                Previous
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => setPage(Math.min(totalPages - 1, safePage + 1))}
                disabled={safePage >= totalPages - 1}
              >
                Next
              </Button>
            </div>
          )}
        </div>
      </div>

      <Dialog
        open={!!previewAsset}
        onOpenChange={(open) => !open && setPreviewAsset(null)}
      >
        <DialogContent className="sm:max-w-lg">
          {previewAsset && (
            <>
              <DialogHeader>
                <DialogTitle className="truncate pr-6">
                  {previewAsset.name}
                </DialogTitle>
                <DialogDescription>
                  {formatBytes(previewAsset.size_bytes)}
                  {previewAsset.used_by.length > 0
                    ? ` · Used in ${previewAsset.used_by
                        .map(formatStorageRefLabel)
                        .join(", ")}`
                    : " · Not used anywhere"}
                </DialogDescription>
              </DialogHeader>
              {previewAsset.url && (
                <div className="rounded-md border bg-muted/40 p-2 flex items-center justify-center max-h-80 overflow-hidden">
                  <img
                    src={previewAsset.url}
                    alt={previewAsset.name}
                    referrerPolicy="no-referrer"
                    className="max-h-72 w-auto object-contain rounded"
                  />
                </div>
              )}
              <DialogFooter className="gap-2">
                {previewAsset.url && (
                  <Button type="button" variant="outline" asChild>
                    <a
                      href={previewAsset.url}
                      target="_blank"
                      rel="noreferrer"
                      className="gap-1.5"
                    >
                      <ExternalLinkIcon
                        className="h-4 w-4"
                        aria-hidden="true"
                      />
                      <span>Open original</span>
                    </a>
                  </Button>
                )}
                <ConfirmDialog
                  title={`Delete ${previewAsset.name}?`}
                  description={buildDeleteDescription(previewAsset)}
                  onConfirm={() => performDelete([previewAsset])}
                >
                  <Button
                    type="button"
                    variant="destructive"
                    className="gap-1.5"
                  >
                    <Trash2Icon className="h-4 w-4" aria-hidden="true" />
                    <span>Delete file</span>
                  </Button>
                </ConfirmDialog>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}

function SortableHeader({
  label,
  column,
  activeKey,
  direction,
  onSort,
  alignRight,
  className,
}: {
  label: string;
  column: SortKey;
  activeKey: SortKey;
  direction: SortDirection;
  onSort: (key: SortKey, label: string) => void;
  alignRight?: boolean;
  className?: string;
}) {
  const isSorted = activeKey === column;
  const SortIcon = !isSorted
    ? ArrowUpDownIcon
    : direction === "ascending"
    ? ArrowUpIcon
    : ArrowDownIcon;

  return (
    <TableHead
      scope="col"
      aria-sort={isSorted ? direction : undefined}
      className={cn("p-0 whitespace-nowrap", className)}
    >
      <button
        type="button"
        onClick={() => onSort(column, label)}
        className={cn(
          "group flex w-full min-h-11 items-center gap-1.5 px-2 sm:px-4 font-medium text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset",
          alignRight && "flex-row-reverse justify-start",
          isSorted && "text-foreground"
        )}
      >
        <span>{label}</span>
        <SortIcon
          className={cn(
            "h-3.5 w-3.5 shrink-0 transition-opacity",
            !isSorted &&
              "opacity-0 group-hover:opacity-60 group-focus-visible:opacity-60"
          )}
          aria-hidden="true"
        />
      </button>
    </TableHead>
  );
}

function MobileStatusNote({
  item,
  inactiveAfterDays,
}: {
  item: StorageItem;
  inactiveAfterDays: number;
}) {
  if (item.status === "unused") {
    return (
      <span className="sm:hidden text-amber-700 dark:text-amber-400">
        {" "}
        · Not used
      </span>
    );
  }
  if (item.status === "inactive") {
    return (
      <span className="sm:hidden text-amber-700 dark:text-amber-400">
        {" "}
        · Inactive {inactiveAfterDays}d+
      </span>
    );
  }
  if (item.status === "disabled") {
    return <span className="sm:hidden"> · Disabled</span>;
  }
  if (item.used_by.length > 0) {
    return (
      <span className="sm:hidden">
        {" "}
        · Used in {formatStorageRefLabel(item.used_by[0])}
      </span>
    );
  }
  return null;
}

function UsageCell({
  item,
  appId,
  inactiveAfterDays,
}: {
  item: StorageItem;
  appId: string;
  inactiveAfterDays: number;
}) {
  const hasRefs = item.used_by.length > 0;
  const statusBadge =
    item.status === "unused" ? (
      <Badge
        variant="outline"
        title="Nothing in your app uses this"
        className="text-xs font-normal bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/30"
      >
        Not used
      </Badge>
    ) : item.status === "inactive" ? (
      <Badge
        variant="outline"
        title={`Hasn't been used in over ${inactiveAfterDays} days`}
        className="text-xs font-normal bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/30"
      >
        Inactive {inactiveAfterDays}d+
      </Badge>
    ) : item.status === "disabled" ? (
      <Badge variant="secondary" className="text-xs font-normal">
        Disabled
      </Badge>
    ) : null;

  if (!hasRefs && !statusBadge) {
    return <span className="text-xs text-muted-foreground">—</span>;
  }

  return (
    <div className="flex flex-wrap items-center gap-1.5">
      {statusBadge}
      {hasRefs && (
        <>
          <span className="text-xs text-muted-foreground">Used in</span>
          {item.used_by.slice(0, 2).map((ref) => {
            const href = getStorageRefHref(appId, ref);
            const label = formatStorageRefLabel(ref);
            return href ? (
              <Link
                key={`${ref.type}:${ref.id}`}
                href={href}
                title={label}
                className="inline-block max-w-[240px] truncate rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground hover:text-foreground hover:underline"
              >
                {label}
              </Link>
            ) : (
              <span
                key={`${ref.type}:${ref.id}`}
                title={label}
                className="inline-block max-w-[240px] truncate rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground"
              >
                {label}
              </span>
            );
          })}
          {item.used_by.length > 2 && (
            <span className="text-xs text-muted-foreground">
              +{item.used_by.length - 2} more
            </span>
          )}
        </>
      )}
    </div>
  );
}

function itemSubtitle(item: StorageItem): string {
  switch (item.type) {
    case "asset":
      if (item.asset_kind === "image") return "Image";
      if (item.asset_kind === "audio") return "Audio";
      return "File";
    case "message":
      return item.item_count > 0
        ? `${item.item_count} sent ${
            item.item_count === 1 ? "message" : "messages"
          }`
        : "Message template";
    case "variable":
      return `${item.item_count} saved ${
        item.item_count === 1 ? "value" : "values"
      }`;
    case "event_listener":
      if (item.sub_type === "schedule") return "Scheduled task";
      if (item.sub_type === "webhook") return "Webhook";
      return item.description || "Discord event";
    case "command":
      if (item.sub_type === "user") return "User command";
      if (item.sub_type === "message") return "Message command";
      return item.description || "Slash command";
    default:
      return "";
  }
}

function buildDeleteDescription(item: StorageItem): string {
  if (item.type === "asset") {
    if (item.used_by.length > 0) {
      return `This file is still used in ${item.used_by
        .map(formatStorageRefLabel)
        .join(", ")}. Deleting it will break those commands or messages.`;
    }
    if (item.shared_hash) {
      return "This file isn't used anywhere. Another copy of it is still stored in your app, so total space used won't change.";
    }
    return `This file isn't used anywhere. Deleting it permanently frees ${formatBytes(
      item.size_bytes
    )}.`;
  }

  if (item.used_by.length > 0) {
    return `This item is still used in ${item.used_by
      .map(formatStorageRefLabel)
      .join(", ")}. Deleting it may break them.`;
  }

  if (item.type === "variable") {
    return `Deleting this variable also removes its ${item.item_count} saved ${
      item.item_count === 1 ? "value" : "values"
    } (${formatBytes(item.size_bytes)}).`;
  }

  return "This permanently removes it from your app and cannot be undone.";
}
