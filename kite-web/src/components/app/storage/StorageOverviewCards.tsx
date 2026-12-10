import { PlansLink } from "@/components/app/PlanLimit";
import ConfirmDialog from "@/components/common/ConfirmDialog";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  ChartConfig,
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "@/components/ui/chart";
import { useStorageCleanupUnusedAssetsMutation } from "@/lib/api/mutations";
import { useBillingPlans } from "@/lib/hooks/api";
import { useAppId } from "@/lib/hooks/params";
import { BillingPlan, StorageOverviewGetResponse } from "@/lib/types/wire.gen";
import { cn, formatBytes } from "@/lib/utils";
import { ArrowRightIcon } from "lucide-react";
import { useMemo } from "react";
import { Pie, PieChart } from "recharts";
import { toast } from "sonner";
import {
  getCategoryMeta,
  storageCategoriesMeta,
  storageCategoryOrder,
  type StorageCategoryKey,
} from "./storageMeta";

interface StorageOverviewCardsProps {
  overview: StorageOverviewGetResponse;
  onFilterStatus: (status: "unused" | "inactive") => void;
  onFilterCategory: (category: StorageCategoryKey) => void;
}

const chartConfig = {
  total_bytes: {
    label: "Storage used",
  },
  asset: {
    label: "Files",
    color: storageCategoriesMeta.asset.color,
  },
  message: {
    label: "Messages",
    color: storageCategoriesMeta.message.color,
  },
  command: {
    label: "Commands",
    color: storageCategoriesMeta.command.color,
  },
  event_listener: {
    label: "Events",
    color: storageCategoriesMeta.event_listener.color,
  },
  variable: {
    label: "Variables",
    color: storageCategoriesMeta.variable.color,
  },
} satisfies ChartConfig;

function formatPercent(value: number, total: number) {
  if (total <= 0 || value <= 0) return "0%";
  const pct = (value / total) * 100;
  return pct < 1 ? "<1%" : `${Math.round(pct)}%`;
}

