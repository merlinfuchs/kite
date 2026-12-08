import { z } from "zod";
import {
  decimalRegex,
  numericOrPlaceholder,
  placeholderRegex,
} from "../flow/dataSchema";
import { errorColor } from "./colors";
import { BlockDefinition, BlockField, SettingsSchema } from "./types";

// The longest a flow can wait, maxWaitDuration in the service.
export const maxWaitSeconds = 7 * 24 * 60 * 60;

export const waitFromOptions = [
  { value: "user", label: "The user" },
  { value: "anyone", label: "Anyone" },
] as const;

export const waitLocationOptions = [
  { value: "channel", label: "A channel" },
  { value: "dm", label: "The user's DMs" },
] as const;

// The settings both wait blocks share, edited together by the wait_reply
// input. The reaction block also has the message the reaction has to be on.
export function waitFields(reaction: boolean): BlockField[] {
  const fields: BlockField[] = [
    {
      name: "wait_from",
      input: "wait_reply",
      schema: z
        .enum(["user", "anyone"])
        .optional()
        .describe(
          "Whose reply counts: user for the user in user_target, or anyone but bots. Defaults to user."
        ),
    },
    {
      name: "user_target",
      input: "wait_reply",
      schema: numericOrPlaceholder(
        "ID of the user to wait for. Defaults to the user the flow runs for, like the one who used the command."
      ).optional(),
    },
    {
      name: "wait_location",
      input: "wait_reply",
      schema: z
        .enum(["channel", "dm"])
        .optional()
        .describe(
          "Where to wait: channel for channel_target, or dm for the DMs of the user with the bot. Defaults to channel."
        ),
    },
    {
      name: "channel_target",
      input: "wait_reply",
      schema: numericOrPlaceholder(
        "ID of the channel to wait in. Defaults to the channel the flow runs in."
      ).optional(),
    },
  ];

  if (reaction) {
    fields.push({
      name: "message_target",
      input: "wait_reply",
      schema: numericOrPlaceholder(
        "ID of the message the reaction has to be added to, like {{result('message_id').id}}. Defaults to any message in the channel."
      ).optional(),
    });
  }

  fields.push({
    name: "wait_timeout_seconds",
    input: "wait_reply",
    schema: numericOrPlaceholder(
      `How many seconds to wait before the timeout output runs, up to ${maxWaitSeconds} (7 days). Defaults to 300 (5 minutes). Responses to a command or button only work for 15 minutes after it, so after a longer wait, send messages with action_message_create instead of response blocks.`,
      decimalRegex
    ).optional(),
  });

  return fields;
}

export function refineWait(schema: SettingsSchema) {
  return schema.superRefine((data, ctx) => {
    if (data.wait_location === "dm" && data.wait_from === "anyone") {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: "Waiting in DMs needs a user",
        path: ["wait_from"],
      });
    }

    // Placeholders are checked when the flow runs.
    const timeout = data.wait_timeout_seconds ?? "";
    if (timeout && !placeholderRegex.test(timeout)) {
      const seconds = parseFloat(timeout);
      if (seconds < 1 || seconds > maxWaitSeconds) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: `Must be between 1 and ${maxWaitSeconds} seconds`,
          path: ["wait_timeout_seconds"],
        });
      }
    }
  });
}

export const discordSuspendWaitMessage: BlockDefinition = {
  type: "suspend_wait_message",
  id_prefix: "reply",
  title: "Wait for message",
  description:
    "Pause the flow until a user sends a message, like the answer to a question, and continue with it.",
  icon: "message-square-more",
  category: "Others",
  outputs: ["default", "timeout"],
  output_labels: {
    default: { label: "Replied" },
    timeout: { label: "Timed out", color: errorColor },
  },
  component: "branches",
  requires: ["discord"],
  credits: 1,
  strict_settings: true,
  fields: waitFields(false),
  refine: refineWait,
  result: {
    thing: "discord_message",
    description: "The message that was sent",
  },
  run: { kind: "custom" },
};
