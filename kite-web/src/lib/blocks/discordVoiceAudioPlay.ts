import { z } from "zod";
import { numericOrPlaceholder, templated } from "../flow/dataSchema";
import { BlockDefinition, SettingsSchema } from "./types";

export const discordVoiceAudioPlay: BlockDefinition = {
  type: "action_voice_audio_play",
  id_prefix: "audio",
  title: "Play audio",
  description:
    "Bot plays an uploaded sound or an audio file from a placeholder in a voice channel",
  icon: "volume-2",
  category: "Voice",
  requires: ["discord"],
  premium_feature: "voice_audio",
  credits: 1,
  permissions: ["CONNECT", "SPEAK"],
  strict_settings: true,
  fields: [
    {
      name: "channel_target",
      input: "audio_channel_target",
      schema: numericOrPlaceholder(
        "ID of the voice channel to play the sound in. The bot joins it, or moves there from another channel of the server."
      ),
    },
    {
      name: "audio_asset_id",
      schema: z
        .string()
        .optional()
        .describe(
          "ID of the sound to play. Sounds are uploaded in the block's settings in the editor, up to 2 minutes long and 8 MB. Leave it out to use audio_url instead."
        ),
    },
    {
      name: "audio_url",
      schema: templated(
        z.string(),
        "URL of an audio file to play instead of an uploaded sound, like {{arg('file')}} of an attachment argument. It's downloaded and converted when the block runs, and can be up to 2 minutes long and 8 MB."
      ).optional(),
    },
    {
      name: "audio_leave_after",
      schema: z
        .boolean()
        .optional()
        .describe(
          "Whether the bot leaves the voice channel once the sound ended. Otherwise it stays until it's told to leave."
        ),
    },
  ],
  refine: (schema: SettingsSchema) =>
    schema.superRefine((data, ctx) => {
      if (!data.audio_asset_id && !data.audio_url?.trim()) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: "Upload a sound to play or use a placeholder",
          path: ["audio_asset_id"],
        });
      }
    }),
  run: { kind: "custom" },
};
