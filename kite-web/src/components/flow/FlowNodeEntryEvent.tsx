import { Position } from "@xyflow/react";
import { NodeProps } from "../../lib/flow/dataSchema";
import FlowNodeBase from "./FlowNodeBase";
import FlowNodeHandle from "./FlowNodeHandle";
import { optionColor } from "@/lib/flow/nodes";
import { EventTypeScheduleCron, EventTypeWebhook } from "@/lib/types/flow.gen";
import { describeSchedule } from "@/lib/flow/schedule";

const eventTitles: Record<string, string> = {
  guild_create: "Bot joined a server",
  guild_delete: "Bot left a server",
  direct_message_create: "Direct message received",
  guild_boost: "Member boosted the server",
  guild_boost_remove: "Member stopped boosting the server",
  guild_audit_log_entry_create: "Audit log entry created",
  auto_moderation_action_execution: "AutoMod took action",
};

export default function FlowNodeEntryEvent(props: NodeProps) {
  const isSchedule = props.data.event_type === EventTypeScheduleCron;
  const isWebhook = props.data.event_type === EventTypeWebhook;
  const eventName = props.data.event_type?.split("_").join(" ") || "";
  const eventTitle =
    eventTitles[props.data.event_type || ""] || `Listen for ${eventName}`;

  const cron = props.data.event_schedule_cron || "";
  const scheduleDescription = describeSchedule(cron);

  return (
    <FlowNodeBase
      {...props}
      title={
        isSchedule
          ? "Run on schedule"
          : isWebhook
          ? "Run on webhook request"
          : eventTitle
      }
      description={
        isWebhook
          ? "Runs the flow when a request is sent to the webhook URL. Drop actions here."
          : isSchedule
          ? `Runs the flow ${
              scheduleDescription
                ? scheduleDescription.charAt(0).toLowerCase() +
                  scheduleDescription.slice(1)
                : `on the schedule ${cron}`
            } (UTC). Drop actions here.`
          : `Listens for ${eventName} events to trigger the flow. Drop actions here.`
      }
      highlight={true}
      showConnectedMarker={false}
    >
      {!isSchedule && !isWebhook && (
        <FlowNodeHandle
          type="target"
          position={Position.Top}
          color={optionColor}
        />
      )}
      <FlowNodeHandle type="source" position={Position.Bottom} />
    </FlowNodeBase>
  );
}
