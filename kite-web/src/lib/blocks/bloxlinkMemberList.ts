import { z } from "zod";
import { guildTargetSetting, robloxUserSettings } from "./fields";
import { BlockDefinition } from "./types";

export const bloxlinkMemberList: BlockDefinition = {
  type: "action_bloxlink_member_list",
  id_prefix: "bloxlink",
  title: "Get Bloxlink members",
  description: "Get the members who verified as a Roblox user with Bloxlink",
  icon: "users-round",
  category: "Roblox",
  requires: ["bloxlink", "roblox"],
  credits: 1,
  strict_settings: true,
  fields: [...robloxUserSettings, guildTargetSetting],
  result: {
    schema: z
      .object({
        roblox_id: z.string().describe("Roblox ID of the user"),
        user_id: z
          .string()
          .describe("Discord ID of the first member who verified as the user"),
        user_ids: z
          .array(z.string())
          .describe("Discord IDs of all members who verified as the user"),
      })
      .describe(
        "The members, or null if no member of the server verified as the user"
      ),
  },
  run: { kind: "custom" },
};
