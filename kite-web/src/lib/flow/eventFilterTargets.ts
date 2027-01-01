import generated from "./eventFilterTargets.gen.json";

// What event filters can check for each event type, generated from
// eventFilterTargets in the service with `go test ./pkg/flow -update`. A target
// that isn't listed doesn't exist for the event, and the service rejects it on
// save.
export const eventFilterTargets: Record<string, string[]> = generated.events;

// Yes or no filters have no value, equal means yes and not_equal no.
export const booleanEventFilterTargets: string[] = generated.boolean;

// isPickedEventFilterTarget is whether the filter has no value typed in. Yes
// or no filters have none, and emojis and actions are picked from a list, so
// they can't have more values either.
export function isPickedEventFilterTarget(target?: string): boolean {
  return (
    !!target &&
    (booleanEventFilterTargets.includes(target) ||
      target === "emoji" ||
      target === "audit_log_action" ||
      target === "voice_state_action" ||
      target === "automod_action")
  );
}

const eventFilterModes: Record<string, string[]> = generated.modes;

export const eventFilterTargetLabels: Record<string, string> = {
  message_content: "Message content",
  user_id: "User ID",
  guild_id: "Server ID",
  channel_id: "Channel ID",
  message_id: "Message ID",
  role_id: "Member role",
  emoji: "Reaction emoji",
  message_has_attachment: "Message has attachment",
  message_mentions_bot: "Message mentions bot",
  user_is_bot: "User is bot",
  audit_log_action: "Audit log action",
  voice_state_action: "Voice action",
  automod_action: "AutoMod action",
};

// getEventFilterModes returns the modes a target can use, undefined if it can
// use all.
export function getEventFilterModes(target?: string): string[] | undefined {
  return target ? eventFilterModes[target] : undefined;
}

// getEventFilterTargets returns the targets available for an event type, or
// every target if the filter isn't connected to an event yet.
export function getEventFilterTargets(eventType?: string) {
  if (!eventType) return Object.keys(eventFilterTargetLabels);
  return eventFilterTargets[eventType] ?? [];
}
