"use client";

import {
  ColumnDef,
  ColumnFiltersState,
  SortingState,
  VisibilityState,
  flexRender,
  getCoreRowModel,
  getFilteredRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  useReactTable,
} from "@tanstack/react-table";
import {
  ChevronDown,
  MailPlusIcon,
  RefreshCwIcon,
  SquareSlashIcon,
  type LucideIcon,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useLogEntriesQuery } from "@/lib/api/queries";
import { useAppEntities, useResponseData } from "@/lib/hooks/api";
import { useAppId } from "@/lib/hooks/params";
import { LogEntry } from "@/lib/types/wire.gen";
import Link from "next/link";
import { useMemo, useState } from "react";
import LogLevelBadge from "./LogLevelBadge";
import {
  eventListenerLabel,
  eventListenerUrl,
  eventSourceName,
} from "@/lib/flow/eventTypes";

const logLevels = ["debug", "info", "warn", "error"] as const;

const entityKinds: Record<string, { path: string; icon: LucideIcon }> = {
  command: { path: "commands", icon: SquareSlashIcon },
  message: { path: "messages", icon: MailPlusIcon },
};

// entityLink is where the source of a log entry links to. Event listeners
// link to the page of their source, like /webhooks/[eventId] for a webhook.
function entityLink(
  appId: string,
  entity: { id: string; type: string; name: string; source?: string }
): { href: string; icon: LucideIcon; name: string } | null {
  if (entity.type === "event_listener") {
    return {
      href: eventListenerUrl(appId, entity.id, entity.source),
      icon: eventSourceName(entity.source).icon,
      // The name of an event listener is its type, like "message_create".
      name: eventListenerLabel(entity.source ?? "discord", entity.name),
    };
  }

  const kind = entityKinds[entity.type];
  if (!kind) return null;
  return {
    href: `/apps/${appId}/${kind.path}/${entity.id}`,
    icon: kind.icon,
    name: entity.name,
  };
}

// Leaves more room for the message on phones.
const hiddenOnMobile = (columnId: string) =>
  columnId === "source_id" ? "hidden sm:table-cell" : undefined;

export const columns: ColumnDef<{
  level: string;
  message: string;
  source_id: string | null;
  created_at: string;
}>[] = [
  {
    accessorKey: "level",
    header: "Level",

    cell: ({ row }) => {
      const level = row.getValue<string>("level");

      return <LogLevelBadge level={level} />;
    },
  },
  {
    accessorKey: "message",
    header: "Message",
    cell: ({ row }) => <div>{row.getValue("message")}</div>,
  },
  {
    accessorKey: "source_id",
    header: "Source",

    cell: function SourceCell({ row }) {
      const sourceID = row.getValue<string>("source_id");
      const appId = useAppId();
      const entities = useAppEntities();

      const entity = useMemo(() => {
        if (!sourceID) return null;
        return entities?.find((entity) => entity!.id === sourceID);
      }, [entities, sourceID]);

      if (!entity) return null;

      const link = entityLink(appId, entity);
      if (!link) return null;

      return (
        <Link
          href={link.href}
          className="inline-flex items-center gap-1.5 text-foreground/80 hover:text-foreground hover:underline"
        >
          <link.icon className="h-4 w-4 flex-none" />
          <div>{link.name}</div>
        </Link>
      );
    },
  },
  {
    accessorKey: "created_at",
    header: () => <div className="text-right">Timestamp</div>,
    cell: ({ row }) => {
      const date = new Date(row.getValue("created_at"));

      let formatted: string;
      if (date.getDay() === new Date().getDay()) {
        formatted = date.toLocaleTimeString();
      } else {
        formatted = date.toLocaleString();
      }

      return (
        <div className="text-right font-light text-nowrap">{formatted}</div>
      );
    },
  },
];