export default function StorageOverviewCards({
  overview,
  onFilterStatus,
  onFilterCategory,
}: StorageOverviewCardsProps) {
  const appId = useAppId();
  const billingPlans = useBillingPlans();
  const cleanupMutation = useStorageCleanupUnusedAssetsMutation(appId);

  const hasLimit = overview.max_storage_bytes > 0;
  const usagePercent = hasLimit
    ? Math.min(100, (overview.used_bytes / overview.max_storage_bytes) * 100)
    : 0;
  const roundedPercent = Math.round(usagePercent * 10) / 10;
  const barPercent = hasLimit
    ? usagePercent
    : overview.used_bytes > 0
    ? 100
    : 0;

  const isNearLimit = usagePercent >= 80 && usagePercent < 95;
  const isAtLimit = usagePercent >= 95;

  const moreStoragePlan = useMemo(() => {
    if (!hasLimit || !billingPlans) return undefined;
    return billingPlans
      .filter(
        (p): p is BillingPlan =>
          !!p &&
          !p.hidden &&
          p.feature_max_asset_storage > overview.max_storage_bytes
      )
      .sort((a, b) => a.price - b.price)[0];
  }, [billingPlans, hasLimit, overview.max_storage_bytes]);

  const categoriesByType = useMemo(
    () => new Map(overview.categories.map((cat) => [cat.type, cat])),
    [overview.categories]
  );

  const typeRows = useMemo(
    () =>
      storageCategoryOrder.map((type) => {
        const meta = getCategoryMeta(type);
        const summary = categoriesByType.get(type);
        const count = summary?.count ?? 0;
        const maxCount = summary?.max_count ?? 0;
        const activeCount =
          maxCount > 0 && (type === "command" || type === "event_listener")
            ? overview.items.filter(
                (item) => item.type === type && item.enabled === true
              ).length
            : count;

        return {
          type,
          label: meta.label,
          total_bytes: summary?.total_bytes ?? 0,
          count,
          activeCount,
          maxCount,
          color: meta.color,
          fill: `var(--color-${type})`,
        };
      }),
    [categoriesByType, overview.items]
  );

  const pieData = useMemo(
    () => typeRows.filter((row) => row.total_bytes > 0),
    [typeRows]
  );

  const handleCleanupUnusedAssets = () => {
    cleanupMutation.mutate(undefined, {
      onSuccess: (res) => {
        if (!res.success) {
          toast.error(
            `Failed to delete unused files: ${res.error.message} (${res.error.code})`
          );
          return;
        }
        if (res.data.deleted_count === 0) {
          toast.info("No unused files left to delete.");
        } else {
          toast.success(
            `Deleted ${res.data.deleted_count} unused ${
              res.data.deleted_count === 1 ? "file" : "files"
            } (${formatBytes(res.data.freed_bytes)} freed).`
          );
        }
      },
      onError: () => {
        toast.error("Failed to delete unused files.");
      },
    });
  };

  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Card className="flex flex-col">
        <CardHeader>
          <CardDescription>Storage used</CardDescription>
          <div className="flex items-end gap-2">
            <CardTitle className="text-4xl tabular-nums">
              {formatBytes(overview.used_bytes)}
            </CardTitle>
            {hasLimit && (
              <p className="text-sm text-muted-foreground pb-1">
                of{" "}
                <span className="text-foreground">
                  {formatBytes(overview.max_storage_bytes)}
                </span>
              </p>
            )}
          </div>
          <p className="text-sm text-muted-foreground">
            {formatBytes(overview.asset_bytes)} in files ·{" "}
            {formatBytes(overview.data_bytes)} in commands, events, messages,
            and variables
            {overview.max_asset_size_bytes > 0 &&
              ` · Up to ${formatBytes(overview.max_asset_size_bytes)} per file`}
            {isAtLimit && (
              <>
                {" · "}
                <span className="text-destructive font-medium">
                  Storage limit reached
                </span>
              </>
            )}
            {isNearLimit && (
              <>
                {" · "}
                <span className="text-yellow-600 dark:text-yellow-500 font-medium">
                  {roundedPercent}% of limit used
                </span>
              </>
            )}
            {(isNearLimit || isAtLimit) && moreStoragePlan && (
              <>
                {" · "}
                <PlansLink
                  from="storage_limit"
                  className="inline-flex items-center gap-0.5 text-primary hover:underline"
                >
                  {formatBytes(moreStoragePlan.feature_max_asset_storage)} with
                  Kite {moreStoragePlan.title}
                  <ArrowRightIcon className="size-3" />
                </PlansLink>
              </>
            )}
          </p>
        </CardHeader>

        <CardContent className="flex-1 flex flex-col justify-end gap-4">
          <div
            role="progressbar"
            aria-label="Storage used"
            aria-valuemin={0}
            aria-valuemax={hasLimit ? overview.max_storage_bytes : undefined}
            aria-valuenow={overview.used_bytes}
            aria-valuetext={
              hasLimit
                ? `${formatBytes(overview.used_bytes)} of ${formatBytes(
                    overview.max_storage_bytes
                  )} (${roundedPercent}%)`
                : formatBytes(overview.used_bytes)
            }
            className="h-2.5 w-full rounded-full bg-secondary overflow-hidden"
          >
            <div
              className={cn(
                "h-full rounded-full transition-all",
                overview.used_bytes > 0 && "min-w-1",
                isAtLimit
                  ? "bg-destructive"
                  : isNearLimit
                  ? "bg-yellow-500"
                  : "bg-primary"
              )}
              style={{ width: `${barPercent}%` }}
            />
          </div>

          {(overview.unused_count > 0 || overview.inactive_count > 0) && (
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted-foreground">
              {overview.unused_count > 0 && (
                <button
                  type="button"
                  onClick={() => onFilterStatus("unused")}
                  className="text-foreground underline-offset-4 hover:underline"
                >
                  {overview.unused_count}{" "}
                  {overview.unused_count === 1 ? "item" : "items"} not used
                </button>
              )}
              {overview.unused_count > 0 && overview.inactive_count > 0 && (
                <span aria-hidden="true">·</span>
              )}
              {overview.inactive_count > 0 && (
                <button
                  type="button"
                  onClick={() => onFilterStatus("inactive")}
                  className="text-foreground underline-offset-4 hover:underline"
                >
                  {overview.inactive_count} inactive for{" "}
                  {overview.inactive_after_days}+ days
                </button>
              )}
            </div>
          )}
        </CardContent>

        {overview.unused_asset_count > 0 && (
          <CardFooter>
            <ConfirmDialog
              title="Delete unused files?"
              description={`This permanently deletes ${
                overview.unused_asset_count
              } ${
                overview.unused_asset_count === 1 ? "file" : "files"
              } not used by any command, event, or message and frees ${formatBytes(
                overview.unused_asset_bytes
              )}. Files you are using won't be touched.`}
              onConfirm={handleCleanupUnusedAssets}
            >
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={cleanupMutation.isPending}
              >
                Delete {overview.unused_asset_count} unused{" "}
                {overview.unused_asset_count === 1 ? "file" : "files"} (
                {formatBytes(overview.unused_asset_bytes)})
              </Button>
            </ConfirmDialog>
          </CardFooter>
        )}
      </Card>

      <Card className="flex flex-col">
        <CardHeader className="pb-2">
          <CardDescription>Usage by type</CardDescription>
        </CardHeader>
        <CardContent className="flex-1 flex flex-col justify-center">
          {overview.used_bytes === 0 ? (
            <div className="py-12 text-center text-sm text-muted-foreground">
              Nothing stored yet.
            </div>
          ) : (
            <div className="flex flex-col items-center gap-4 sm:flex-row sm:items-center sm:gap-5">
              <ChartContainer
                config={chartConfig}
                className="mx-auto aspect-square h-[140px] w-[140px] shrink-0"
              >
                <PieChart>
                  <ChartTooltip
                    content={
                      <ChartTooltipContent
                        nameKey="type"
                        hideLabel
                        className="min-w-0"
                        formatter={(value) => formatBytes(Number(value))}
                      />
                    }
                  />
                  <Pie
                    data={pieData}
                    dataKey="total_bytes"
                    nameKey="type"
                    outerRadius="95%"
                    strokeWidth={0}
                  />
                </PieChart>
              </ChartContainer>
              <ul className="flex w-full min-w-0 flex-1 flex-col gap-1 text-sm">
                {typeRows.map((row) => (
                  <li key={row.type}>
                    <button
                      type="button"
                      onClick={() => onFilterCategory(row.type)}
                      className="flex w-full items-center gap-1.5 rounded-md px-1.5 py-1 text-left transition-colors hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    >
                      <span
                        className="h-2.5 w-2.5 shrink-0 rounded-full"
                        style={{ backgroundColor: row.color }}
                        aria-hidden="true"
                      />
                      <span className="shrink-0 whitespace-nowrap">
                        {row.label}
                      </span>
                      <span className="shrink-0 whitespace-nowrap text-xs text-muted-foreground tabular-nums">
                        {row.maxCount > 0
                          ? `(${row.activeCount}/${row.maxCount})`
                          : `(${row.count})`}
                      </span>
                      <span className="ml-auto flex shrink-0 items-center gap-2 pl-2 whitespace-nowrap tabular-nums">
                        <span>{formatBytes(row.total_bytes)}</span>
                        <span className="w-8 text-right text-muted-foreground">
                          {formatPercent(row.total_bytes, overview.used_bytes)}
                        </span>
                      </span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
