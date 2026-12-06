import { z } from "zod";
import { guildTargetSetting, userTargetSetting } from "./fields";
import { BlockDefinition } from "./types";

export const bloxlinkUserUpdate: BlockDefinition = {
  type: "action_bloxlink_user_update",
  id_prefix: "bloxlink",
  title: "Update Bloxlink user",
  description:
    "Update a member's roles and nickname with Bloxlink, like they ran /verify",
  icon: "refresh-cw",
  category: "Roblox",
  requires: ["bloxlink"],
  credits: 1,
  strict_settings: true,
  fields: [userTargetSetting, guildTargetSetting],
  result: {
    schema: z.object({
      added_roles: z
        .array(z.string())
        .describe("Names of the roles Bloxlink gave the member"),
      removed_roles: z
        .array(z.string())
        .describe("Names of the roles Bloxlink took from the member"),
      nickname: z
        .string()
        .describe(
          "The member's new nickname, empty if Bloxlink didn't set one"
        ),
    }),
  },
  run: { kind: "custom" },
};
