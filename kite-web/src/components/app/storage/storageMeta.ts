import { discordEventType } from "@/lib/flow/eventTypes";
import { StorageItem, StorageReference } from "@/lib/types/wire.gen";
import { formatDistanceToNow } from "date-fns";
import {
  ClockIcon,
  FileIcon,
  ImageIcon,
  MailPlusIcon,
  MessageSquareIcon,
  MusicIcon,
  SatelliteDishIcon,
  SlashSquareIcon,
  UserIcon,
  VariableIcon,
  WebhookIcon,
  type LucideIcon,
} from "lucide-react";

export type StorageCategoryKey =
  | "asset"
  | "message"
  | "command"
  | "event_listener"
  | "variable";

export interface StorageCategoryMeta {
  type: StorageCategoryKey;
  label: string;
  shortLabel: string;
  icon: LucideIcon;
  color: string;
}

export const storageCategoriesMeta: Record<
  StorageCategoryKey,
  StorageCategoryMeta
> = {
  asset: {
    type: "asset",
    label: "Files",
    shortLabel: "File",
    icon: ImageIcon,
    color: "hsl(var(--chart-1))",
  },
  message: {
    type: "message",
    label: "Messages",
    shortLabel: "Message",
    icon: MailPlusIcon,
    color: "hsl(var(--chart-2))",
  },
  command: {
    type: "command",
    label: "Commands",
    shortLabel: "Command",
    icon: SlashSquareIcon,
    color: "hsl(var(--chart-3))",
  },
  event_listener: {
    type: "event_listener",
    label: "Events",
    shortLabel: "Event",
    icon: SatelliteDishIcon,
    color: "hsl(var(--chart-4))",
  },
  variable: {
    type: "variable",
    label: "Variables",
    shortLabel: "Variable",
    icon: VariableIcon,
    color: "hsl(var(--chart-5))",
  },
};

export const storageCategoryOrder: StorageCategoryKey[] = [
  "asset",
  "message",
  "command",
  "event_listener",
  "variable",
];

export function getCategoryMeta(type: string): StorageCategoryMeta {
  return (
    storageCategoriesMeta[type as StorageCategoryKey] ?? {
      type: "asset",
      label: type,
      shortLabel: type,
      icon: FileIcon,
      color: "hsl(var(--chart-1))",
    }
  );
}

export function getStorageItemIcon(
  item: Pick<StorageItem, "type" | "name" | "asset_kind" | "sub_type">
): LucideIcon {
  if (item.type === "asset") {
    if (item.asset_kind === "image") return ImageIcon;
    if (item.asset_kind === "audio") return MusicIcon;
    return FileIcon;
  }
  if (item.type === "command") {
    if (item.sub_type === "user") return UserIcon;
    if (item.sub_type === "message") return MessageSquareIcon;
    return SlashSquareIcon;
  }
  if (item.type === "event_listener") {
    if (item.sub_type === "schedule") return ClockIcon;
    if (item.sub_type === "webhook") return WebhookIcon;
    return discordEventType(item.name)?.icon ?? SatelliteDishIcon;
  }
  return getCategoryMeta(item.type).icon;
}

export function formatStorageName(
  type: string,
  name: string,
  subType?: string | null,
  description?: string | null
): string {
  if (type === "command") {
    return subType === "user" || subType === "message" ? name : `/${name}`;
  }
  if (type === "event_listener") {
    if (subType === "schedule") {
      return (
        description ||
        (name && name !== "schedule_cron" && name !== "cron"
          ? name
          : "Scheduled task")
      );
    }
    if (subType === "webhook") {
      return description || (name && name !== "webhook" ? name : "Webhook");
    }
    const label = discordEventType(name)?.label;
    if (label) return label;
    if (name === "schedule_cron" || name === "cron") {
      return "Scheduled task";
    }
    if (name === "webhook") {
      return "Webhook";
    }
  }
  return name;
}

export function formatStorageRefLabel(ref: StorageReference): string {
  return formatStorageName(ref.type, ref.name, ref.sub_type);
}

export function getStorageEntityHref(
  appId: string,
  type: string,
  id: string
): { pathname: string; query: Record<string, string> } | null {
  switch (type) {
    case "command":
      return {
        pathname: "/apps/[appId]/commands/[cmdId]",
        query: { appId, cmdId: id },
      };
    case "event_listener":
      return {
        pathname: "/apps/[appId]/events/[eventId]",
        query: { appId, eventId: id },
      };
    case "message":
      return {
        pathname: "/apps/[appId]/messages/[messageId]",
        query: { appId, messageId: id },
      };
    case "variable":
      return {
        pathname: "/apps/[appId]/variables/[variableId]",
        query: { appId, variableId: id },
      };
    default:
      return null;
  }
}

export function getStorageRefHref(appId: string, ref: StorageReference) {
  return getStorageEntityHref(appId, ref.type, ref.id);
}

export function formatRelativeTime(isoDate: string | null | undefined): string {
  if (!isoDate) return "Never";
  const parsed = new Date(isoDate);
  if (Number.isNaN(parsed.getTime())) return "Never";
  return formatDistanceToNow(parsed, { addSuffix: true });
}
