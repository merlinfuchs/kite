import { withoutParameterValues } from "@/lib/flow/parameters";
import {
  useEventListenerDeleteMutation,
  useEventListenerUpdateEnabledMutation,
} from "@/lib/api/mutations";
import { useAppId } from "@/lib/hooks/params";
import { EventListener } from "@/lib/types/wire.gen";
import { formatDateTime } from "@/lib/utils";
import { getWebhookUrl } from "@/lib/flow/webhook";
import {
  CheckIcon,
  ClockIcon,
  CopyPlusIcon,
  EllipsisIcon,
  SatelliteDishIcon,
  Trash2Icon,
  Share2Icon,
  LinkIcon,
  WebhookIcon,
} from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/router";
import { useCallback } from "react";
import { toast } from "sonner";
import ConfirmDialog from "../common/ConfirmDialog";
import BundleInstallBadge from "./BundleInstallBadge";
import { Button } from "../ui/button";
import {
  Card,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "../ui/card";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "../ui/dropdown-menu";
import { Switch } from "../ui/switch";
import { Tooltip, TooltipContent, TooltipTrigger } from "../ui/tooltip";
import EventListenerDuplicateDialog from "./EventListenerDuplicateDialog";
import { PlanLimit, PlanLimitGate } from "./PlanLimit";
import FlowExportDialog from "./FlowExportDialog";
import {
  capitalize,
  discordEventType,
  eventSourceName,
  schedulePresets,
} from "@/lib/flow/eventTypes";
import { describeSchedule } from "@/lib/flow/schedule";
import { useMoveToFolder } from "./ItemFolders";
import { Checkbox } from "../ui/checkbox";

export default function EventListenerListEntry({
  listener,
  limit,
  noun,
  from,
  selected = false,
  onSelectedChange,
}: {
  listener: EventListener;
  limit?: PlanLimit;
  noun: string;
  from: string;
  selected?: boolean;
  onSelectedChange?: (selected: boolean) => void;
}) {
  const router = useRouter();

  const appId = useAppId();

  const name = eventSourceName(listener.source);

  const isSchedule = listener.source === "schedule";
  const scheduleCron = listener.flow_source.nodes.find(
    (n) => n.type === "entry_event"
  )?.data.event_schedule_cron;

  const isWebhook = listener.source === "webhook";
  const webhookUrl = getWebhookUrl(listener);

  // Webhooks have nothing to tell them apart but their description, so it's
  // their title.
  const eventType = discordEventType(listener.type);
  const Icon = isSchedule
    ? ClockIcon
    : isWebhook
    ? WebhookIcon
    : eventType?.icon ?? SatelliteDishIcon;
  const title = isSchedule
    ? schedulePresets.find((p) => p.cron === scheduleCron)?.label ??
      (scheduleCron && describeSchedule(scheduleCron)
        ? `${describeSchedule(scheduleCron)} (UTC)`
        : undefined) ??
      "Custom schedule"
    : isWebhook
    ? listener.description || name.title
    : eventType?.label ?? listener.type;

  const copyWebhookUrl = useCallback(() => {
    if (!webhookUrl) return;

    navigator.clipboard
      .writeText(webhookUrl)
      .then(() => toast.success("Copied to clipboard."))
      .catch(() => toast.error("Failed to copy to clipboard"));
  }, [webhookUrl]);

  const deleteMutation = useEventListenerDeleteMutation(appId, listener.id);
  const folder = useMoveToFolder(listener);

  const updateEnabledMutation = useEventListenerUpdateEnabledMutation(
    appId,
    listener.id
  );

  const remove = useCallback(() => {
    deleteMutation.mutate(undefined, {
      onSuccess(res) {
        if (res.success) {
          toast.success(`${capitalize(name.singular)} deleted.`);
        } else {
          toast.error(
            `Failed to delete ${name.singular}: ${res.error.message} (${res.error.code})`
          );
        }
      },
    });
  }, [deleteMutation, name]);

  const toggleEnabled = useCallback(() => {
    updateEnabledMutation.mutate(
      { enabled: !listener.enabled },
      {
        onSuccess(res) {
          if (!res.success) {
            toast.error(
              `Failed to update ${name.singular}: ${res.error.message} (${res.error.code})`
            );
          }
        },
      }
    );
  }, [updateEnabledMutation, listener.enabled, name]);

  return (
    <Card className="relative">
      <div className="flex items-center justify-between px-6 pt-4 sm:absolute sm:top-0 sm:right-0 sm:h-full sm:flex-col sm:items-end sm:p-3">
        <div className="flex items-center space-x-2">
          <Tooltip>
            <TooltipTrigger>
              <CheckIcon className="h-5 w-5 text-green-500" />
            </TooltipTrigger>
            <TooltipContent>
              <div className="text-foreground/90">
                All changes have been deployed!
              </div>
            </TooltipContent>
          </Tooltip>
          <div className="text-sm text-muted-foreground">
            {formatDateTime(new Date(listener.updated_at))}
          </div>
        </div>
        <div className="flex justify-end">
          {/* Enabling one more would go over the limit. */}
          <PlanLimitGate
            limit={listener.enabled ? undefined : limit}
            noun={noun}
            from={from}
          >
            <Switch
              checked={listener.enabled}
              onCheckedChange={toggleEnabled}
            />
          </PlanLimitGate>
        </div>
      </div>
      <CardHeader className="pt-3 sm:pt-6 sm:pr-56">
        <CardTitle className="text-base flex flex-wrap items-center gap-x-2 gap-y-1">
          <Icon className="h-5 w-5 text-muted-foreground" />
          <div>{title}</div>
          {isSchedule && scheduleCron && (
            <code className="text-xs font-normal text-muted-foreground">
              {scheduleCron}
            </code>
          )}
          <BundleInstallBadge bundleInstallId={listener.bundle_install_id} />
        </CardTitle>
        <CardDescription className="text-sm">
          {!isWebhook && listener.description}
          {isSchedule && listener.last_run_at && (
            <span className="block">
              Last run {formatDateTime(new Date(listener.last_run_at))}
            </span>
          )}
        </CardDescription>
      </CardHeader>
      <CardFooter className="flex space-x-3">
        <Button size="sm" variant="outline" asChild>
          <Link
            href={{
              pathname: "/apps/[appId]/events/[eventId]",
              query: {
                appId: router.query.appId,
                eventId: listener.id,
              },
            }}
          >
            Manage
          </Link>
        </Button>
        {onSelectedChange && (
          <Checkbox
            checked={selected}
            onCheckedChange={(checked) => onSelectedChange(checked === true)}
            aria-label={`Select ${listener.type}`}
            className="rounded-[35%]"
          />
        )}
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button size="icon" variant="ghost">
              <EllipsisIcon className="h-5 w-5 text-muted-foreground" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent>
            <DropdownMenuGroup>
              <ConfirmDialog
                title={`Are you sure that you want to delete this ${name.singular}?`}
                description={`This will remove the ${name.singular} from your app and cannot be undone.`}
                onConfirm={remove}
              >
                <DropdownMenuItem onSelect={(e) => e.preventDefault()}>
                  <Trash2Icon className="h-4 w-4 mr-2 text-muted-foreground" />
                  Delete {name.title}
                </DropdownMenuItem>
              </ConfirmDialog>
              <EventListenerDuplicateDialog listener={listener}>
                <DropdownMenuItem onSelect={(e) => e.preventDefault()}>
                  <CopyPlusIcon className="h-4 w-4 mr-2 text-muted-foreground" />
                  Duplicate {name.title}
                </DropdownMenuItem>
              </EventListenerDuplicateDialog>
              {webhookUrl && (
                <DropdownMenuItem onSelect={copyWebhookUrl}>
                  <LinkIcon className="h-4 w-4 mr-2 text-muted-foreground" />
                  Copy webhook URL
                </DropdownMenuItem>
              )}
              <FlowExportDialog
                title={`Export ${name.title}`}
                type="event_listener"
                shareData={{
                  source: listener.source,
                  flow_source: withoutParameterValues(listener.flow_source),
                }}
                flows={[listener.flow_source]}
              >
                <DropdownMenuItem onSelect={(e) => e.preventDefault()}>
                  <Share2Icon className="h-4 w-4 mr-2 text-muted-foreground" />
                  Export {name.title}
                </DropdownMenuItem>
              </FlowExportDialog>
              {folder.menu}
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
        {folder.dialog}
      </CardFooter>
    </Card>
  );
}
