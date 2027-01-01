import { Button } from "../ui/button";
import { Skeleton } from "../ui/skeleton";
import AutoAnimate from "../common/AutoAnimate";
import { useEventListeners } from "@/lib/hooks/api";
import EventListenerListEntry from "./EventListenerListEntry";
import AppEmptyPlaceholder, {
  AppEmptyTemplatesLink,
} from "./AppEmptyPlaceholder";
import EventListenerCreateDialog from "./EventListenerCreateDialog";
import FlowImportDialog from "./FlowImportDialog";
import { useMemo, useState } from "react";
import { EventListenerSource, eventSourceName } from "@/lib/flow/eventTypes";
import {
  ClockIcon,
  LucideIcon,
  SatelliteDishIcon,
  WebhookIcon,
} from "lucide-react";
import SearchableList, { ListActions } from "./SearchableList";
import {
  FolderActions,
  FolderItemsProvider,
  useItemGroupOf,
} from "./ItemFolders";
import { useAppId } from "@/lib/hooks/params";
import {
  useEventListenersBulkDeleteMutation,
  useEventListenersBulkUpdateEnabledMutation,
} from "@/lib/api/mutations";
import BulkItemActions from "./BulkItemActions";
import { toast } from "sonner";
import {
  PlanLimitCount,
  PlanLimitGate,
  sourceLimitKeys,
  usePlanLimit,
} from "./PlanLimit";

const emptyStates: Record<
  EventListenerSource,
  { icon: LucideIcon; description: string }
> = {
  discord: {
    icon: SatelliteDishIcon,
    description:
      "Run a flow when something happens in the servers your bot is in.",
  },
  schedule: {
    icon: ClockIcon,
    description: "Run a flow every few minutes, hours or days.",
  },
  webhook: {
    icon: WebhookIcon,
    description:
      "Run a flow whenever another service sends a request to its URL.",
  },
};

export default function EventListenerList({
  source,
}: {
  source: EventListenerSource;
}) {
  const allListeners = useEventListeners();
  const listeners = useMemo(
    () =>
      allListeners?.filter(
        (listener): listener is NonNullable<typeof listener> =>
          !!listener && listener.source === source
      ),
    [allListeners, source]
  );
  const appId = useAppId();
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const bulkDelete = useEventListenersBulkDeleteMutation(appId);
  const bulkEnabled = useEventListenersBulkUpdateEnabledMutation(appId);
  const groupOf = useItemGroupOf();

  const name = eventSourceName(source);
  const noun = name.plural.toLowerCase();
  const from = noun.replace(" ", "_");
  const limit = usePlanLimit(
    sourceLimitKeys[source],
    listeners?.filter((l) => l?.enabled).length
  );

  const listenerActions = (
    <PlanLimitGate limit={limit} noun={noun} from={from}>
      <EventListenerCreateDialog source={source}>
        <Button>Create {name.singular}</Button>
      </EventListenerCreateDialog>
      <FlowImportDialog kind="event_listener" eventSource={source}>
        <Button variant="outline">Import {name.singular}</Button>
      </FlowImportDialog>
    </PlanLimitGate>
  );

  return (
    <AutoAnimate className="flex flex-col md:flex-1 space-y-5">
      {!listeners ? (
        <>
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
        </>
      ) : listeners.length === 0 ? (
        <AppEmptyPlaceholder
          icon={emptyStates[source].icon}
          title={`No ${name.singular}s yet`}
          description={emptyStates[source].description}
          action={<ListActions>{listenerActions}</ListActions>}
          footer={<AppEmptyTemplatesLink />}
        />
      ) : (
        <FolderItemsProvider
          kind="event-listeners"
          items={listeners}
          selectedIds={selectedIds}
          setSelectedIds={setSelectedIds}
        >
          <BulkItemActions
            allIds={listeners.map((listener) => listener.id)}
            selectedIds={selectedIds.filter((id) =>
              listeners.some((listener) => listener.id === id)
            )}
            setSelectedIds={setSelectedIds}
            noun={name.singular}
            folderKind="event-listeners"
            busy={bulkDelete.isPending || bulkEnabled.isPending}
            onDisable={() =>
              bulkEnabled.mutate(
                { ids: selectedIds, enabled: false },
                {
                  onSuccess: (results) => {
                    const failed = results.filter((result) => !result.success);
                    if (failed.length)
                      toast.error(
                        `Failed to disable ${name.plural.toLowerCase()}: ${
                          failed[0].error.message
                        }`
                      );
                    else {
                      toast.success(
                        `${
                          selectedIds.length
                        } ${name.plural.toLowerCase()} disabled.`
                      );
                      setSelectedIds([]);
                    }
                  },
                }
              )
            }
            onEnable={() =>
              bulkEnabled.mutate(
                { ids: selectedIds, enabled: true },
                {
                  onSuccess: (results) => {
                    const failed = results.filter((result) => !result.success);
                    if (failed.length)
                      toast.error(
                        `Failed to enable ${name.plural.toLowerCase()}: ${
                          failed[0].error.message
                        }`
                      );
                    else {
                      toast.success(
                        `${
                          selectedIds.length
                        } ${name.plural.toLowerCase()} enabled.`
                      );
                      setSelectedIds([]);
                    }
                  },
                }
              )
            }
            onDelete={() =>
              bulkDelete.mutate(selectedIds, {
                onSuccess: (results) => {
                  const failed = results.filter((result) => !result.success);
                  if (failed.length)
                    toast.error(
                      `Failed to delete ${name.plural.toLowerCase()}: ${
                        failed[0].error.message
                      }`
                    );
                  else {
                    toast.success(
                      `${
                        selectedIds.length
                      } ${name.plural.toLowerCase()} deleted.`
                    );
                    setSelectedIds([]);
                  }
                },
                onError: (error) =>
                  toast.error(
                    `Failed to delete ${name.plural.toLowerCase()}: ${
                      error.message
                    }`
                  ),
              })
            }
          />
          <SearchableList
            items={listeners}
            fields={(listener) => [
              listener.type,
              listener.description,
              listener.source,
            ]}
            renderItem={(listener) => (
              <EventListenerListEntry
                listener={listener}
                limit={limit}
                noun={noun}
                from={from}
                selected={selectedIds.includes(listener.id)}
                onSelectedChange={(checked) =>
                  setSelectedIds((ids) =>
                    checked
                      ? [...new Set([...ids, listener.id])]
                      : ids.filter((id) => id !== listener.id)
                  )
                }
                key={listener.id}
              />
            )}
            placeholder={`Search ${name.singular}s`}
            actions={listenerActions}
            status={<PlanLimitCount limit={limit} noun={noun} from={from} />}
            groups={{
              list: `${appId}:event-listeners:${source}`,
              of: groupOf,
              actions: (group) => <FolderActions group={group} />,
            }}
          />
        </FolderItemsProvider>
      )}
    </AutoAnimate>
  );
}