export default function LogEntryList({
  commandId,
  eventId,
  messageId,
  disableFilters,
  disablePagination,
}: {
  commandId?: string;
  eventId?: string;
  messageId?: string;
  disableFilters?: boolean;
  disablePagination?: boolean;
}) {
  const query = useLogEntriesQuery(useAppId(), {
    commandId,
    eventId,
    messageId,
  });
  const data = useResponseData(query);

  const [enabledLevels, setEnabledLevels] = useState<string[]>([
    "debug",
    "info",
    "warn",
    "error",
  ]);

  const logEntries = useMemo(() => {
    const entries = (data ?? []) as LogEntry[];

    return entries
      .filter((entry) => enabledLevels.includes(entry!.level))
      .map((entry) => ({
        level: entry.level,
        message: entry.message,
        source_id:
          entry.command_id ?? entry.event_listener_id ?? entry.message_id,
        created_at: entry.created_at,
      }));
  }, [data, enabledLevels]);

  const [sorting, setSorting] = useState<SortingState>([]);
  const [columnFilters, setColumnFilters] = useState<ColumnFiltersState>([]);
  const [columnVisibility, setColumnVisibility] = useState<VisibilityState>({});
  const [rowSelection, setRowSelection] = useState({});

  const table = useReactTable({
    data: logEntries,
    columns,
    onSortingChange: setSorting,
    onColumnFiltersChange: setColumnFilters,
    getCoreRowModel: getCoreRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
    onColumnVisibilityChange: setColumnVisibility,
    onRowSelectionChange: setRowSelection,
    state: {
      sorting,
      columnFilters,
      columnVisibility,
      rowSelection,
    },
  });

  return (
    <div className="w-full overflow-x-auto lg:overflow-visible">
      {!disableFilters && (
        <div className="flex items-center py-4">
          <Input
            placeholder="Filter logs..."
            value={
              (table.getColumn("message")?.getFilterValue() as string) ?? ""
            }
            onChange={(event) =>
              table.getColumn("message")?.setFilterValue(event.target.value)
            }
            className="max-w-sm mr-2"
          />
          <Button
            variant="outline"
            size="icon"
            className="ml-auto mr-2 flex-none"
            onClick={() => query.refetch()}
          >
            <RefreshCwIcon className="h-4 w-4" />
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="outline">
                Levels <ChevronDown className="ml-2 h-4 w-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {logLevels.map((level) => {
                return (
                  <DropdownMenuCheckboxItem
                    key={level}
                    className="capitalize"
                    checked={enabledLevels.includes(level)}
                    onCheckedChange={(value) => {
                      setEnabledLevels((prev) =>
                        value
                          ? [...prev, level]
                          : prev.filter((l) => l !== level)
                      );
                    }}
                  >
                    {level}
                  </DropdownMenuCheckboxItem>
                );
              })}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      )}
      <div className="rounded-md border">
        <Table>
          <TableHeader>
            {table.getHeaderGroups().map((headerGroup) => (
              <TableRow key={headerGroup.id}>
                {headerGroup.headers.map((header) => {
                  return (
                    <TableHead
                      key={header.id}
                      className={hiddenOnMobile(header.column.id)}
                    >
                      {header.isPlaceholder
                        ? null
                        : flexRender(
                            header.column.columnDef.header,
                            header.getContext()
                          )}
                    </TableHead>
                  );
                })}
              </TableRow>
            ))}
          </TableHeader>
          <TableBody>
            {table.getRowModel().rows?.length ? (
              table.getRowModel().rows.map((row) => (
                <TableRow
                  key={row.id}
                  data-state={row.getIsSelected() && "selected"}
                >
                  {row.getVisibleCells().map((cell) => (
                    <TableCell
                      key={cell.id}
                      className={hiddenOnMobile(cell.column.id)}
                    >
                      {flexRender(
                        cell.column.columnDef.cell,
                        cell.getContext()
                      )}
                    </TableCell>
                  ))}
                </TableRow>
              ))
            ) : (
              <TableRow>
                <TableCell
                  colSpan={columns.length}
                  className="h-24 text-center"
                >
                  No logs.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>
      {!disablePagination && (
        <div className="flex items-center justify-end space-x-2 py-4">
          <div className="flex-1 text-sm text-muted-foreground">
            {table.getFilteredRowModel().rows.length} of{" "}
            {table.getRowModel().rows.length} log(s) shown.
          </div>
          <div className="space-x-2">
            <Button
              variant="outline"
              size="sm"
              onClick={() => table.previousPage()}
              disabled={!table.getCanPreviousPage()}
            >
              Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() => table.nextPage()}
              disabled={!table.getCanNextPage()}
            >
              Next
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
