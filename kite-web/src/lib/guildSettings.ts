// The choices of the server settings Discord takes as numbers, for the Edit
// server block. Values are text, like the settings of other blocks.

export const guildVerificationLevels = [
  { value: "0", label: "None" },
  { value: "1", label: "Low: verified email" },
  { value: "2", label: "Medium: registered for over 5 minutes" },
  { value: "3", label: "High: member for over 10 minutes" },
  { value: "4", label: "Highest: verified phone number" },
];

export const guildNotificationLevels = [
  { value: "0", label: "All messages" },
  { value: "1", label: "Only mentions" },
];

export const guildContentFilters = [
  { value: "0", label: "Don't filter" },
  { value: "1", label: "Filter messages from members without roles" },
  { value: "2", label: "Filter messages from all members" },
];

export const guildAfkTimeouts = [
  { value: "60", label: "1 minute" },
  { value: "300", label: "5 minutes" },
  { value: "900", label: "15 minutes" },
  { value: "1800", label: "30 minutes" },
  { value: "3600", label: "1 hour" },
];

export const guildChoiceSettings = {
  verification_level: {
    title: "Verification Level",
    description:
      "What members need before they can send messages. Leave empty to keep the current one.",
    options: guildVerificationLevels,
  },
  default_message_notifications: {
    title: "Default Notifications",
    description:
      "What new members are notified about. Leave empty to keep the current one.",
    options: guildNotificationLevels,
  },
  explicit_content_filter: {
    title: "Explicit Content Filter",
    description:
      "Whose messages Discord scans for explicit media. Leave empty to keep the current one.",
    options: guildContentFilters,
  },
  afk_timeout: {
    title: "AFK Timeout",
    description:
      "How long members are idle in voice before they're moved to the AFK channel. Leave empty to keep the current one.",
    options: guildAfkTimeouts,
  },
};

export type GuildChoiceSetting = keyof typeof guildChoiceSettings;
