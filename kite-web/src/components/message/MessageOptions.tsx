import {
  useComponentsV2Enabled,
  useDocumentStoreApi,
  useNode,
  useRootId,
} from "@/lib/message/state";
import { MessageNode } from "@/lib/message/document";
import {
  SUPPRESS_EMBEDS_FLAG,
  SUPPRESS_NOTIFICATIONS_FLAG,
} from "@/lib/message/schema";
import { BellOffIcon, LinkIcon } from "lucide-react";
import { Toggle } from "../ui/toggle";
import { Tooltip, TooltipContent, TooltipTrigger } from "../ui/tooltip";

// How the message is sent, stored as Discord's message flags.
export default function MessageOptions({
  editsMessage,
}: {
  // The message replaces one that was already sent.
  editsMessage?: boolean;
}) {
  const rootId = useRootId();
  const flags = useNode<MessageNode>(rootId)?.flags ?? 0;
  const componentsV2 = useComponentsV2Enabled();
  const { update } = useDocumentStoreApi().getState();

  const toggle = (flag: number, enabled: boolean) =>
    update<MessageNode>(rootId, {
      flags: (enabled ? flags | flag : flags & ~flag) || undefined,
    });

  const options = [
    // Discord only takes this when a message is sent.
    !editsMessage && {
      flag: SUPPRESS_NOTIFICATIONS_FLAG,
      label: "Silent",
      icon: BellOffIcon,
      description:
        "No push or desktop notifications, even for people the message mentions.",
    },
    // Components v2 messages have no embeds or link previews.
    !componentsV2 && {
      flag: SUPPRESS_EMBEDS_FLAG,
      label: "Hide previews",
      icon: LinkIcon,
      description: `Links don't turn into previews. This also hides the embeds of this message.${
        editsMessage ? " Embeds hidden before the edit stay hidden." : ""
      }`,
    },
  ].filter((o) => !!o);

  return (
    <div className="flex items-center gap-2">
      {options.map((o) => (
        <Tooltip key={o.flag}>
          {/* The wrapper keeps the tooltip from replacing the toggle's state. */}
          <TooltipTrigger asChild>
            <span>
              <Toggle
                variant="outline"
                className="h-8 gap-1.5 px-2.5 text-xs text-muted-foreground data-[state=on]:border-primary data-[state=on]:bg-primary/10 data-[state=on]:text-foreground"
                pressed={(flags & o.flag) !== 0}
                onPressedChange={(v) => toggle(o.flag, v)}
              >
                <o.icon className="h-3.5 w-3.5" />
                {o.label}
              </Toggle>
            </span>
          </TooltipTrigger>
          <TooltipContent className="max-w-64">{o.description}</TooltipContent>
        </Tooltip>
      ))}
    </div>
  );
}
