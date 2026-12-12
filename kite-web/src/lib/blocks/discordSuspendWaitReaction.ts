import { z } from "zod";
import { errorColor } from "./colors";
import { refineWait, waitFields } from "./discordSuspendWaitMessage";
import { BlockDefinition } from "./types";

export const discordSuspendWaitReaction: BlockDefinition = {
  type: "suspend_wait_reaction",
  id_prefix: "reaction",
  title: "Wait for reaction",
  description:
    "Pause the flow until a user reacts to a message, like picking an answer, and continue with the reaction.",
  icon: "smile",
  category: "Others",
  outputs: ["default", "timeout"],
  output_labels: {
    default: { label: "Reacted" },
    timeout: { label: "Timed out", color: errorColor },
  },
  component: "branches",
  requires: ["discord"],
  credits: 1,
  strict_settings: true,
  fields: waitFields(true),
  refine: refineWait,
  result: {
    schema: z
      .object({
        emoji: z
          .string()
          .describe(
            "The emoji the way Discord shows it, like ✅ or <:name:id>"
          ),
        emoji_name: z.string().describe("Name of the emoji"),
        emoji_id: z
          .string()
          .describe("ID of the emoji, empty for a unicode emoji"),
        user_id: z.string().describe("ID of the user who reacted"),
        channel_id: z.string().describe("ID of the channel"),
        message_id: z.string().describe("ID of the message the reaction is on"),
      })
      .describe("The reaction that was added"),
  },
  run: { kind: "custom" },
};
