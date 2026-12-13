// autoModActions are the actions of AutoMod the Event Filter can pick, as the
// service names them in guildevent.AutoModAction.ActionName.
export const autoModActions: { value: string; label: string }[] = [
  { value: "block_message", label: "Blocked a message" },
  { value: "send_alert_message", label: "Sent an alert" },
  { value: "timeout", label: "Timed out a member" },
  {
    value: "block_member_interaction",
    label: "Blocked a member's interaction",
  },
];
