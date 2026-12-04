import AppLayout from "@/components/app/AppLayout";
import { getAppShellLayout } from "@/components/app/AppShell";
import StorageItemsTable, {
  CategoryFilter,
  StatusFilter,
} from "@/components/app/storage/StorageItemsTable";
import StorageOverviewCards from "@/components/app/storage/StorageOverviewCards";
import { StorageCategoryKey } from "@/components/app/storage/storageMeta";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { useStorageOverviewQuery } from "@/lib/api/queries";
import { useAppId } from "@/lib/hooks/params";
import { useRef, useState } from "react";

const breadcrumbs = [
  {
    label: "Storage",
  },
];

export default function AppStoragePage() {
  const appId = useAppId();
  const query = useStorageOverviewQuery(appId);
  const [categoryFilter, setCategoryFilter] = useState<CategoryFilter>("all");
  const [statusFilter, setStatusFilter] = useState<StatusFilter>("all");
  const itemsSectionRef = useRef<HTMLDivElement>(null);

  const overview = query.data?.success ? query.data.data : undefined;

  const handleFilterStatus = (status: "unused" | "inactive") => {
    setStatusFilter(status);
    itemsSectionRef.current?.scrollIntoView({ behavior: "smooth" });
  };

  const handleFilterCategory = (category: StorageCategoryKey) => {
    setCategoryFilter(category);
    itemsSectionRef.current?.scrollIntoView({ behavior: "smooth" });
  };

  return (
    <AppLayout title="Storage" breadcrumbs={breadcrumbs}>
      <div>
        <h1 className="text-lg font-semibold md:text-2xl mb-1">Storage</h1>
        <p className="text-muted-foreground text-sm">
          See how much space your app uses and delete things you don&apos;t
          need.
        </p>
      </div>

      <Separator className="my-4" />

      {query.isLoading ? (
        <div className="space-y-6">
          <div className="grid gap-4 lg:grid-cols-2">
            <Skeleton className="h-52" />
            <Skeleton className="h-52" />
          </div>
          <Skeleton className="h-96 w-full" />
        </div>
      ) : query.data && !query.data.success ? (
        <div className="rounded-md border p-6 text-sm text-destructive">
          Failed to load storage: {query.data.error.message}
        </div>
      ) : overview ? (
        <div className="space-y-6">
          <StorageOverviewCards
            overview={overview}
            onFilterStatus={handleFilterStatus}
            onFilterCategory={handleFilterCategory}
          />
          <div ref={itemsSectionRef}>
            <StorageItemsTable
              overview={overview}
              categoryFilter={categoryFilter}
              onCategoryFilterChange={setCategoryFilter}
              statusFilter={statusFilter}
              onStatusFilterChange={setStatusFilter}
              onRefresh={() => query.refetch()}
              isRefreshing={query.isFetching}
            />
          </div>
        </div>
      ) : null}
    </AppLayout>
  );
}

AppStoragePage.getLayout = getAppShellLayout;
