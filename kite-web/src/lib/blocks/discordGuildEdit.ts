import { z } from "zod";
import { GuildChoiceSetting, guildChoiceSettings } from "../guildSettings";
import { guildField, values } from "./fields";
import { BlockDefinition, BlockField } from "./types";

// A setting picked from a list. The spec has no enum for these, so they have
// their own schema and input.
function choiceField(name: GuildChoiceSetting): BlockField {
  const { description, options } = guildChoiceSettings[name];
  const choices = values(options);
  return {
    name,
    schema: z
      .preprocess(
        (v) => (typeof v === "number" ? String(v) : v),
        z
          .enum(choices)
          .describe(
            `${description} ${options
              .map((o) => `"${o.value}": ${o.label}.`)
              .join(" ")}`
          )
      )
      .optional(),
  };
}

function channelField(
  name: string,
  label: string,
  description: string
): BlockField {
  return {
    name,
    label,
    description: `${description} Leave empty to keep the current one.`,
  };
}

const settingNames = [
  "name",
  "description",
  "verification_level",
  "default_message_notifications",
  "explicit_content_filter",
  "afk_channel_id",
  "afk_timeout",
  "system_channel_id",
  "rules_channel_id",
  "public_updates_channel_id",
  "preferred_locale",
  "premium_progress_bar_enabled",
];

export const discordGuildEdit: BlockDefinition = {
  type: "action_guild_edit",
  id_prefix: "guild",
  title: "Edit server",
  description: "Edit the name and settings of a server",
  icon: "server-cog",
  category: "Servers",
  permissions: ["MANAGE_GUILD"],
  audit_log_reason: true,
  strict_settings: true,
  run: {
    kind: "request",
    integration: "discord",
    operation: "update_guild",
    // The endpoint also sets images and more, which the block doesn't.
    partial: true,
  },
  fields: [
    guildField,
    {
      name: "name",
      label: "Name",
      description:
        "New name of the server, 2 to 100 characters. Leave empty to keep the current one.",
      max_length: 100,
    },
    {
      name: "description",
      label: "Description",
      description:
        "Description of the server, which Discord shows for community servers. Leave empty to keep the current one.",
    },
    choiceField("verification_level"),
    choiceField("default_message_notifications"),
    choiceField("explicit_content_filter"),
    channelField(
      "afk_channel_id",
      "AFK Channel",
      "ID of the voice channel idle members are moved to."
    ),
    choiceField("afk_timeout"),
    channelField(
      "system_channel_id",
      "System Messages Channel",
      "ID of the channel for Discord's join and boost messages."
    ),
    channelField(
      "rules_channel_id",
      "Rules Channel",
      "ID of the rules channel of a community server."
    ),
    channelField(
      "public_updates_channel_id",
      "Community Updates Channel",
      "ID of the channel where a community server gets updates from Discord."
    ),
    {
      name: "preferred_locale",
      label: "Language",
      description:
        "Language of a community server, as a code like en-US or de. Leave empty to keep the current one.",
    },
    {
      name: "premium_progress_bar_enabled",
      label: "Boost Progress Bar",
      description:
        "Whether the server shows its boost progress bar. Leave empty to keep the current setting.",
    },
  ],
  // Discord accepts a request that changes nothing, which would only cost
  // credits.
  refine: (schema) =>
    schema
      .refine(
        (data) => settingNames.some((n) => (data[n] ?? "") !== ""),
        "Set at least one thing to change"
      )
      .describe(`Set at least one of ${settingNames.join(", ")}.`),
  result: { thing: "discord_guild" },
};
